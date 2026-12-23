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
	"errors"
	"github.com/advpl/compiler/pkg/compiler"
	"io/fs"
	"os"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6stModos devolve os modos de compartilhamento (empresa, unidade, filial)
// do alias no SX2 (X2_MODOEMP, X2_MODOUN, X2_MODO). achou=false quando o
// dicionário não existe; existe=false quando o alias não está nele. A chave
// compara exata (medido: xFilial("a11") e xFilial(" A11 ") não acham A11).
func (v *VM) l6stModos(alias string) (modos [3]string, achou, existe bool, err error) {
	c := v.l6Cache()
	if e, ok := c.modos[alias]; ok {
		return e.modos, e.achou, e.existe, nil
	}
	modos, achou, existe, err = v.l6stModosLe(alias)
	if err == nil {
		c.modos[alias] = l6ModoEnt{modos, achou, existe}
	}
	return modos, achou, existe, err
}

func (v *VM) l6stModosLe(alias string) (modos [3]string, achou, existe bool, err error) {
	have := v.l4Cols("SX2")
	if !have["X2_CHAVE"] || !have["X2_MODO"] {
		return modos, false, false, nil
	}
	if alias == "" || strings.TrimSpace(alias) != alias {
		return modos, true, false, nil
	}
	cols := "X2_CHAVE, X2_MODO"
	for _, c := range []string{"X2_MODOUN", "X2_MODOEMP"} {
		if have[c] {
			cols += ", " + c
		}
	}
	rows, err := v.l4Rows("SELECT "+cols+" FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
	if err != nil {
		return modos, true, false, catchable(err)
	}
	for _, r := range rows {
		if strings.TrimSpace(rowGet(r, "X2_CHAVE")) != alias {
			continue // banco com collation sem caixa (MSSQL/MySQL)
		}
		m := func(c string) string {
			return strings.ToUpper(strings.TrimSpace(rowGet(r, c)))
		}
		modos = [3]string{m("X2_MODOEMP"), m("X2_MODOUN"), m("X2_MODO")}
		// Sem as colunas de empresa/unidade (dicionário antigo) valem o X2_MODO.
		for i := 0; i < 2; i++ {
			if modos[i] == "" {
				modos[i] = modos[2]
			}
		}
		return modos, true, true, nil
	}
	return modos, true, false, nil
}

// l6stFilial monta a filial da tabela: o código (cFil ou cFilAnt) no
// tamanho da filial, com a parte de cada nível (empresa, unidade, filial do
// leiaute do SM0) mantida se o modo do nível é "E" e em branco se "C".
func (v *VM) l6stFilial(fil string, modos [3]string) (string, error) {
	tam := l6uSizeFil(v)
	if tam <= 0 {
		tam = len(fil)
	}
	fil = padR(fil, tam)
	if modos[0] == "E" && modos[1] == "E" && modos[2] == "E" {
		return fil, nil
	}
	if modos[0] != "E" && modos[1] != "E" && modos[2] != "E" {
		return strings.Repeat(" ", tam), nil
	}
	_, n, err := v.l6uLayout(v.dynStr("CEMPANT"))
	if err != nil {
		return "", err
	}
	if n[0]+n[1]+n[2] == 0 {
		n = [3]int{0, 0, tam} // sem leiaute: o código todo é a filial
	}
	b := []byte(fil)
	ini := 0
	for p := 0; p < 3; p++ {
		for i := ini; i < ini+n[p] && i < len(b); i++ {
			if modos[p] != "E" {
				b[i] = ' '
			}
		}
		ini += n[p]
	}
	for i := ini; i < len(b); i++ { // além do leiaute segue o modo da filial
		if modos[2] != "E" {
			b[i] = ' '
		}
	}
	return string(b), nil
}

// l6stAliasArg: o alias do argumento i; ausente, Nil ou vazio vale o alias
// corrente (medido: xFilial() com A11 selecionada = "01").
func (v *VM) l6stAliasArg(args []advplrt.Value, i int) string {
	if s, ok := getArg(args, i).(*advplrt.StringValue); ok && s.Val != "" {
		return s.Val
	}
	return v.currentAlias
}

// l6stFilArg: o código de filial do argumento i; vazio ou não caractere
// vale cFilAnt (medido: xFilial("A11", "") = cFilAnt).
func (v *VM) l6stFilArg(args []advplrt.Value, i int) string {
	if s, ok := getArg(args, i).(*advplrt.StringValue); ok && s.Val != "" {
		return s.Val
	}
	if f := v.dynStr("CFILANT"); f != "" {
		return f
	}
	return strings.TrimSpace(v.filialAtiva)
}

// l6stXFilial: xFilial(cAlias, cFil) e FWxFilial(cAlias, cFil, cModoEmp,
// cModoUn, cModoFil). Com SX2 segue o Protheus (medido); sem dicionário,
// a filial da sessão do X-Polio (RpcSetEnv de 6 posições/X2_FILIAL_COMPART)
// quando houver, senão compartilhada (brancos no tamanho da filial), como
// o Protheus faz para tabela fora do SX2.
func (v *VM) l6stXFilial(args []advplrt.Value, fw bool) (advplrt.Value, error) {
	alias := v.l6stAliasArg(args, 0)
	fil := v.l6stFilArg(args, 1)
	modos, dic, existe, err := v.l6stModos(alias)
	if err != nil {
		return advplrt.Nil, err
	}
	if fw {
		for i := 0; i < 3; i++ {
			if s, ok := getArg(args, 2+i).(*advplrt.StringValue); ok && strings.TrimSpace(s.Val) != "" {
				modos[i] = strings.ToUpper(strings.TrimSpace(s.Val))
				existe = true
			}
		}
		if alias == "" && !existe && dic {
			// medido: FWxFilial("") e FWxFilial() sem área = cFilAnt
			modos, existe = [3]string{"C", "C", "E"}, true
		}
	}
	if !existe {
		// Sem SX2, FWxFilial segue a regra do X-Polio (X2_FILIAL_COMPART, 6
		// posições, 6 brancos sem filial ativa), como até a 6.2.0: aplicação
		// nativa (GEBAN) grava e consulta assim. xFilial só com filial ativa.
		if !dic && (fw || v.filialAtiva != "") {
			sqlEng, _ := v.dbEngine.(SQLEngine)
			return advplrt.NewString(v.resolveFilial(sqlEng, alias)), nil
		}
		return advplrt.NewString(strings.Repeat(" ", l6uSizeFil(v))), nil
	}
	s, err := v.l6stFilial(fil, modos)
	if err != nil {
		return advplrt.Nil, err
	}
	return advplrt.NewString(s), nil
}

// l6stModeAccess: FWModeAccess(cAlias, nNivel) — o modo ("C"/"E") do nível
// 1 empresa, 2 unidade, 3 filial (padrão). Medido: alias fora do SX2 "C";
// alias "" C/C/E; sem alias nem área "E"; nível fora de 1..3 "".
func (v *VM) l6stModeAccess(args []advplrt.Value) (advplrt.Value, error) {
	nivel := 3
	if x := getArg(args, 1); !advplrt.IsNil(x) {
		nivel = int(advplrt.ToFloat(x))
	}
	if nivel < 1 || nivel > 3 {
		return advplrt.NewString(""), nil
	}
	alias := ""
	switch a := getArg(args, 0).(type) {
	case *advplrt.StringValue:
		alias = a.Val
	default:
		if alias = v.currentAlias; alias == "" {
			return advplrt.NewString("E"), nil
		}
	}
	if alias == "" {
		return advplrt.NewString([3]string{"C", "C", "E"}[nivel-1]), nil
	}
	modos, _, existe, err := v.l6stModos(alias)
	if err != nil {
		return advplrt.Nil, err
	}
	if !existe || modos[nivel-1] == "" {
		return advplrt.NewString("C"), nil
	}
	return advplrt.NewString(modos[nivel-1]), nil
}

// l6stAbre dá número à área do alias (o menor livre, a partir de 1) e o devolve.
func (v *VM) l6stAbre(alias string) int {
	alias = strings.ToUpper(alias)
	if alias == "" {
		return 0
	}
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	if n, ok := s.areaNums[alias]; ok {
		return n
	}
	if s.areaNums == nil {
		s.areaNums = map[string]int{}
	}
	usados := map[int]bool{}
	for _, n := range s.areaNums {
		usados[n] = true
	}
	n := 1
	for usados[n] {
		n++
	}
	s.areaNums[alias] = n
	return n
}

// l6stFecha tira o número da área do alias.
func (v *VM) l6stFecha(alias string) {
	s := v.dbGenStateFor()
	s.mu.Lock()
	delete(s.areaNums, strings.ToUpper(alias))
	s.mu.Unlock()
}

// l6stNumero: número da área do alias (0 se não aberta). A área corrente
// conta como aberta mesmo se foi selecionada sem DbSelectArea (ALIAS->).
func (v *VM) l6stNumero(alias string) int {
	if alias == "" {
		return 0
	}
	if strings.EqualFold(alias, v.currentAlias) {
		return v.l6stAbre(alias)
	}
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.areaNums[strings.ToUpper(alias)]
}

// l6stAliasDe: o alias da área de número n ("" se nenhuma).
func (v *VM) l6stAliasDe(n int) string {
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	for a, x := range s.areaNums {
		if x == n {
			return a
		}
	}
	return ""
}

// registerLeva6Stubs liga as áreas de trabalho ao número de área (Select,
// Alias(n), DbSelectArea(n)): abrir dá número, fechar tira.
func (v *VM) registerLeva6Stubs(n map[string]nativeFn) {
	// Select([cAlias]): medido no Protheus — sem argumento ou "" a área
	// corrente; Nil 0; alias sem caixa, sem aparar espaços.
	n["SELECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.NewNumber(float64(v.l6stNumero(v.currentAlias))), nil
		}
		switch a := args[0].(type) {
		case *advplrt.StringValue:
			if a.Val == "" {
				return advplrt.NewNumber(float64(v.l6stNumero(v.currentAlias))), nil
			}
			return advplrt.NewNumber(float64(v.l6stNumero(a.Val))), nil
		case nil:
			return advplrt.NewNumber(0), nil
		default:
			if advplrt.IsNil(a) {
				return advplrt.NewNumber(0), nil
			}
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected C->U, function Select")
		}
	}

	// Alias([nArea]): sem argumento o alias corrente; com número, o da área.
	alias := n["ALIAS"]
	n["ALIAS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x, ok := getArg(args, 0).(*advplrt.NumberValue); ok {
			if int(x.Val) == 0 {
				return advplrt.NewString(v.currentAlias), nil
			}
			return advplrt.NewString(v.l6stAliasDe(int(x.Val))), nil
		}
		return alias(args)
	}

	sel := n["DBSELECTAREA"]
	n["DBSELECTAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x, ok := getArg(args, 0).(*advplrt.NumberValue); ok {
			a := v.l6stAliasDe(int(x.Val))
			if a == "" {
				return advplrt.Nil, nil
			}
			args = []advplrt.Value{advplrt.NewString(a)}
		}
		r, err := sel(args)
		if err == nil {
			v.l6stAbre(v.currentAlias)
		}
		return r, err
	}

	use := n["DBUSEAREA"]
	n["DBUSEAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := use(args)
		if err == nil {
			v.l6stAbre(v.currentAlias)
		}
		return r, err
	}

	// DbCloseArea fecha a área corrente: Select dela dá 0 e Alias() fica
	// vazio (medido).
	closeArea := n["DBCLOSEAREA"]
	n["DBCLOSEAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := v.currentAlias
		r, err := closeArea(args)
		if err == nil && a != "" {
			v.l6stFecha(a)
			if v.currentAlias == a {
				v.currentAlias = ""
			}
		}
		return r, err
	}
}

