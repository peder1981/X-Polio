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
	"sort"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Posições das propriedades (FWMVCDEF.CH): MODEL_FIELD_* e MVC_VIEW_*.
const (
	mfTitulo, mfTooltip, mfID, mfTipo, mfTam, mfDec = 1, 2, 3, 4, 5, 6
	mfValid, mfWhen, mfValues, mfObrigat, mfInit    = 7, 8, 9, 10, 11
	mfKey, mfNoUpd, mfVirtual, mfCValid, mfLast     = 12, 13, 14, 15, 15

	mvID, mvOrdem, mvTitulo, mvDescr, mvHelp, mvTipo = 1, 2, 3, 4, 5, 6
	mvPict, mvPVar, mvLookup, mvCanChange, mvFolder  = 7, 8, 9, 10, 11
	mvGroup, mvCombo, mvMaxCmb, mvIniBrow, mvVirtual = 12, 13, 14, 15, 16
	mvPictVar, mvInsertLine, mvWidth, mvModal        = 17, 18, 19, 20
	mvLast                                           = 20
)

// mvcField é um campo de estrutura MVC. M e V guardam as propriedades nas
// posições MODEL_FIELD_*/MVC_VIEW_* (GetFields/Get/SetProperty usam as
// mesmas posições); ID/Tipo/Tam/Dec/Titulo/Virtual são cópias tipadas.
type mvcField struct {
	ID, Tipo, Titulo string
	Tam, Dec         int
	Virtual          bool // X3_CONTEXT = "V": não existe na tabela, não grava
	M                [mfLast + 1]advplrt.Value
	V                [mvLast + 1]advplrt.Value
}

func newMvcField(id, tipo, titulo string, tam, dec int) *mvcField {
	f := &mvcField{}
	f.setM(mfID, advplrt.NewString(id))
	f.setM(mfTipo, advplrt.NewString(tipo))
	f.setM(mfTitulo, advplrt.NewString(titulo))
	f.setM(mfTooltip, advplrt.NewString(titulo))
	f.setM(mfTam, advplrt.NewNumber(float64(tam)))
	f.setM(mfDec, advplrt.NewNumber(float64(dec)))
	f.setM(mfValues, advplrt.NewArray(nil))
	f.setM(mfCValid, advplrt.NewString(""))
	for _, i := range []int{mfObrigat, mfKey, mfNoUpd, mfVirtual} {
		f.setM(i, advplrt.False)
	}
	for i := 1; i <= mvLast; i++ {
		f.V[i] = advplrt.NewString("")
	}
	f.V[mvID], f.V[mvTitulo], f.V[mvDescr], f.V[mvTipo] = advplrt.NewString(f.ID), advplrt.NewString(titulo), advplrt.NewString(titulo), advplrt.NewString(f.Tipo)
	f.V[mvHelp], f.V[mvCombo], f.V[mvPVar] = advplrt.NewArray(nil), advplrt.NewArray(nil), advplrt.Nil
	f.V[mvCanChange], f.V[mvVirtual], f.V[mvInsertLine], f.V[mvModal] = advplrt.True, advplrt.False, advplrt.False, advplrt.False
	f.V[mvMaxCmb], f.V[mvWidth] = advplrt.NewNumber(0), advplrt.NewNumber(0)
	return f
}

// setM grava a propriedade de modelo e mantém as cópias tipadas.
func (f *mvcField) setM(i int, x advplrt.Value) {
	if i < 1 || i > mfLast {
		return
	}
	if x == nil {
		x = advplrt.Nil
	}
	f.M[i] = x
	switch i {
	case mfTitulo:
		f.Titulo = advplrt.ToString(x)
	case mfID:
		f.ID = strings.ToUpper(strings.TrimSpace(advplrt.ToString(x)))
		f.V[mvID] = advplrt.NewString(f.ID)
	case mfTipo:
		f.Tipo = strings.ToUpper(strings.TrimSpace(advplrt.ToString(x)))
	case mfTam:
		f.Tam = int(advplrt.ToFloat(x))
	case mfDec:
		f.Dec = int(advplrt.ToFloat(x))
	case mfVirtual:
		f.Virtual = advplrt.ToBool(x)
		f.V[mvVirtual] = advplrt.NewBool(f.Virtual)
	}
}

