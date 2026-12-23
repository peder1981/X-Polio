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
	"io"
	"os"
	"strings"
	"sync"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 3 de compatibilidade Protheus (funções sem tela), pela ordem de uso
// nos fontes dos projetos: transação, ExecAuto e log, dicionário, sequência
// (SXE/SX8), aHeader/aCols e utilitários.

// tranEntry é um Begin Transaction aberto: profundidade de frames e de
// Try/Catch no início (um erro capturado fora dele desfaz a transação).
type tranEntry struct {
	depth, tries int
	own          bool        // abriu a transação no banco (o Begin mais externo)
	tx           mvcTxEngine // motor em que a transação foi aberta
}

func (v *VM) txEngine() mvcTxEngine {
	t, _ := v.dbEngine.(mvcTxEngine)
	return t
}

func (v *VM) beginTran() error { return v.beginTranOn(v.dbEngine) }

// beginTranOn abre um Begin Transaction no motor eng (o do MVC pode ser a
// conexão própria da VM). Aninhado participa da transação já aberta.
func (v *VM) beginTranOn(eng any) error {
	e := tranEntry{depth: v.frameBase + len(v.frames)}
	if v.current != nil {
		e.tries = len(v.current.TryCatches)
	}
	if len(v.trans) == 0 {
		if tx, ok := eng.(mvcTxEngine); ok {
			if in, ok := eng.(interface{ InTx() bool }); !ok || !in.InTx() {
				if err := tx.BeginTx(); err != nil {
					return err
				}
				e.own, e.tx = true, tx
			}
		}
		v.tranDisarmed = false
	}
	v.trans = append(v.trans, e)
	return nil
}

// endTran fecha o Begin mais interno; o mais externo confirma (ou não, se
// houve DisarmTransaction).
func (v *VM) endTran(commit bool) error {
	n := len(v.trans)
	if n == 0 {
		return nil
	}
	e := v.trans[n-1]
	v.trans = v.trans[:n-1]
	if !e.own || v.tranDisarmed {
		return nil
	}
	if commit {
		return e.tx.CommitTx()
	}
	return e.tx.RollbackTx()
}

// tranUnwind desfaz os Begin Transaction cujo bloco foi abandonado por um
// erro capturado em (depth, tries) — ou todos, se ninguém capturou. Devolve
// o primeiro erro de rollback.
func (v *VM) tranUnwind(depth, tries int) error {
	depth += v.frameBase
	var first error
	for n := len(v.trans); n > 0; n = len(v.trans) {
		e := v.trans[n-1]
		if e.depth < depth || (e.depth == depth && e.tries <= tries) {
			break
		}
		if err := v.endTran(false); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// tranOnReturn: Return de dentro de um Begin Transaction fecha (confirma)
// os blocos abertos naquele frame; um COMMIT que falha vira erro do Return.
func (v *VM) tranOnReturn() error {
	var first error
	for n := len(v.trans); n > 0 && v.trans[n-1].depth >= v.frameBase+len(v.frames); n = len(v.trans) {
		if err := v.endTran(first == nil); err != nil && first == nil {
			first = advplrt.NewError("End Transaction: " + err.Error())
		}
	}
	return first
}

// --- sequência SXE/SX8 (GetSXENum) ---

var (
	sx8Mu        sync.Mutex
	sx8Reserved  = map[string]map[string]bool{} // tabela|campo -> números reservados no processo
	sx8Confirmed = map[string]string{}          // maior número confirmado
)

type sx8Res struct{ key, num string }

// soma1 soma 1 a uma sequência numérica mantendo a largura ("000009" ->
// "000010"). ponytail: sequência com letras ou só noves (estouro) dá erro
// — a regra do Protheus para esses casos não foi confirmada em fonte.
func soma1(s string) (string, error) {
	b := []byte(s)
	for _, c := range b {
		if c < '0' || c > '9' {
			return "", fmt.Errorf("Soma1(%q): sequência com caractere não numérico não suportada", s)
		}
	}
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < '9' {
			b[i]++
			return string(b), nil
		}
		b[i] = '0'
	}
	return "", fmt.Errorf("Soma1(%q): estouro da sequência não suportado", s)
}

// somaProtheus é o Soma1 do Protheus (medido no build 7.00.210324P): só
// dígitos (espaço vale zero) e não todos '9' -> incremento decimal na mesma
// largura; caso contrário incremento em base 36 (0-9 depois A-Z) com vai-um
// da direita para a esquerda. Estouro (tudo 'Z') vira nTam zeros (nTam<0 =
// não informado -> seis zeros); fora do estouro nTam é ignorado. Minúscula
// conta como a maiúscula no cálculo (vai-um de 'z' não foi medido); o
// caractere minúsculo que não muda é preservado.
func somaProtheus(s string, tam int) string {
	if s == "" {
		return ""
	}
	b := []byte(s)
	soDig, todos9 := true, true
	for i, c := range b {
		// medido: "A-9" vira "A0A"; todo caractere fora de [0-9A-Za-z] zera
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			b[i] = '0'
			c = '0'
		}
		if c < '0' || c > '9' {
			soDig = false
		}
		if c != '9' {
			todos9 = false
		}
	}
	if soDig && !todos9 {
		for i := len(b) - 1; i >= 0; i-- {
			if b[i] < '9' {
				b[i]++
				break
			}
			b[i] = '0'
		}
		return string(b)
	}
	for i := len(b) - 1; i >= 0; i-- {
		switch c := b[i]; {
		case c >= '0' && c < '9', c >= 'A' && c < 'Z', c >= 'a' && c < 'z':
			b[i]++
			return string(b)
		case c == '9':
			b[i] = 'A'
			return string(b)
		default: // 'Z'/'z' ou outro caractere: zera e vai um
			b[i] = '0'
		}
	}
	if tam < 0 {
		tam = 6
	}
	return strings.Repeat("0", tam)
}