// l6stFrame devolve o frame n níveis acima do corrente (0 = corrente),
// sem o frame sintético de entrada; nil acima do topo.
func (v *VM) l6stFrame(args []advplrt.Value) (*CallFrame, error) {
	x := getArg(args, 0)
	n := 0
	if !advplrt.IsNil(x) {
		num, ok := x.(*advplrt.NumberValue)
		if !ok {
			return nil, advplrt.NewError("argument #0 error, expected N->" + x.Type())
		}
		if n = int(num.Val); n < 0 {
			n = 0 // medido: ProcName(-1) = ProcName(0)
		}
	}
	// A macro (&) roda numa pilha de frames própria e não conta nível
	// (medido: &("ProcName()") dá a função que avaliou a macro): depois dos
	// frames dela seguem os do chamador, guardados em v.macroFora.
	pilhas := [][]*CallFrame{v.frames}
	for i := len(v.macroFora) - 1; i >= 0; i-- {
		pilhas = append(pilhas, v.macroFora[i])
	}
	for _, frames := range pilhas {
		for i := len(frames) - 1; i >= 0; i-- {
			f := frames[i]
			if _, ok := v.bc.Functions[f.FuncName]; !ok || strings.HasPrefix(f.FuncName, "__ADVPPMACROEVAL_") {
				continue
			}
			if n == 0 {
				return f, nil
			}
			n--
		}
	}
	return nil, nil
}

