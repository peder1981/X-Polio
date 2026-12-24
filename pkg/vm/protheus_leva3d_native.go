// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 3d: tabela temporária (FWTemporaryTable, CriaTrab), índice e filtro
// de navegação (IndRegua, DbSetFilter).

// physAlias traduz o alias lógico na tabela física aberta com ele
// (DbUseArea com outro alias, tabela temporária); senão o próprio alias.
func (v *VM) physAlias(alias string) string {
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.physTable[strings.ToUpper(strings.TrimSpace(alias))]; p != "" {
		return p
	}
	return alias
}

type orderKeyEngine interface {
	SetOrderKey(ordem string, parts []string)
	SetOrder(ordem string)
}

var tmpSeq atomic.Int64

// tmpName é um nome de tabela único entre processos e conexões (até 30
// caracteres, limite do Oracle).
func tmpName(prefixo string) string {
	return fmt.Sprintf("%s%05X%07X%03X", prefixo, os.Getpid()&0xFFFFF, time.Now().UnixNano()&0xFFFFFFF, tmpSeq.Add(1)&0xFFF)
}

// tmpColumn é a coluna SQL de um campo {nome, tipo, tamanho, decimais},
// em tipos que SQLite, Postgres, MSSQL e Oracle aceitam. Data e lógico
// gravados como no DBAccess: AAAAMMDD e T/F.
func tmpColumn(f []advplrt.Value, memo string) (string, error) {
	if len(f) < 2 {
		return "", fmt.Errorf("estrutura de campo inválida")
	}
	nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(f[0])))
	if !identRe.MatchString(nome) {
		return "", fmt.Errorf("nome de campo inválido %q", nome)
	}
	tam, dec := int(advplrt.ToFloat(at(f, 2))), int(advplrt.ToFloat(at(f, 3)))
	if tam < 1 {
		tam = 1
	}
	switch strings.ToUpper(strings.TrimSpace(advplrt.ToString(f[1]))) {
	case "C":
		return fmt.Sprintf("%s VARCHAR(%d) DEFAULT ' '", nome, tam), nil
	case "N":
		if tam < dec+1 {
			tam = dec + 1
		}
		return fmt.Sprintf("%s NUMERIC(%d,%d) DEFAULT 0", nome, tam, dec), nil
	case "D":
		return nome + " VARCHAR(8) DEFAULT '        '", nil
	case "L":
		return nome + " VARCHAR(1) DEFAULT 'F'", nil
	case "M":
		return nome + " " + memo, nil
	}
	return "", fmt.Errorf("campo %s: tipo %q não suportado", nome, advplrt.ToString(f[1]))
}

// createWorkTable cria a tabela física com R_E_C_N_O_ e D_E_L_E_T_. O memo
// tenta TEXT (SQLite, Postgres, MSSQL) e depois CLOB (Oracle).
func (v *VM) createWorkTable(real string, fields []advplrt.Value) error {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return fmt.Errorf("nenhum banco de dados conectado")
	}
	var err error
	for _, memo := range []string{"TEXT", "CLOB"} {
		cols := []string{"R_E_C_N_O_ INTEGER PRIMARY KEY", "D_E_L_E_T_ VARCHAR(1) DEFAULT ' '"}
		for _, f := range fields {
			c, e := tmpColumn(arr(f), memo)
			if e != nil {
				return e
			}
			cols = append(cols, c)
		}
		if err = eng.Exec("CREATE TABLE " + real + " (" + strings.Join(cols, ", ") + ")"); err == nil {
			v.workTables = append(v.workTables, real)
			return nil
		}
	}
	return err
}

func (v *VM) dropWorkTable(real string) error {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil
	}
	for i, t := range v.workTables {
		if t == real {
			v.workTables = append(v.workTables[:i], v.workTables[i+1:]...)
			break
		}
	}
	return eng.Exec("DROP TABLE " + real)
}

// dropWorkTables apaga as tabelas de trabalho que o programa não apagou,
// como o fim da thread no Protheus.
func (v *VM) dropWorkTables() {
	for len(v.workTables) > 0 {
		_ = v.dropWorkTable(v.workTables[0])
	}
}

// openWork abre a tabela física com o alias e registra as chaves de ordem.
func (v *VM) openWork(alias, real string, keys [][]string) error {
	alias = strings.ToUpper(alias)
	s := v.dbGenStateFor()
	s.mu.Lock()
	s.physTable[alias] = real
	s.mu.Unlock()
	if v.dbEngine == nil {
		return fmt.Errorf("nenhum banco de dados conectado")
	}
	if err := v.dbEngine.SelectArea(real); err != nil {
		return err
	}
	v.currentAlias = alias
	if oe, ok := v.dbEngine.(orderKeyEngine); ok {
		for i, k := range keys {
			oe.SetOrderKey(fmt.Sprint(i+1), k)
		}
		if len(keys) > 0 {
			oe.SetOrder("1")
		}
	}
	return nil
}