func maxSeq(a, b string) string {
	if len(strings.TrimSpace(a)) == 0 {
		return b
	}
	if strings.TrimSpace(b) > strings.TrimSpace(a) {
		return b
	}
	return a
}

func (v *VM) getSXENum(alias, campo string) (string, error) {
	alias, campo = strings.ToUpper(strings.TrimSpace(alias)), strings.ToUpper(strings.TrimSpace(campo))
	eng, ok := v.tcSQLEngine()
	if !ok {
		return "", fmt.Errorf("GetSXENum: nenhum banco de dados conectado")
	}
	if !identRe.MatchString(campo) {
		return "", fmt.Errorf("GetSXENum: campo inválido %q", campo)
	}
	fis, err := v.mvcPhys(alias)
	if err != nil {
		return "", err
	}
	rows, err := eng.QueryRows("SELECT MAX(" + campo + ") AS M FROM " + fis)
	if err != nil {
		return "", fmt.Errorf("GetSXENum: %w", err)
	}
	atual := ""
	if len(rows) > 0 {
		atual = strings.TrimSpace(rowGet(rows[0], "M"))
	}
	tam := 0
	if t := v.sx3Value(campo, "X3_TAMANHO"); t != "" {
		fmt.Sscan(t, &tam)
	}
	key := fis + "|" + campo
	if err := sxeTable(eng); err != nil {
		return "", err
	}
	// reservas de outros processos (tabela de controle no banco)
	if rows, err := eng.QueryRows("SELECT MAX(NUM) AS M FROM XPOLIO_SXE WHERE CHAVE = ?", key); err != nil {
		return "", fmt.Errorf("GetSXENum: %w", err)
	} else if len(rows) > 0 {
		atual = maxSeq(atual, strings.TrimSpace(rowGet(rows[0], "M")))
	}
	sx8Mu.Lock()
	defer sx8Mu.Unlock()
	atual = maxSeq(atual, sx8Confirmed[key])
	for r := range sx8Reserved[key] {
		atual = maxSeq(atual, r)
	}
	if tam == 0 {
		tam = len(atual)
	}
	if tam == 0 {
		return "", fmt.Errorf("GetSXENum: tamanho de %s desconhecido (sem SX3 e tabela vazia)", campo)
	}
	if len(atual) < tam {
		atual = strings.Repeat("0", tam-len(atual)) + atual
	}
	prox, err := soma1(atual)
	if err != nil {
		return "", err
	}
	// a chave primária recusa o número que outro processo reservou ao mesmo
	// tempo: erro explícito em vez de número repetido
	if err := eng.Exec("INSERT INTO XPOLIO_SXE (CHAVE, NUM) VALUES (?, ?)", key, prox); err != nil {
		return "", fmt.Errorf("GetSXENum: reserva de %s %s: %w", key, prox, err)
	}
	if sx8Reserved[key] == nil {
		sx8Reserved[key] = map[string]bool{}
	}
	sx8Reserved[key][prox] = true
	v.sx8 = append(v.sx8, sx8Res{key, prox})
	return prox, nil
}