// l6stProcName: ProcName([nNivel]) — User Function com "U_", demais em
// maiúsculas. Bloco de código dá o texto do bloco (medido; o compilador o
// guarda em FunctionInfo.Source).
func (v *VM) l6stProcName(args []advplrt.Value) (advplrt.Value, error) {
	f, err := v.l6stFrame(args)
	if err != nil || f == nil {
		return advplrt.NewString(""), err
	}
	nome := strings.ToUpper(f.FuncName)
	info := v.bc.Functions[f.FuncName]
	if info == nil {
		info = &compiler.FunctionInfo{}
	}
	if info.Source != "" {
		return advplrt.NewString(info.Source), nil
	}
	if strings.HasPrefix(nome, "STATIC:") { // chave interna STATIC:<arq>:<nome>
		nome = nome[strings.LastIndex(nome, ":")+1:]
	}
	if info.IsUser && !strings.HasPrefix(nome, "U_") {
		nome = "U_" + nome
	}
	return advplrt.NewString(nome), nil
}

// l6stProcLine: ProcLine([nNivel]) — a linha em execução no nível.
func (v *VM) l6stProcLine(args []advplrt.Value) (advplrt.Value, error) {
	f, err := v.l6stFrame(args)
	if err != nil || f == nil || f.IP <= 0 || f.IP-1 >= len(f.Code) {
		return advplrt.NewNumber(0), err
	}
	return advplrt.NewNumber(float64(f.Code[f.IP-1].Line)), nil
}