func keyParts(expr string) []string {
	var out []string
	for _, p := range strings.Split(strings.ToUpper(strings.ReplaceAll(expr, " ", "")), "+") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// tmpTable é o estado do FWTemporaryTable.
type tmpTable struct {
	alias, real string
	fields      []advplrt.Value
	indexes     [][]string
}

func (v *VM) callTmpTableMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	t, ok := obj.Native.(*tmpTable)
	if !ok {
		return fmt.Errorf("FWTemporaryTable: objeto sem estado interno")
	}
	ret := advplrt.Value(advplrt.Nil)
	switch method {
	case "NEW":
		if a := getArgString(args, 0, ""); a != "" {
			t.alias = strings.ToUpper(strings.TrimSpace(a))
		}
		if f := arr(getArg(args, 1)); f != nil {
			t.fields = f
		}
		ret = obj
	case "SETFIELDS":
		t.fields = arr(getArg(args, 0))
	case "ADDINDEX":
		var k []string
		for _, c := range strs(getArg(args, 1)) {
			k = append(k, strings.ToUpper(strings.TrimSpace(c)))
		}
		t.indexes = append(t.indexes, k)
	case "CREATE":
		if t.real != "" {
			return fmt.Errorf("FWTemporaryTable: tabela %s já criada", t.alias)
		}
		if t.alias == "" {
			t.alias = tmpName("TT")[:10]
		}
		if len(t.fields) == 0 {
			return fmt.Errorf("FWTemporaryTable %s: sem campos (SetFields)", t.alias)
		}
		real := tmpName("T")
		if err := v.createWorkTable(real, t.fields); err != nil {
			return fmt.Errorf("FWTemporaryTable %s: %w", t.alias, err)
		}
		t.real = real
		if eng, ok := v.tcSQLEngine(); ok {
			for i, k := range t.indexes {
				var cols []string
				for _, p := range k {
					cols = append(cols, mvcFieldOf(p))
				}
				if err := eng.Exec(fmt.Sprintf("CREATE INDEX %s_%d ON %s (%s)", real, i+1, real, strings.Join(cols, ", "))); err != nil {
					return fmt.Errorf("FWTemporaryTable %s: índice %d: %w", t.alias, i+1, err)
				}
			}
		}
		if err := v.openWork(t.alias, real, t.indexes); err != nil {
			return fmt.Errorf("FWTemporaryTable %s: %w", t.alias, err)
		}
		// D e L ficam em colunas texto: o tipo declarado volta na leitura
		// (e no branco do EOF), como no Protheus
		for _, f := range t.fields {
			c := arr(f)
			tipo := strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(c, 1))))
			if tipo != "D" && tipo != "L" {
				continue
			}
			al := strings.ToUpper(t.alias)
			if v.fieldTypes == nil {
				v.fieldTypes = map[string]map[string]dbaccessFieldType{}
			}
			if v.fieldTypes[al] == nil {
				v.fieldTypes[al] = map[string]dbaccessFieldType{}
			}
			v.fieldTypes[al][strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(c, 0))))] = dbaccessFieldType{cType: tipo, size: 8}
		}
	case "DELETE":
		if t.real != "" {
			v.closeWork(t.alias)
			if err := v.dropWorkTable(t.real); err != nil {
				return fmt.Errorf("FWTemporaryTable %s: %w", t.alias, err)
			}
			t.real = ""
		}
	case "ZAP":
		if eng, ok := v.tcSQLEngine(); ok && t.real != "" {
			if err := eng.Exec("DELETE FROM " + t.real); err != nil {
				return err
			}
			_ = v.dbEngine.SelectArea(t.real)
		}
	case "GETALIAS":
		ret = advplrt.NewString(t.alias)
	case "GETREALNAME", "GETTABLENAMEFORQUERY", "GETTABLENAMEFORTCFUNCTIONS":
		ret = advplrt.NewString(t.real)
	default:
		return errSemMetodo(obj, method)
	}
	v.push(ret)
	return nil
}

// mvcFieldOf tira a função da chave: DTOS(X) -> X.
func mvcFieldOf(p string) string {
	if i := strings.Index(p, "("); i > 0 && strings.HasSuffix(p, ")") {
		return strings.TrimSpace(strings.Split(p[i+1:len(p)-1], ",")[0])
	}
	return p
}

// closeWork fecha a área do alias (some o mapeamento e o filtro).
func (v *VM) closeWork(alias string) {
	alias = strings.ToUpper(alias)
	s := v.dbGenStateFor()
	s.mu.Lock()
	real := s.physTable[alias]
	delete(s.physTable, alias)
	delete(s.filters, alias)
	s.mu.Unlock()
	delete(v.navFilter, real)
	if strings.EqualFold(v.currentAlias, alias) {
		v.currentAlias = ""
	}
}