func (v *VM) endSX8(confirm bool) error {
	n := len(v.sx8)
	if n == 0 {
		return nil
	}
	r := v.sx8[n-1]
	v.sx8 = v.sx8[:n-1]
	// confirmado, o número está gravado na tabela; desfeito, fica livre
	if eng, ok := v.tcSQLEngine(); ok {
		if err := eng.Exec("DELETE FROM XPOLIO_SXE WHERE CHAVE = ? AND NUM = ?", r.key, r.num); err != nil {
			return fmt.Errorf("SX8: %w", err)
		}
	}
	sx8Mu.Lock()
	defer sx8Mu.Unlock()
	delete(sx8Reserved[r.key], r.num)
	if confirm {
		sx8Confirmed[r.key] = maxSeq(sx8Confirmed[r.key], r.num)
	}
	return nil
}

// sxeTable cria, no primeiro uso, a tabela de controle das reservas do
// GetSXENum (DDL comum aos 4 bancos). ponytail: no Oracle o CREATE faz
// commit implícito — só acontece uma vez por banco.
func sxeTable(eng SQLEngine) error {
	if tableExists(eng, "XPOLIO_SXE") {
		return nil
	}
	err := eng.Exec("CREATE TABLE XPOLIO_SXE (CHAVE VARCHAR(80) NOT NULL, NUM VARCHAR(40) NOT NULL, PRIMARY KEY (CHAVE, NUM))")
	if err != nil && !tableExists(eng, "XPOLIO_SXE") { // outro processo pode ter criado
		return fmt.Errorf("GetSXENum: tabela de controle: %w", err)
	}
	return nil
}

// sx3Value lê uma coluna do SX3 do campo ("" se não houver SX3/coluna).
func (v *VM) sx3Value(campo, col string) string {
	campo, col = strings.ToUpper(strings.TrimSpace(campo)), strings.ToUpper(strings.TrimSpace(col))
	eng, ok := v.tcSQLEngine()
	if !ok || !identRe.MatchString(col) {
		return ""
	}
	rows, err := l4Query(eng, "SELECT "+col+" AS V FROM SX3 WHERE RTRIM(X3_CAMPO) = ?", campo)
	if err != nil || len(rows) == 0 {
		return ""
	}
	return strings.TrimRight(rowGet(rows[0], "V"), " ")
}

// gdArrays devolve aHeader/aCols (parâmetros ou as Private) e a posição.
func (v *VM) gdArrays(header, cols advplrt.Value) (*advplrt.ArrayValue, *advplrt.ArrayValue) {
	if advplrt.IsNil(header) {
		header = v.dynEnv["AHEADER"]
	}
	if advplrt.IsNil(cols) {
		cols = v.dynEnv["ACOLS"]
	}
	h, _ := header.(*advplrt.ArrayValue)
	c, _ := cols.(*advplrt.ArrayValue)
	return h, c
}

func gdPos(h *advplrt.ArrayValue, campo string) int {
	if h == nil {
		return 0
	}
	campo = strings.ToUpper(strings.TrimSpace(campo))
	for i, e := range h.Elements {
		if col, ok := e.(*advplrt.ArrayValue); ok && len(col.Elements) > 1 &&
			strings.ToUpper(strings.TrimSpace(advplrt.ToString(col.Elements[1]))) == campo {
			return i + 1
		}
	}
	return 0
}

func (v *VM) gdLine(arg advplrt.Value) int {
	if !advplrt.IsNil(arg) {
		return int(advplrt.ToFloat(arg))
	}
	return int(advplrt.ToFloat(v.dynEnv["N"]))
}