// setV grava a propriedade de view (ID, título, tipo e virtual também na tipada).
func (f *mvcField) setV(i int, x advplrt.Value) {
	if i < 1 || i > mvLast {
		return
	}
	if x == nil {
		x = advplrt.Nil
	}
	f.V[i] = x
	switch i {
	case mvID:
		f.ID = strings.ToUpper(strings.TrimSpace(advplrt.ToString(x)))
	case mvTitulo:
		f.Titulo = advplrt.ToString(x)
	case mvTipo:
		f.Tipo = strings.ToUpper(strings.TrimSpace(advplrt.ToString(x)))
	case mvVirtual:
		f.Virtual = advplrt.ToBool(x)
	}
}

func (f *mvcField) obrigat() bool { return advplrt.ToBool(f.M[mfObrigat]) }
func (f *mvcField) noUpd() bool   { return advplrt.ToBool(f.M[mfNoUpd]) }

// values: as chaves da lista de valores permitidos ("1=Um" -> "1").
func (f *mvcField) values() []string {
	a, ok := f.M[mfValues].(*advplrt.ArrayValue)
	if !ok {
		return nil
	}
	var out []string
	for _, e := range a.Elements {
		k := advplrt.ToString(e)
		if i := strings.Index(k, "="); i >= 0 {
			k = k[:i]
		}
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// mvcTrigger é um gatilho (AddTrigger / SX7): ao alterar Src, se Pre
// permitir, Dst recebe o resultado de SetV(oSubModelo, cCampo, xValor).
type mvcTrigger struct {
	Src, Dst  string
	Pre, SetV advplrt.Value
}

// mvcStruct é o estado nativo de FWFormModelStruct (Kind 1) ou
// FWFormViewStruct (Kind 2).
type mvcStruct struct {
	Alias    string
	Kind     int
	Fields   []*mvcField
	Triggers []*mvcTrigger
	// metadados de layout da view (FWFormView)
	NoFolder, NoGroups bool
	Groups             [][]advplrt.Value // AddGroup(cId, cTitulo, cFolder, nTipo)
	Folders            [][]advplrt.Value // AddFolder(cId, cTitulo)
	Desc               string
	PK                 []string
}

func (s *mvcStruct) field(id string) *mvcField {
	id = strings.TrimSpace(id)
	for _, f := range s.Fields {
		if strings.EqualFold(f.ID, id) {
			return f
		}
	}
	return nil
}

func (s *mvcStruct) className() string {
	if s.Kind == 2 {
		return "FWFormViewStruct"
	}
	return "FWFormModelStruct"
}

func newMvcStructObject(st *mvcStruct) *advplrt.ObjectValue {
	obj := advplrt.NewObject(st.className(), nil)
	obj.Native = st
	return obj
}

// colunas de sistema que não entram na estrutura do modelo
var mvcColsSistema = map[string]bool{"R_E_C_N_O_": true, "D_E_L_E_T_": true, "R_E_C_D_E_L_": true}

// colunas do SX3 lidas (as que existirem na tabela)
var mvcSX3Cols = []string{"X3_CAMPO", "X3_TIPO", "X3_TAMANHO", "X3_DECIMAL", "X3_TITULO", "X3_DESCRIC",
	"X3_PICTURE", "X3_VALID", "X3_VLDUSER", "X3_WHEN", "X3_RELACAO", "X3_OBRIGAT", "X3_CONTEXT",
	"X3_CBOX", "X3_F3", "X3_VISUAL", "X3_TRIGGER", "X3_FOLDER", "X3_ORDEM", "X3_INIBRW", "X3_PICTVAR",
	"X3_AGRUP"}

// tableCols devolve as colunas da tabela (vazio se não existe). O
// RemoteSQLEngine emula PRAGMA table_info em Postgres/MSSQL/Oracle.
func tableCols(eng SQLEngine, table string) map[string]bool {
	cols := map[string]bool{}
	for _, c := range physColumns(eng, table) {
		cols[c.nome] = true
	}
	return cols
}

type physCol struct{ nome, tipo string }

// physColumns lê as colunas de uma tabela física em qualquer motor: PRAGMA
// (SQLite, e o RemoteSQLEngine o emula em Postgres/MSSQL/Oracle); senão o
// catálogo SQL (information_schema em Postgres/MSSQL, ALL_TAB_COLUMNS no
// Oracle — caso do DBAccess, que não entende PRAGMA); senão as chaves de uma
// linha da tabela (só nomes; tabela vazia sem catálogo fica sem colunas).
func physColumns(eng SQLEngine, table string) []physCol {
	table = strings.ToUpper(table)
	if !identRe.MatchString(table) {
		return nil
	}
	var out []physCol
	add := func(rows []map[string]string, nome, tipo string) []physCol {
		for _, r := range rows {
			out = append(out, physCol{strings.ToUpper(strings.TrimSpace(rowGet(r, nome))), strings.ToUpper(strings.TrimSpace(rowGet(r, tipo)))})
		}
		return out
	}
	if rows, err := eng.QueryRows(fmt.Sprintf("PRAGMA table_info(%s)", table)); err == nil && len(rows) > 0 {
		return add(rows, "name", "type")
	}
	if rows, err := eng.QueryRows("SELECT column_name, data_type FROM information_schema.columns WHERE UPPER(table_name) = ? ORDER BY ordinal_position", table); err == nil && len(rows) > 0 {
		return add(rows, "column_name", "data_type")
	}
	// ponytail: ALL_TAB_COLUMNS sem filtro de OWNER — tabela homônima em
	// outro schema duplicaria colunas; filtrar por USER se aparecer.
	if rows, err := eng.QueryRows("SELECT COLUMN_NAME, DATA_TYPE FROM ALL_TAB_COLUMNS WHERE TABLE_NAME = ? ORDER BY COLUMN_ID", table); err == nil && len(rows) > 0 {
		return add(rows, "COLUMN_NAME", "DATA_TYPE")
	}
	rows, err := eng.QueryRows(fmt.Sprintf("SELECT * FROM %s WHERE R_E_C_N_O_ = (SELECT MIN(R_E_C_N_O_) FROM %s)", table, table))
	if err != nil || len(rows) == 0 {
		return nil
	}
	// ponytail: sem catálogo não há tipo nem ordem física — tudo C, ordem
	// alfabética; o SX3 (caminho normal do FWFormStruct) traz os dois.
	for k := range rows[0] {
		out = append(out, physCol{strings.ToUpper(k), "C"})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].nome < out[j].nome })
	return out
}