// l6stLibera: FreeObj/FWFreeObj/FWFreeArray/FWFreeVar. No Protheus a
// variável vira Nil (medido com e sem @). Com @ a VM grava Nil nela; sem @
// só dá para esvaziar o array (o objeto fica como está: objetos internos do
// X-Polio podem ainda ser usados pelo motor). Devolve Nil.
func (v *VM) l6stLibera(args []advplrt.Value) advplrt.Value {
	if a, ok := getArg(args, 0).(*advplrt.ArrayValue); ok {
		a.Elements = nil
	}
	if len(args) > 0 {
		v.gravaRefArg(0, advplrt.Nil)
	}
	return advplrt.Nil
}

// l6stSetPadrao: valores do Set() (números do set.ch do Clipper/Protheus)
// medidos no Protheus após RpcSetEnv; o formato de data é o do DToC do
// X-Polio.
var l6stSetPadrao = map[int]advplrt.Value{
	1:  advplrt.False,                   // _SET_EXACT
	2:  advplrt.False,                   // _SET_FIXED
	3:  advplrt.NewNumber(2),            // _SET_DECIMALS
	4:  advplrt.NewString("dd/mm/yyyy"), // _SET_DATEFORMAT
	5:  advplrt.NewNumber(1950),         // _SET_EPOCH
	9:  advplrt.False,                   // _SET_SOFTSEEK
	11: advplrt.True,                    // _SET_DELETED
}