func (v *VM) registerLeva3Natives(n map[string]nativeFn) {
	str := advplrt.NewString

	// --- transação ---
	n["BEGINTRAN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.beginTran()
	}
	n["ENDTRAN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.endTran(true)
	}
	// DisarmTransaction(): desfaz já a transação aberta; o End Transaction
	// do bloco não confirma mais nada.
	n["DISARMTRANSACTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(v.trans) == 0 || v.tranDisarmed {
			return advplrt.Nil, nil
		}
		v.tranDisarmed = true
		if v.trans[0].own {
			return advplrt.Nil, v.trans[0].tx.RollbackTx()
		}
		return advplrt.Nil, nil
	}
	n["INTRANSACT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(len(v.trans) > 0 && !v.tranDisarmed), nil
	}

	// --- ExecAuto e log ---
	n["MSEXECAUTO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.autoLog = nil
		v.autoDepth++
		defer func() { v.autoDepth-- }()
		if len(args) == 0 || !isBlock(args[0]) {
			return advplrt.Nil, fmt.Errorf("MsExecAuto: o primeiro parâmetro deve ser um bloco de código")
		}
		_, err := v.callBlockSync(args[0], args[1:]...)
		return advplrt.Nil, err
	}
	n["AUTOGRLOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.autoLog = append(v.autoLog, getArgString(args, 0, ""))
		return advplrt.Nil, nil
	}
	n["GETAUTOGRLOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		out := make([]advplrt.Value, len(v.autoLog))
		for i, l := range v.autoLog {
			out[i] = str(l)
		}
		return advplrt.NewArray(out), nil
	}
	// MostraErro([cPath], [cArquivo]) -> texto do log; grava em arquivo se
	// pedido, mostra na tela se houver uma e limpa o log.
	n["MOSTRAERRO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		txt := strings.Join(v.autoLog, "\r\n")
		v.autoLog = nil
		if arq := getArgString(args, 0, "") + getArgString(args, 1, ""); strings.TrimSpace(arq) != "" {
			if err := os.WriteFile(normPath(arq), []byte(txt), 0o644); err != nil {
				return str(txt), fmt.Errorf("MostraErro: %w", err)
			}
		} else if v.uiProvider != nil && txt != "" {
			v.uiProvider.MsgStop(txt, "Erro")
		}
		return str(txt), nil
	}
	help := n["HELP"]
	n["HELP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.autoDepth == 0 {
			return help(args)
		}
		msg := strings.TrimSpace(getArgString(args, 4, ""))
		if msg == "" {
			msg = strings.TrimSpace(getArgString(args, 2, ""))
		}
		v.autoLog = append(v.autoLog, msg)
		if _, ok := v.dynEnv["LMSERROAUTO"]; ok {
			v.dynEnv["LMSERROAUTO"] = advplrt.True
		}
		if m := v.mvcActive; m != nil && m.Active {
			return help(args) // vira a mensagem de erro do modelo
		}
		return advplrt.Nil, nil
	}
	if rot := n["FWMVCROTAUTO"]; rot != nil {
		n["FWMVCROTAUTO"] = func(args []advplrt.Value) (advplrt.Value, error) {
			r, err := rot(args)
			if err == nil && !advplrt.ToBool(r) {
				if o, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
					if m, ok := o.Native.(*mvcModel); ok && m.Err[5] != nil {
						if msg := advplrt.ToString(m.Err[5]); msg != "" {
							v.autoLog = append(v.autoLog, msg)
						}
					}
				}
			}
			return r, err
		}
	}

	// --- dicionário ---
	n["RETTITLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(v.sx3Value(getArgString(args, 0, ""), "X3_TITULO")), nil
	}
	n["GETSX3CACHE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(v.sx3Value(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
	}
	n["PESQPICT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(v.sx3Value(getArgString(args, 1, ""), "X3_PICTURE")), nil
	}
	n["X3PICTURE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(v.sx3Value(getArgString(args, 0, ""), "X3_PICTURE")), nil
	}

	// --- sequência ---
	n["GETSXENUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := v.getSXENum(getArgString(args, 0, ""), getArgString(args, 1, ""))
		return str(r), err
	}
	n["CONFIRMSX8"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.endSX8(true)
	}
	n["ROLLBACKSX8"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.endSX8(false)
	}
	n["SOMA1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if advplrt.IsNil(getArg(args, 0)) {
			return advplrt.Nil, advplrt.NewError("argument error in function Len() on FWSOMA1")
		}
		tam := -1
		if x := getArg(args, 1); !advplrt.IsNil(x) {
			tam = int(advplrt.ToFloat(x))
		}
		return str(somaProtheus(getArgString(args, 0, ""), tam)), nil
	}

	// --- aHeader/aCols ---
	n["GDFIELDPOS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h, _ := v.gdArrays(getArg(args, 1), advplrt.Nil)
		return advplrt.NewNumber(float64(gdPos(h, getArgString(args, 0, "")))), nil
	}
	// GdFieldGet(cCampo, [nLinha], [lReadVar], [aHeader], [aCols])
	n["GDFIELDGET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h, c := v.gdArrays(getArg(args, 3), getArg(args, 4))
		p, l := gdPos(h, getArgString(args, 0, "")), v.gdLine(getArg(args, 1))
		if p == 0 || c == nil || l < 1 || l > len(c.Elements) {
			return advplrt.Nil, nil
		}
		row, ok := c.Elements[l-1].(*advplrt.ArrayValue)
		if !ok || p > len(row.Elements) {
			return advplrt.Nil, nil
		}
		return row.Elements[p-1], nil
	}
	// GdFieldPut(cCampo, xValor, [nLinha], [aHeader], [aCols])
	n["GDFIELDPUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h, c := v.gdArrays(getArg(args, 3), getArg(args, 4))
		p, l := gdPos(h, getArgString(args, 0, "")), v.gdLine(getArg(args, 2))
		if p == 0 || c == nil || l < 1 || l > len(c.Elements) {
			return advplrt.Nil, nil
		}
		if row, ok := c.Elements[l-1].(*advplrt.ArrayValue); ok && p <= len(row.Elements) {
			row.Elements[p-1] = getArg(args, 1)
		}
		return advplrt.Nil, nil
	}

	// --- ambiente e rotina ---
	n["FUNNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.funName != "" {
			return str(v.funName), nil
		}
		for _, f := range v.frames {
			fi := v.bc.Functions[f.FuncName]
			if fi == nil || f.FuncName == "main" {
				continue
			}
			nome := strings.ToUpper(f.FuncName)
			if fi.IsUser && !strings.HasPrefix(nome, "U_") {
				nome = "U_" + nome
			}
			return str(nome), nil
		}
		return str(""), nil
	}
	n["SETFUNNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.funName = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		return advplrt.Nil, nil
	}
	// IsBlind(): .T. sem interface (job, REST, advplc run de console).
	n["ISBLIND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.uiProvider == nil && v.mvcUI == nil), nil
	}
	// RetCodUsr(): código do usuário logado (__cUserID); sem login, o
	// administrador "000000".
	n["RETCODUSR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if u, ok := v.dynEnv["__CUSERID"]; ok && strings.TrimSpace(advplrt.ToString(u)) != "" {
			return str(advplrt.ToString(u)), nil
		}
		return str("000000"), nil
	}
	n["RPCSETTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, nil // tipo de licença: sem efeito fora do AppServer
	}
	n["RPCCLEARENV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.filialAtiva = ""
		v.opsProtheus = false // fecha o ambiente: aritmética do X-Polio
		return advplrt.True, nil
	}
	// MsAdvSize(): área útil da janela {esq, topo, dir, fundo, larg, alt,
	// topo da janela}. ponytail: tela fixa 1366x768 — as coordenadas não
	// posicionam nada na web/Fyne, só dimensionam diálogos.
	n["MSADVSIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nums := []float64{0, 30, 683, 334, 1366, 668, 0, 5}
		out := make([]advplrt.Value, len(nums))
		for i, x := range nums {
			out[i] = advplrt.NewNumber(x)
		}
		return advplrt.NewArray(out), nil
	}

	// --- texto e arquivo ---
	n["MSSEEK"] = n["DBSEEK"]
	// FormatIn("A/B", "/") -> "('A','B')" para cláusula IN.
	n["FORMATIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		partes := strings.Split(getArgString(args, 0, ""), getArgString(args, 1, ","))
		for i, p := range partes {
			partes[i] = db.SQLString(p, v.sqlBackslash())
		}
		return str("(" + strings.Join(partes, ",") + ")"), nil
	}
	// Separa(cTexto, cSep, [lVazio]) -> array; lVazio (.F.) mantém vazios.
	n["SEPARA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		texto, sep := getArgString(args, 0, ""), getArgString(args, 1, ",")
		vazio := advplrt.ToBool(getArg(args, 2))
		var out []advplrt.Value
		if texto != "" {
			for _, p := range strings.Split(texto, sep) {
				if p != "" || vazio {
					out = append(out, str(p))
				}
			}
		}
		return advplrt.NewArray(out), nil
	}
	v.registerLeva3DialogNatives(n)
	v.registerLeva3cNatives(n)
	v.registerLeva3dNatives(n)
	v.registerLeva4Natives(n)
	v.registerLeva5Natives(n)
	v.registerLeva6Natives(n)
	v.registerLeva8bTela(n)
	n["__COPYFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(copyFile(normPath(getArgString(args, 0, "")), normPath(getArgString(args, 1, ""))) == nil), nil
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