// fwFormStruct monta a estrutura (nType 1 modelo, 2 view): SX3 local se
// houver linhas do alias, senão as colunas físicas da tabela. bAval
// (bloco) filtra por campo.
func (v *VM) fwFormStruct(kind int, alias string, bAval advplrt.Value) (*advplrt.ObjectValue, error) {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	if kind != 2 {
		kind = 1
	}
	st := &mvcStruct{Alias: alias, Kind: kind}
	if eng, ok := v.tcSQLEngine(); ok {
		have := tableCols(eng, "SX3")
		var rows []map[string]string
		if have["X3_CAMPO"] && have["X3_ARQUIVO"] {
			var sel []string
			for _, c := range mvcSX3Cols {
				if have[c] {
					sel = append(sel, c)
				}
			}
			order := ""
			if have["X3_ORDEM"] {
				order = " ORDER BY X3_ORDEM"
			}
			var err error
			if rows, err = eng.QueryRows("SELECT "+strings.Join(sel, ", ")+" FROM SX3 WHERE X3_ARQUIVO = ?"+order, alias); err != nil {
				return nil, fmt.Errorf("FWFormStruct: SX3 de %s: %w", alias, err)
			}
		}
		if len(rows) > 0 {
			for _, r := range rows {
				f, err := v.mvcFieldFromSX3(r)
				if err != nil {
					return nil, err
				}
				st.Fields = append(st.Fields, f)
			}
			if err := v.mvcLoadSX7(eng, st, rows); err != nil {
				return nil, err
			}
		} else {
			st.Fields = v.mvcCamposFisicos(eng, alias)
		}
	}
	if isBlock(bAval) {
		kept := st.Fields[:0]
		for _, f := range st.Fields {
			r, err := v.callBlockSync(bAval, advplrt.NewString(f.ID))
			if err != nil {
				return nil, err
			}
			if advplrt.ToBool(r) {
				kept = append(kept, f)
			}
		}
		st.Fields = kept
	}
	return newMvcStructObject(st), nil
}