// l6stSet: Set(nSet[, xNovo]) devolve o valor corrente e, com xNovo,
// grava-o. Opção lógica aceita "ON"/"OFF". Número desconhecido dá Nil.
func (v *VM) l6stSet(args []advplrt.Value) (advplrt.Value, error) {
	if len(args) == 0 {
		return advplrt.Nil, advplrt.NewError("argument #0 error, expected N->U, function Set")
	}
	n := int(advplrt.ToFloat(getArg(args, 0)))
	if n == 4 || n == 5 {
		return v.l6acSetData(n, args), nil // estado de datas da VM (protheus_leva6_acab.go)
	}
	padrao, ok := l6stSetPadrao[n]
	if !ok {
		return advplrt.Nil, nil
	}
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	atual := padrao
	if x, ok := s.sets[n]; ok {
		atual = x
	}
	if len(args) > 1 && !advplrt.IsNil(args[1]) {
		novo := args[1]
		if _, logico := padrao.(*advplrt.BoolValue); logico {
			if c, ok := novo.(*advplrt.StringValue); ok {
				novo = advplrt.NewBool(strings.EqualFold(strings.TrimSpace(c.Val), "ON"))
			}
		}
		if novo.Type() == padrao.Type() {
			if s.sets == nil {
				s.sets = map[int]advplrt.Value{}
			}
			s.sets[n] = novo
		}
	}
	return atual, nil
}

// l6stMakeDir: MakeDir(cDir) cria só o último nível. Medido: 0 criou (FError
// 0); 5 já existe (FError 159); 3 caminho pai inexistente ou nome vazio
// (FError 161). Outra falha do SO (permissão) dá 5.
func (v *VM) l6stMakeDir(args []advplrt.Value) advplrt.Value {
	p := normPath(getArgString(args, 0, ""))
	err := errors.New("vazio")
	if strings.TrimSpace(p) != "" {
		err = os.Mkdir(p, 0o755)
	}
	switch {
	case err == nil:
		v.lastFError = 0
		return advplrt.NewNumber(0)
	case errors.Is(err, fs.ErrExist):
		v.lastFError = 159
		return advplrt.NewNumber(5)
	case p == "" || errors.Is(err, fs.ErrNotExist):
		v.lastFError = 161
		return advplrt.NewNumber(3)
	}
	v.lastFError = 159
	return advplrt.NewNumber(5)
}

// l6stWSAdvValue: WSAdvValue(oXml, cNo, ...) devolve o nó filho do XML
// (medido no Protheus nos modos "S" e "O"); nó ausente ou sem objeto, Nil.
// ponytail: a conversão dos tipos numérico/lógico/data não foi medida (o
// Protheus fora de um WSCLIENT aborta a thread), então não é feita.
func (v *VM) l6stWSAdvValue(args []advplrt.Value) (advplrt.Value, error) {
	if _, ok := getArg(args, 0).(*advplrt.ObjectValue); !ok {
		return advplrt.Nil, nil
	}
	no := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
	return v.callNat("XMLCHILDEX", getArg(args, 0), advplrt.NewString(no))
}