// --- filtro de navegação ---

func (v *VM) filterOK(key string) (bool, error) {
	f := v.navFilter[key]
	if f == nil || v.dbEngine.EOF() || v.dbEngine.BOF() {
		return true, nil
	}
	r, err := v.callBlockSync(f)
	if err != nil {
		return false, err
	}
	return advplrt.ToBool(r), nil
}

// skipFiltered anda na direção dir até um registro que passe no filtro.
func (v *VM) skipFiltered(dir int) error {
	key := strings.ToUpper(v.physAlias(v.currentAlias))
	for {
		ok, err := v.filterOK(key)
		if err != nil || ok {
			return err
		}
		antes := v.dbEngine.RecNo()
		if err := v.dbEngine.Skip(dir); err != nil {
			return err
		}
		// Sem movimento: no começo da tabela (o engine prende no 1º registro)
		// volta para o 1º visível; no fim já está em EOF.
		if dir < 0 && (v.dbEngine.BOF() || v.dbEngine.RecNo() == antes) {
			// GoTop limpa o BOF do engine (filterOK o trata como "sem
			// filtro"); depois de achar o 1º visível o BOF é remarcado.
			if err := v.dbEngine.GoTop(); err != nil {
				return err
			}
			if err := v.skipFiltered(1); err != nil {
				return err
			}
			if b, ok := v.dbEngine.(interface{ SetBOF() }); ok && !v.dbEngine.EOF() {
				b.SetBOF()
			}
			return nil
		}
		if dir > 0 && !v.dbEngine.EOF() && v.dbEngine.RecNo() == antes {
			return fmt.Errorf("filtro: navegação parada no registro %d", antes)
		}
	}
}