// mvcExprBlock compila a expressão do dicionário num bloco que recebe os
// parâmetros do MVC (oSubModelo, cCampo, xValor, nLinha, xAnterior).
// Expressão vazia: Nil.
func (v *VM) mvcExprBlock(expr string) (advplrt.Value, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return advplrt.Nil, nil
	}
	b, err := v.evalMacroString("{|oMdl, cField, xValue, nLine, xOldValue| " + expr + " }")
	if err != nil {
		return advplrt.Nil, fmt.Errorf("expressão do dicionário inválida %q: %w", expr, err)
	}
	return b, nil
}

// mvcCombo lê o X3_CBOX ("1=Um;2=Dois" ou "#Funcao()" que devolve a lista).
func (v *VM) mvcCombo(cbox string) (advplrt.Value, error) {
	cbox = strings.TrimSpace(cbox)
	if strings.HasPrefix(cbox, "#") {
		r, err := v.evalMacroString(cbox[1:])
		if err != nil {
			return nil, fmt.Errorf("X3_CBOX %q: %w", cbox, err)
		}
		cbox = advplrt.ToString(r)
	}
	var el []advplrt.Value
	for _, p := range strings.Split(cbox, ";") {
		if p = strings.TrimSpace(p); p != "" {
			el = append(el, advplrt.NewString(p))
		}
	}
	return advplrt.NewArray(el), nil
}

func (v *VM) mvcFieldFromSX3(r map[string]string) (*mvcField, error) {
	g := func(c string) string { return strings.TrimSpace(rowGet(r, c)) }
	tam, _ := strconv.Atoi(g("X3_TAMANHO"))
	dec, _ := strconv.Atoi(g("X3_DECIMAL"))
	f := newMvcField(g("X3_CAMPO"), g("X3_TIPO"), g("X3_TITULO"), tam, dec)
	if d := g("X3_DESCRIC"); d != "" {
		f.setM(mfTooltip, advplrt.NewString(d))
		f.V[mvDescr] = advplrt.NewString(d)
	}
	valid := g("X3_VALID")
	if u := g("X3_VLDUSER"); u != "" {
		if valid != "" {
			valid = "(" + valid + ") .And. (" + u + ")"
		} else {
			valid = u
		}
	}
	for _, e := range []struct {
		i    int
		expr string
	}{{mfValid, valid}, {mfWhen, g("X3_WHEN")}, {mfInit, g("X3_RELACAO")}} {
		b, err := v.mvcExprBlock(e.expr)
		if err != nil {
			return nil, fmt.Errorf("SX3 %s: %w", f.ID, err)
		}
		f.setM(e.i, b)
	}
	f.setM(mfCValid, advplrt.NewString(valid))
	combo, err := v.mvcCombo(g("X3_CBOX"))
	if err != nil {
		return nil, fmt.Errorf("SX3 %s: %w", f.ID, err)
	}
	f.setM(mfValues, combo)
	f.V[mvCombo] = combo
	// X3_OBRIGAT vem codificado no dicionário real: qualquer marca = obrigatório
	f.setM(mfObrigat, advplrt.NewBool(g("X3_OBRIGAT") != ""))
	f.setM(mfVirtual, advplrt.NewBool(strings.EqualFold(g("X3_CONTEXT"), "V")))
	f.V[mvOrdem] = advplrt.NewString(g("X3_ORDEM"))
	f.V[mvPict] = advplrt.NewString(rowGet(r, "X3_PICTURE"))
	f.V[mvLookup] = advplrt.NewString(g("X3_F3"))
	f.V[mvCanChange] = advplrt.NewBool(!strings.EqualFold(g("X3_VISUAL"), "V"))
	f.V[mvFolder] = advplrt.NewString(g("X3_FOLDER"))
	f.V[mvGroup] = advplrt.NewString(g("X3_AGRUP"))
	f.V[mvIniBrow] = advplrt.NewString(g("X3_INIBRW"))
	f.V[mvPictVar] = advplrt.NewString(g("X3_PICTVAR"))
	return f, nil
}