// l6stFWGetSX5: FWGetSX5(cTabela[, cChave]) -> {{X5_FILIAL, X5_TABELA,
// X5_CHAVE, X5_DESCRI}, ...} da filial do SX5, por chave (medido: chave em 6
// posições, descrição sem brancos à direita).
func (v *VM) l6stFWGetSX5(args []advplrt.Value) (advplrt.Value, error) {
	have := v.l4Cols("SX5")
	if !have["X5_TABELA"] || !have["X5_CHAVE"] || !have["X5_DESCRI"] {
		return advplrt.NewArray([]advplrt.Value{}), nil
	}
	fil, err := v.callNat("XFILIAL", advplrt.NewString("SX5"))
	if err != nil {
		return advplrt.Nil, err
	}
	q := "SELECT X5_TABELA, X5_CHAVE, X5_DESCRI FROM SX5 WHERE RTRIM(X5_TABELA) = ?" + notDel(have)
	qa := []any{strings.TrimSpace(getArgString(args, 0, ""))}
	if c := strings.TrimSpace(getArgString(args, 1, "")); c != "" {
		q += " AND RTRIM(X5_CHAVE) = ?"
		qa = append(qa, c)
	}
	if have["X5_FILIAL"] {
		c, a := sqlEqTrim("X5_FILIAL", advplrt.ToString(fil))
		q += " AND " + c
		qa = append(qa, a...)
	}
	rows, err := v.l4Rows(q+" ORDER BY X5_CHAVE", qa...)
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	out := make([]advplrt.Value, 0, len(rows))
	for _, r := range rows {
		out = append(out, advplrt.NewArray([]advplrt.Value{
			fil,
			advplrt.NewString(padR(rowGet(r, "X5_TABELA"), 2)),
			advplrt.NewString(padR(rowGet(r, "X5_CHAVE"), 6)),
			advplrt.NewString(strings.TrimRight(rowGet(r, "X5_DESCRI"), " ")),
		}))
	}
	return advplrt.NewArray(out), nil
}

// l6stFWX3Titulo: FWX3Titulo(cCampo) — X3_TITULO em 12 posições; o campo
// compara exato (medido: "a1_nome" e campo inexistente dão "").
// ponytail: sem argumento o Protheus dá o título do registro corrente do SX3; aqui "".
func (v *VM) l6stFWX3Titulo(args []advplrt.Value) (advplrt.Value, error) {
	campo := getArgString(args, 0, "")
	have := v.l4Cols("SX3")
	if campo == "" || !have["X3_CAMPO"] || !have["X3_TITULO"] {
		return advplrt.NewString(""), nil
	}
	rows, err := v.l4Rows("SELECT X3_CAMPO, X3_TITULO FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have), strings.TrimSpace(campo))
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	for _, r := range rows {
		if strings.TrimSpace(rowGet(r, "X3_CAMPO")) == campo {
			return advplrt.NewString(padR(rowGet(r, "X3_TITULO"), 12)), nil
		}
	}
	return advplrt.NewString(""), nil
}

// l6stFieldBlock monta o bloco {|x| ...} que lê (x Nil) ou grava o campo,
// na área do alias dado ("" = área corrente na hora do Eval).
func (v *VM) l6stFieldBlock(campo, alias string) (advplrt.Value, error) {
	campo = strings.TrimSpace(campo)
	if campo == "" || strings.ContainsAny(campo, "'\"()|{}") {
		return advplrt.Nil, nil
	}
	corpo := "If(x == NIL, FieldGet(FieldPos('" + campo + "')), FieldPut(FieldPos('" + campo + "'), x))"
	if alias != "" {
		corpo = alias + "->(" + corpo + ")"
	}
	return v.evalMacroString("{|x| " + corpo + "}")
}

// l6stFWX2Unico: FWX2Unico(cAlias) — a chave única (X2_UNICO) sem brancos;
// alias fora do SX2 "" (medido).
func (v *VM) l6stFWX2Unico(args []advplrt.Value) (advplrt.Value, error) {
	alias := strings.TrimSpace(getArgString(args, 0, ""))
	have := v.l4Cols("SX2")
	if alias == "" || !have["X2_CHAVE"] || !have["X2_UNICO"] {
		return advplrt.NewString(""), nil
	}
	rows, err := v.l4Rows("SELECT X2_UNICO FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	if len(rows) == 0 {
		return advplrt.NewString(""), nil
	}
	return advplrt.NewString(strings.TrimSpace(rowGet(rows[0], "X2_UNICO"))), nil
}