func (v *VM) registerLeva3dNatives(n map[string]nativeFn) {
	v.navFilter = map[string]advplrt.Value{}
	v.registerFWRestNatives(n)
	v.registerExcelNatives(n)
	v.registerLeva3eNatives(n)
	v.registerReportNatives(n)
	v.registerBeginSqlNatives(n)
	n["FWTEMPORARYTABLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		obj := advplrt.NewObject("FWTemporaryTable", nil)
		obj.Native = &tmpTable{alias: strings.ToUpper(strings.TrimSpace(getArgString(args, 0, ""))), fields: arr(getArg(args, 1))}
		return obj, nil
	}
	// CriaTrab(aEstrutura, lCria) -> nome: com estrutura e lCria cria a
	// tabela de trabalho (aberta depois por DbUseArea); senão só o nome.
	n["CRIATRAB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// nome curto (arquivo, índice): 8 caracteres, como no Protheus
		nome := fmt.Sprintf("W%07X", (uint64(os.Getpid())*7919+uint64(time.Now().UnixNano()/1000)+uint64(tmpSeq.Add(1))*104729)&0xFFFFFFF)
		if f := arr(getArg(args, 0)); f != nil && !(len(args) > 1 && !advplrt.IsNil(args[1]) && !advplrt.ToBool(args[1])) {
			nome = tmpName("W")
			if err := v.createWorkTable(nome, f); err != nil {
				return advplrt.Nil, fmt.Errorf("CriaTrab: %w", err)
			}
		}
		return advplrt.NewString(nome), nil
	}
	// IndRegua(cAlias, cArquivo, cChave, [cOrdem], [cFiltro], [cMsg], [lMostra])
	// ativa um índice temporário com a chave e o filtro na área do alias.
	n["INDREGUA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		if alias != "" && !strings.EqualFold(alias, v.currentAlias) {
			if _, err := n["DBSELECTAREA"]([]advplrt.Value{advplrt.NewString(alias)}); err != nil {
				return advplrt.Nil, err
			}
		}
		ordem := "R" + strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
		oe, ok := v.dbEngine.(orderKeyEngine)
		if !ok {
			return advplrt.Nil, fmt.Errorf("IndRegua: o banco conectado não aceita índice temporário")
		}
		oe.SetOrderKey(ordem, keyParts(getArgString(args, 2, "")))
		if f := strings.TrimSpace(getArgString(args, 4, "")); f != "" {
			if _, err := n["DBSETFILTER"]([]advplrt.Value{advplrt.Nil, advplrt.NewString(f)}); err != nil {
				return advplrt.Nil, err
			}
		}
		oe.SetOrder(ordem)
		return advplrt.Nil, v.dbEngine.GoTop()
	}
	// RetIndex(cAlias) -> nº de índices do SIX; desfaz índice/filtro temporário.
	n["RETINDEX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, v.currentAlias)))
		if oe, ok := v.dbEngine.(orderKeyEngine); ok && strings.EqualFold(alias, v.currentAlias) {
			oe.SetOrderKey("", nil)
			oe.SetOrder("1")
		}
		delete(v.navFilter, strings.ToUpper(v.physAlias(alias)))
		qtd := 0
		if eng, ok := v.tcSQLEngine(); ok && tableCols(eng, "SIX")["INDICE"] {
			if rows, err := eng.QueryRows("SELECT ORDEM FROM SIX WHERE INDICE = ?", alias); err == nil {
				qtd = len(rows)
			}
		}
		return advplrt.NewNumber(float64(qtd)), nil
	}

	// DbSetFilter(bCondicao, cCondicao): a navegação da área pula os
	// registros fora da condição.
	n["DBSETFILTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b, expr := getArg(args, 0), getArgString(args, 1, "")
		if !isBlock(b) {
			if strings.TrimSpace(expr) == "" {
				return advplrt.Nil, fmt.Errorf("DbSetFilter: sem condição")
			}
			var err error
			if b, err = v.evalMacroString("{|| " + expr + " }"); err != nil {
				return advplrt.Nil, fmt.Errorf("DbSetFilter %q: %w", expr, err)
			}
		}
		v.navFilter[strings.ToUpper(v.physAlias(v.currentAlias))] = b
		s := v.dbGenStateFor()
		s.mu.Lock()
		s.filters[v.dbGenAlias()] = expr
		s.filterCBs[v.dbGenAlias()] = b
		s.mu.Unlock()
		return advplrt.Nil, nil
	}
	n["DBCLEARFILTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		delete(v.navFilter, strings.ToUpper(v.physAlias(v.currentAlias)))
		s := v.dbGenStateFor()
		s.mu.Lock()
		delete(s.filters, v.dbGenAlias())
		delete(s.filterCBs, v.dbGenAlias())
		s.mu.Unlock()
		return advplrt.Nil, nil
	}
	for _, nm := range []string{"DBSKIP", "DBGOTOP", "DBGOBOTTOM"} {
		base, nm := n[nm], nm
		n[nm] = func(args []advplrt.Value) (advplrt.Value, error) {
			r, err := base(args)
			if err != nil || v.dbEngine == nil || len(v.navFilter) == 0 {
				return r, err
			}
			dir := 1
			if nm == "DBGOBOTTOM" || (nm == "DBSKIP" && len(args) > 0 && advplrt.ToFloat(args[0]) < 0) {
				dir = -1
			}
			return r, v.skipFiltered(dir)
		}
	}

	// DbEval(bBloco, [bFor], [bWhile], [nNext], [nRecord], [lRest]): bFor
	// falso pula o registro; bWhile falso encerra; respeita o filtro.
	n["DBEVAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		bloco := getArg(args, 0)
		if !isBlock(bloco) {
			return advplrt.Nil, fmt.Errorf("DbEval: primeiro argumento deve ser um bloco de código")
		}
		if v.dbEngine == nil {
			return advplrt.Nil, nil
		}
		cond := func(b advplrt.Value) (bool, error) {
			if !isBlock(b) {
				return true, nil
			}
			r, err := v.callBlockSync(b)
			return advplrt.ToBool(r), err
		}
		next := int(advplrt.ToFloat(getArg(args, 3)))
		if rec := int(advplrt.ToFloat(getArg(args, 4))); rec > 0 {
			if _, err := n["DBGOTO"]([]advplrt.Value{advplrt.NewNumber(float64(rec))}); err != nil {
				return advplrt.Nil, err
			}
			next = 1
		} else if !advplrt.ToBool(getArg(args, 5)) && next == 0 && advplrt.IsNil(getArg(args, 2)) {
			if _, err := n["DBGOTOP"](nil); err != nil {
				return advplrt.Nil, err
			}
		}
		for i := 0; !v.dbEngine.EOF() && (next == 0 || i < next); i++ {
			if ok, err := cond(getArg(args, 2)); err != nil || !ok {
				return advplrt.Nil, err
			}
			ok, err := cond(getArg(args, 1))
			if err != nil {
				return advplrt.Nil, err
			}
			if ok {
				if _, err := v.callBlockSync(bloco); err != nil {
					return advplrt.Nil, err
				}
			}
			if _, err := n["DBSKIP"](nil); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}

	// Retorno de TCSqlExec no estilo Protheus (0 ok, -1 erro) e lógico; o
	// compilador escolhe pelo uso no fonte (pkg/compiler/tcsqlexec.go).
	tcExec := n["TCSQLEXEC"]
	n["__TCSQLEXECN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := tcExec(args)
		if err != nil || advplrt.ToBool(r) {
			return advplrt.NewNumber(0), err
		}
		return advplrt.NewNumber(-1), nil
	}
	n["__TCSQLEXECL"] = tcExec

	n["SRVDISPLAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := n["ISBLIND"](nil)
		return advplrt.NewBool(!advplrt.ToBool(r)), err
	}
}