// mvcLoadSX7 carrega os gatilhos do SX7 dos campos com X3_TRIGGER = "S".
func (v *VM) mvcLoadSX7(eng SQLEngine, st *mvcStruct, sx3 []map[string]string) error {
	if len(tableCols(eng, "SX7")) == 0 {
		return nil // sem SX7 no banco: nenhum gatilho de dicionário
	}
	for _, r := range sx3 {
		if !strings.EqualFold(strings.TrimSpace(rowGet(r, "X3_TRIGGER")), "S") {
			continue
		}
		campo := strings.ToUpper(strings.TrimSpace(rowGet(r, "X3_CAMPO")))
		rows, err := eng.QueryRows("SELECT X7_SEQUENC, X7_REGRA, X7_CDOMIN, X7_SEEK, X7_ALIAS, X7_ORDEM, X7_CHAVE, X7_CONDIC FROM SX7 WHERE X7_CAMPO = ? ORDER BY X7_SEQUENC", campo)
		if err != nil {
			return fmt.Errorf("SX7 de %s: %w", campo, err)
		}
		for _, t := range rows {
			g := func(c string) string { return strings.TrimSpace(rowGet(t, c)) }
			ordem, _ := strconv.Atoi(g("X7_ORDEM"))
			trg, err := v.fwStruTrigger(campo, g("X7_CDOMIN"), g("X7_REGRA"), strings.EqualFold(g("X7_SEEK"), "S"),
				g("X7_ALIAS"), ordem, g("X7_CHAVE"), g("X7_CONDIC"))
			if err != nil {
				return fmt.Errorf("SX7 %s/%s: %w", campo, g("X7_SEQUENC"), err)
			}
			st.Triggers = append(st.Triggers, trg)
		}
	}
	return nil
}

// mvcTrgSeek é um gatilho com X7_SEEK: posiciona o alias pela chave antes
// de avaliar a regra.
type mvcTrgSeek struct {
	alias, chave, regra string
	ordem               int
}

// fwStruTrigger monta o gatilho de FwStruTrigger / SX7.
func (v *VM) fwStruTrigger(dom, cdom, regra string, seek bool, alias string, ordem int, chave, condic string) (*mvcTrigger, error) {
	t := &mvcTrigger{Src: strings.ToUpper(strings.TrimSpace(dom)), Dst: strings.ToUpper(strings.TrimSpace(cdom))}
	if strings.TrimSpace(condic) == "" {
		condic = ".T."
	}
	var err error
	if t.Pre, err = v.mvcExprBlock(condic); err != nil {
		return nil, err
	}
	if seek && strings.TrimSpace(alias) != "" {
		v.trgSeeks = append(v.trgSeeks, &mvcTrgSeek{alias: strings.TrimSpace(alias), chave: chave, regra: regra, ordem: ordem})
		t.SetV, err = v.mvcExprBlock(fmt.Sprintf("__MvcTrgSeek(%d)", len(v.trgSeeks)))
	} else {
		t.SetV, err = v.mvcExprBlock(regra)
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// mvcCamposFisicos lê as colunas da tabela física (SQLite: PRAGMA;
// demais: information_schema). Tipo por afinidade: numérico -> N, resto C.
func (v *VM) mvcCamposFisicos(eng SQLEngine, alias string) []*mvcField {
	fis := alias
	if fn, ok := v.natives["RETSQLNAME"]; ok {
		if r, err := fn.Fn([]advplrt.Value{advplrt.NewString(alias)}); err == nil {
			fis = advplrt.ToString(r)
		}
	}
	if !identRe.MatchString(fis) {
		return nil
	}
	cols := physColumns(eng, fis)
	var out []*mvcField
	for _, c := range cols {
		nome := strings.ToUpper(c.nome)
		if mvcColsSistema[nome] {
			continue
		}
		tipo := "C"
		t := strings.ToUpper(c.tipo)
		for _, n := range []string{"INT", "REAL", "NUMERIC", "DECIMAL", "DOUBLE", "FLOAT"} {
			if strings.Contains(t, n) {
				tipo = "N"
			}
		}
		f := newMvcField(nome, tipo, nome, 0, 0)
		f.V[mvOrdem] = advplrt.NewString(fmt.Sprintf("%02d", len(out)+1))
		out = append(out, f)
	}
	return out
}

// getFields: um array por campo, nas posições MODEL_FIELD_* ou MVC_VIEW_*.
func (st *mvcStruct) getFields() advplrt.Value {
	el := make([]advplrt.Value, 0, len(st.Fields))
	for _, f := range st.Fields {
		src := f.M[1:]
		if st.Kind == 2 {
			src = f.V[1:]
		}
		props := make([]advplrt.Value, len(src))
		for i, x := range src {
			if x == nil {
				x = advplrt.Nil
			}
			props[i] = x
		}
		el = append(el, advplrt.NewArray(props))
	}
	return advplrt.NewArray(el)
}

func (st *mvcStruct) setProp(f *mvcField, i int, x advplrt.Value) {
	if st.Kind == 2 {
		f.setV(i, x)
	} else {
		f.setM(i, x)
	}
}

func (v *VM) callMvcStructMethod(st *mvcStruct, obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "NEW":
		return v.push(obj)
	case "GETFIELDS":
		return v.push(st.getFields())
	case "ADDFIELD":
		// os argumentos seguem as posições MODEL_FIELD_* (modelo) ou
		// MVC_VIEW_* (view): AddField(cTitulo, cTooltip, cIdField, cTipo,
		// nTam, nDec, bValid, bWhen, aValues, lObrigat, bInit, lKey,
		// lNoUpd, lVirtual, cValid) / AddField(cIdField, cOrdem, cTitulo,
		// cDescr, aHelp, cTipo, cPicture, bPictVar, cLookUp, lCanChange,
		// cFolder, cGroup, aCombo, nMaxLenCombo, cIniBrow, lVirtual,
		// cPictVar, lInsertLine, nWidth)
		idPos := mfID
		if st.Kind == 2 {
			idPos = mvID
		}
		id := strings.ToUpper(strings.TrimSpace(getArgString(args, idPos-1, "")))
		if id == "" {
			return fmt.Errorf("AddField: campo sem identificador")
		}
		f := st.field(id)
		if f == nil {
			f = newMvcField(id, "C", id, 0, 0)
			st.Fields = append(st.Fields, f)
		}
		for i, a := range args {
			if a != nil && !advplrt.IsNil(a) {
				st.setProp(f, i+1, a)
			}
		}
		return v.push(advplrt.Nil)
	case "REMOVEFIELD":
		id := strings.TrimSpace(getArgString(args, 0, ""))
		for i, f := range st.Fields {
			if strings.EqualFold(f.ID, id) {
				st.Fields = append(st.Fields[:i], st.Fields[i+1:]...)
				break
			}
		}
		return v.push(advplrt.Nil)
	case "HASFIELD":
		return v.push(advplrt.NewBool(st.field(getArgString(args, 0, "")) != nil))
	case "SETPROPERTY":
		// SetProperty(cCampo | "*" | aCampos, nPropriedade, xValor)
		n := int(advplrt.ToFloat(getArg(args, 1)))
		var alvo []*mvcField
		switch a := getArg(args, 0).(type) {
		case *advplrt.ArrayValue:
			for _, e := range a.Elements {
				if f := st.field(advplrt.ToString(e)); f != nil {
					alvo = append(alvo, f)
				}
			}
		default:
			id := strings.TrimSpace(advplrt.ToString(a))
			if id == "*" {
				alvo = st.Fields
			} else if f := st.field(id); f != nil {
				alvo = []*mvcField{f}
			} else {
				return fmt.Errorf("SetProperty: campo %s não existe na estrutura", id)
			}
		}
		for _, f := range alvo {
			st.setProp(f, n, getArg(args, 2))
		}
		return v.push(advplrt.True)
	case "GETPROPERTY":
		f := st.field(getArgString(args, 0, ""))
		n := int(advplrt.ToFloat(getArg(args, 1)))
		var x advplrt.Value
		if f != nil {
			if st.Kind == 2 && n >= 1 && n <= mvLast {
				x = f.V[n]
			} else if st.Kind != 2 && n >= 1 && n <= mfLast {
				x = f.M[n]
			}
		}
		if x == nil {
			x = advplrt.Nil
		}
		return v.push(x)
	case "ADDTRIGGER":
		st.Triggers = append(st.Triggers, &mvcTrigger{Src: strings.ToUpper(strings.TrimSpace(getArgString(args, 0, ""))),
			Dst: strings.ToUpper(strings.TrimSpace(getArgString(args, 1, ""))), Pre: getArg(args, 2), SetV: getArg(args, 3)})
		return v.push(advplrt.Nil)
	case "ADDTABLE":
		// AddTable(cAlias, aPK, cDescricao)
		st.Alias = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		st.PK = nil
		if a, ok := getArg(args, 1).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				st.PK = append(st.PK, advplrt.ToString(e))
			}
		}
		st.Desc = getArgString(args, 2, "")
		return v.push(advplrt.Nil)
	case "GETTABLE":
		pk := make([]advplrt.Value, len(st.PK))
		for i, k := range st.PK {
			pk[i] = advplrt.NewString(k)
		}
		return v.push(advplrt.NewArray([]advplrt.Value{advplrt.NewString(st.Alias), advplrt.NewArray(pk), advplrt.NewString(st.Desc)}))
	case "SETNOFOLDER":
		st.NoFolder = true
		return v.push(advplrt.Nil)
	case "SETNOGROUPS":
		st.NoGroups = true
		return v.push(advplrt.Nil)
	case "ADDGROUP":
		st.Groups = append(st.Groups, append([]advplrt.Value(nil), args...))
		return v.push(advplrt.Nil)
	case "ADDFOLDER":
		st.Folders = append(st.Folders, append([]advplrt.Value(nil), args...))
		return v.push(advplrt.Nil)
	case "ADDINDEX", "SETPRIMARYKEY", "DEACTIVATE", "ACTIVATE":
		// índices de estrutura servem à tela de pesquisa; a gravação usa
		// R_E_C_N_O_ e a relação do modelo
		return v.push(advplrt.Nil)
	}
	return fmt.Errorf("unknown method %s on object %s", method, st.className())
}

// rowGet lê a coluna da linha sem depender da caixa da chave devolvida pelo engine.
func rowGet(r map[string]string, col string) string {
	if v, ok := r[col]; ok {
		return v
	}
	for k, v := range r {
		if strings.EqualFold(k, col) {
			return v
		}
	}
	return ""
}
