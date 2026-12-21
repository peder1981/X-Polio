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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Telas de pergunta (ParamBox, Pergunte, Aviso) sobre o diálogo genérico
// (DialogUI: web e Fyne). Sem interface, perguntar é erro explícito —
// nunca uma resposta inventada.

// formItem é uma pergunta: o controle na tela e como o texto volta a valor.
type formItem struct {
	name, desc, kind string // kind: get | combo | radio | check | memo | say
	typ              string // C N D L (get/memo)
	init             advplrt.Value
	opts             []string
	pict             string
	width            float64
	size             int    // C: completa com espaços até o tamanho
	valid            string // expressão (macro) avaliada com o MV_PAR já gravado
	obrig            bool
	comboNum         bool // Pergunte: combo devolve sempre o índice
}

func typeOf(x advplrt.Value) string {
	switch x.(type) {
	case *advplrt.NumberValue:
		return "N"
	case *advplrt.DateValue:
		return "D"
	case *advplrt.BoolValue:
		return "L"
	}
	return "C"
}

// valueText é o texto do valor no campo da tela.
func valueText(x advplrt.Value) string {
	switch t := x.(type) {
	case *advplrt.NumberValue:
		return strconv.FormatFloat(advplrt.ToFloat(t), 'f', -1, 64)
	case *advplrt.DateValue:
		if t.Val.IsZero() {
			return ""
		}
		return t.Val.Format("02/01/2006")
	case *advplrt.BoolValue:
		if advplrt.ToBool(t) {
			return "T"
		}
		return "F"
	}
	if advplrt.IsNil(x) {
		return ""
	}
	return strings.TrimRight(advplrt.ToString(x), " ")
}

// parseNum aceita "1234.5", "1.234,5" e "1,234.5": o último separador é o
// decimal.
func parseNum(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if c, p := strings.LastIndex(s, ","), strings.LastIndex(s, "."); c > p {
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	} else {
		s = strings.ReplaceAll(s, ",", "")
	}
	return strconv.ParseFloat(s, 64)
}

func parseDate(s string) (advplrt.Value, error) {
	s = strings.TrimSpace(s)
	if strings.Trim(s, " /-") == "" {
		return advplrt.NewDate(time.Time{}), nil
	}
	for _, l := range []string{"02/01/2006", "02/01/06", "2/1/2006", "2/1/06", "2006-01-02"} {
		if t, err := time.Parse(l, s); err == nil {
			return advplrt.NewDate(t), nil
		}
	}
	return nil, fmt.Errorf("data inválida")
}

// value converte o texto devolvido pela tela no valor da pergunta.
func (it *formItem) value(raw string) (advplrt.Value, error) {
	switch it.kind {
	case "check":
		return advplrt.NewBool(raw == "T" || raw == "true" || strings.EqualFold(raw, ".T.")), nil
	case "combo", "radio":
		i, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || i < 1 || i > len(it.opts) {
			return nil, fmt.Errorf("opção inválida")
		}
		if it.kind == "radio" || it.comboNum {
			return advplrt.NewNumber(float64(i)), nil
		}
		// ParamBox: com valor inicial numérico e sem alteração, volta o
		// número; escolhida outra opção, volta o texto dela.
		if n, ok := it.init.(*advplrt.NumberValue); ok && int(advplrt.ToFloat(n)) == i {
			return it.init, nil
		}
		return advplrt.NewString(it.opts[i-1]), nil
	case "say":
		return it.init, nil
	}
	switch it.typ {
	case "N":
		n, err := parseNum(raw)
		if err != nil {
			return nil, fmt.Errorf("número inválido")
		}
		return advplrt.NewNumber(n), nil
	case "D":
		return parseDate(raw)
	case "L":
		return advplrt.NewBool(raw == "T" || strings.EqualFold(raw, ".T.")), nil
	}
	if r := []rune(raw); len(r) < it.size {
		raw += strings.Repeat(" ", it.size-len(r))
	}
	return advplrt.NewString(raw), nil
}

// setCallerPrivate grava name no escopo de quem chamou a função nativa:
// atribui se a variável já é visível, senão cria como Private do chamador
// (some quando ele retorna) — o efeito do SetPrvt e dos MV_PAR do Pergunte.
func (v *VM) setCallerPrivate(name string, x advplrt.Value) {
	name = strings.ToUpper(name)
	if _, ok := v.dynEnv[name]; ok {
		v.dynEnv[name] = x
		return
	}
	if v.current != nil {
		v.current.dynRestore = append(v.current.dynRestore, dynBinding{name: name})
	}
	v.dynEnv[name] = x
}

func (v *VM) dialogUI(fn string) (DialogUI, error) {
	if ui, ok := v.uiProvider.(DialogUI); ok {
		return ui, nil
	}
	return nil, advplrt.NewError(fn + ": requer interface com o usuário (sem interface, verifique IsBlind())")
}

// askForm mostra as perguntas até o usuário confirmar com valores válidos
// (devolve os valores) ou cancelar (nil). Cada MV_PAR é gravado antes das
// validações, que costumam compará-los entre si; cancelado, volta o anterior.
func (v *VM) askForm(fn, title string, items []*formItem, okBlock advplrt.Value) ([]advplrt.Value, error) {
	ui, err := v.dialogUI(fn)
	if err != nil {
		return nil, err
	}
	antes := map[string]advplrt.Value{}
	for _, it := range items {
		if x, ok := v.dynEnv[strings.ToUpper(it.name)]; ok {
			antes[it.name] = x
		}
	}
	cur := make([]string, len(items))
	for i, it := range items {
		cur[i] = valueText(it.init)
		if it.kind == "combo" || it.kind == "radio" {
			cur[i] = comboIndex(it)
		}
	}
	msg := ""
	for {
		spec := dialogSpec{Title: title, Buttons: []*dlgControl{
			{Kind: "button", Text: "Confirmar", Index: 0}, {Kind: "button", Text: "Cancelar", Index: 1}}}
		if msg != "" {
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: "Erro: " + msg}})
		}
		for i, it := range items {
			if it.kind == "say" {
				spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: it.desc}})
				continue
			}
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: it.desc},
				{Kind: it.kind, Name: it.name, Text: it.desc, Value: cur[i], Picture: it.pict, Width: it.width, Options: it.opts}})
		}
		data, _ := json.Marshal(spec)
		var act dialogAction
		if err := json.Unmarshal(ui.Dialog(data), &act); err != nil || act.Action != "button" || act.Index != 0 {
			for _, it := range items { // cancelado: MV_PAR de antes da tela
				if x, ok := antes[it.name]; ok {
					v.dynEnv[strings.ToUpper(it.name)] = x
				}
			}
			return nil, nil
		}
		vals := make([]advplrt.Value, len(items))
		msg = ""
		for i, it := range items {
			if raw, ok := act.Data[it.name]; ok {
				cur[i] = raw
			}
			x, err := it.value(cur[i])
			if err != nil {
				msg = it.desc + ": " + err.Error()
				break
			}
			vals[i] = x
			v.setCallerPrivate(it.name, x)
		}
		for i, it := range items {
			if msg != "" {
				break
			}
			if it.obrig && it.kind != "say" && it.kind != "check" && isEmptyValue(vals[i]) {
				msg = it.desc + ": preenchimento obrigatório"
				break
			}
			if strings.TrimSpace(it.valid) != "" {
				ok, err := v.evalCond(it.valid)
				if err != nil {
					return nil, err
				}
				if !ok {
					msg = it.desc + ": valor inválido"
				}
			}
		}
		if msg == "" && isBlock(okBlock) {
			r, err := v.callBlockSync(okBlock)
			if err != nil {
				return nil, err
			}
			if !advplrt.ToBool(r) {
				msg = "confirmação recusada"
			}
		}
		if msg == "" {
			return vals, nil
		}
	}
}

func comboIndex(it *formItem) string {
	if n, ok := it.init.(*advplrt.NumberValue); ok {
		return strconv.Itoa(int(advplrt.ToFloat(n)))
	}
	s := strings.TrimSpace(advplrt.ToString(it.init))
	for i, o := range it.opts {
		if strings.TrimSpace(o) == s {
			return strconv.Itoa(i + 1)
		}
	}
	return "1"
}

// evalCond avalia uma expressão de validação (texto) como lógico.
func (v *VM) evalCond(expr string) (bool, error) {
	b, err := v.evalMacroString("{|| " + expr + " }")
	if err != nil {
		return false, fmt.Errorf("validação inválida %q: %w", expr, err)
	}
	r, err := v.callBlockSync(b)
	if err != nil {
		return false, err
	}
	return advplrt.ToBool(r), nil
}

// --- perfil do usuário (últimas respostas do Pergunte/ParamBox) ---

var profKeyRe = regexp.MustCompile(`[^A-Za-z0-9_.-]`)

func (v *VM) profilePath(key string) string {
	dir := os.Getenv("ADVPP_PROFILE_DIR")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(base, "x-polio", "profile")
	}
	user := "000000"
	if r, err := v.natives["RETCODUSR"].Fn(nil); err == nil {
		user = advplrt.ToString(r)
	}
	return filepath.Join(dir, profKeyRe.ReplaceAllString(user, "_"), profKeyRe.ReplaceAllString(key, "_")+".json")
}

type profVal struct{ T, V string }

func (v *VM) profileLoad(key string) map[string]profVal {
	p := v.profilePath(key)
	if p == "" {
		return nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var m map[string]profVal
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

func (v *VM) profileSave(key string, items []*formItem, vals []advplrt.Value) error {
	p := v.profilePath(key)
	if p == "" {
		return nil
	}
	m := map[string]profVal{}
	for i, it := range items {
		if it.kind != "say" {
			m[it.name] = profVal{typeOf(vals[i]), valueText(vals[i])}
		}
	}
	b, _ := json.Marshal(m)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// fromProfile aplica a resposta salva ao valor inicial (mesmo tipo).
func (it *formItem) fromProfile(pv profVal) {
	if pv.T == "C" && (it.kind == "combo") && !it.comboNum {
		it.init = advplrt.NewString(pv.V)
		return
	}
	tmp := *it
	tmp.kind, tmp.typ = "get", pv.T
	if x, err := tmp.value(pv.V); err == nil && typeOf(x) == typeOf(it.init) {
		it.init = x
	}
}

func arr(x advplrt.Value) []advplrt.Value {
	if a, ok := x.(*advplrt.ArrayValue); ok {
		return a.Elements
	}
	return nil
}

func strs(x advplrt.Value) []string {
	var out []string
	for _, e := range arr(x) {
		out = append(out, advplrt.ToString(e))
	}
	return out
}

func at(a []advplrt.Value, i int) advplrt.Value {
	if i < len(a) && a[i] != nil {
		return a[i]
	}
	return advplrt.Nil
}

// paramItems lê o aParametros do ParamBox: {tipo, ...} por linha.
func paramItems(params []advplrt.Value) ([]*formItem, error) {
	var items []*formItem
	for n, p := range params {
		a := arr(p)
		it := &formItem{name: fmt.Sprintf("MV_PAR%02d", n+1)}
		s := func(i int) string { return advplrt.ToString(at(a, i)) }
		switch t := int(advplrt.ToFloat(at(a, 0))); t {
		case 1: // {1, desc, init, picture, valid, F3, when, tamanho, obrig}
			it.kind, it.desc, it.init, it.pict, it.valid = "get", s(1), at(a, 2), s(3), s(4)
			it.width, it.obrig = advplrt.ToFloat(at(a, 7)), advplrt.ToBool(at(a, 8))
		case 2, 3: // {2|3, desc, init, aOpcoes, tamanho, valid, obrig}
			it.kind, it.desc, it.init, it.opts = "combo", s(1), at(a, 2), strs(at(a, 3))
			if t == 3 {
				it.kind = "radio"
			}
			it.width, it.valid, it.obrig = advplrt.ToFloat(at(a, 4)), s(5), advplrt.ToBool(at(a, 6))
		case 4: // {4, desc, init, texto, tamanho, valid, obrig}
			it.kind, it.desc, it.init, it.valid = "check", strings.TrimSpace(s(1)+" "+s(3)), at(a, 2), s(5)
		case 5: // {5, texto, init, tamanho, valid, obrig}
			it.kind, it.desc, it.init, it.valid = "check", s(1), at(a, 2), s(4)
		case 6: // {6, desc, init, picture, valid, when, tamanho, obrig, mascara, ...}
			it.kind, it.desc, it.init, it.pict, it.valid = "get", s(1), at(a, 2), s(3), s(4)
			it.width, it.obrig = advplrt.ToFloat(at(a, 6)), advplrt.ToBool(at(a, 7))
		case 9: // {9, texto, largura, altura, negrito}
			it.kind, it.desc = "say", s(1)
		case 11: // {11, desc, init, valid, when, obrig}
			it.kind, it.desc, it.init, it.valid, it.obrig = "memo", s(1), at(a, 2), s(3), advplrt.ToBool(at(a, 5))
		default:
			return nil, fmt.Errorf("ParamBox: tipo de parâmetro %d (linha %d) não suportado", t, n+1)
		}
		if b, ok := it.init.(*advplrt.BoolValue); ok && it.kind == "check" {
			it.init = b
		} else if it.kind == "check" {
			// ponytail: inicial numérico ({5, ..., 2, ...} nos fontes): 1 = marcado,
			// leitura não confirmada em documentação.
			it.init = advplrt.NewBool(advplrt.ToFloat(it.init) == 1)
		}
		if advplrt.IsNil(it.init) && it.kind != "say" {
			it.init = advplrt.NewString("")
		}
		it.typ = typeOf(it.init)
		if it.typ == "C" {
			it.size = len([]rune(advplrt.ToString(it.init)))
		}
		items = append(items, it)
	}
	return items, nil
}

func (v *VM) registerLeva3DialogNatives(n map[string]nativeFn) {
	// ParamBox(aParametros, cTitulo, @aRet, bOk, aButtons, lCentered, nPosX,
	// nPosY, oDlgWizard, cLoad, lCanSave, lUserSave) -> .T. confirmado.
	n["PARAMBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		items, err := paramItems(arr(getArg(args, 0)))
		if err != nil {
			return advplrt.Nil, err
		}
		key := strings.TrimSpace(getArgString(args, 9, ""))
		if key != "" {
			prof := v.profileLoad("PB_" + key)
			for _, it := range items {
				if pv, ok := prof[it.name]; ok {
					it.fromProfile(pv)
				}
			}
		}
		refs := v.refArgs
		vals, err := v.askForm("ParamBox", getArgString(args, 1, "Parâmetros"), items, getArg(args, 3))
		if err != nil || vals == nil {
			return advplrt.False, err
		}
		if key != "" && (advplrt.IsNil(getArg(args, 10)) || advplrt.ToBool(getArg(args, 10))) {
			if err := v.profileSave("PB_"+key, items, vals); err != nil {
				return advplrt.False, fmt.Errorf("ParamBox: salvar respostas: %w", err)
			}
		}
		if a, ok := getArg(args, 2).(*advplrt.ArrayValue); ok {
			a.Elements = vals
		} else if len(refs) > 2 && refs[2] != nil {
			refs[2].Set(advplrt.NewArray(vals))
		}
		return advplrt.True, nil
	}

	// Pergunte(cGrupo, [lMostra=.T.], [cTitulo]) -> cria os MV_PAR do SX1
	// (resposta salva do usuário, senão X1_CNT01/X1_PRESEL); lMostra abre
	// a tela. .F.: grupo inexistente ou tela cancelada.
	n["PERGUNTE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		grupo := strings.TrimSpace(getArgString(args, 0, ""))
		items, err := v.sx1Items(grupo)
		if err != nil || len(items) == 0 {
			return advplrt.False, err
		}
		prof := v.profileLoad("SX1_" + grupo)
		for _, it := range items {
			if pv, ok := prof[it.name]; ok {
				it.fromProfile(pv)
			}
			v.setCallerPrivate(it.name, it.init)
		}
		if a := getArg(args, 1); !advplrt.IsNil(a) && !advplrt.ToBool(a) {
			return advplrt.True, nil
		}
		vals, err := v.askForm("Pergunte", getArgString(args, 2, "Parâmetros"), items, advplrt.Nil)
		if err != nil || vals == nil {
			return advplrt.False, err
		}
		if err := v.profileSave("SX1_"+grupo, items, vals); err != nil {
			return advplrt.False, fmt.Errorf("Pergunte: salvar respostas: %w", err)
		}
		return advplrt.True, nil
	}

	// Aviso(cTitulo, cMensagem, aBotoes, ...) -> índice do botão (0: fechou).
	n["AVISO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ui, err := v.dialogUI("Aviso")
		if err != nil {
			return advplrt.Nil, err
		}
		botoes := strs(getArg(args, 2))
		if len(botoes) == 0 {
			botoes = []string{"Ok"}
		}
		spec := dialogSpec{Title: getArgString(args, 0, "")}
		for _, l := range strings.Split(strings.ReplaceAll(getArgString(args, 1, ""), "\r\n", "\n"), "\n") {
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: l}})
		}
		for i, b := range botoes {
			spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: b, Index: i})
		}
		data, _ := json.Marshal(spec)
		var act dialogAction
		if json.Unmarshal(ui.Dialog(data), &act) != nil || act.Action != "button" {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(act.Index + 1)), nil
	}

	// SetPrvt("cA, nB") cria as variáveis como Private de quem chamou.
	n["SETPRVT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for _, nome := range strings.Split(getArgString(args, 0, ""), ",") {
			if nome = strings.TrimSpace(nome); nome != "" {
				if _, ok := v.dynEnv[strings.ToUpper(nome)]; !ok {
					v.setCallerPrivate(nome, advplrt.Nil)
				}
			}
		}
		return advplrt.Nil, nil
	}
}

// sx1Items lê as perguntas do grupo no SX1 (só as colunas que existirem).
func (v *VM) sx1Items(grupo string) ([]*formItem, error) {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil, fmt.Errorf("Pergunte: nenhum banco de dados conectado")
	}
	have := tableCols(eng, "SX1")
	if len(have) == 0 {
		return nil, fmt.Errorf("Pergunte: dicionário SX1 não encontrado")
	}
	var sel []string
	for _, c := range []string{"X1_ORDEM", "X1_PERGUNT", "X1_TIPO", "X1_TAMANHO", "X1_DECIMAL", "X1_GSC", "X1_VAR01",
		"X1_DEF01", "X1_DEF02", "X1_DEF03", "X1_DEF04", "X1_DEF05", "X1_CNT01", "X1_PRESEL", "X1_VALID", "X1_PICTURE"} {
		if have[c] {
			sel = append(sel, c)
		}
	}
	where := "RTRIM(X1_GRUPO) = ?"
	if have["D_E_L_E_T_"] {
		where += " AND D_E_L_E_T_ = ' '"
	}
	rows, err := eng.QueryRows("SELECT "+strings.Join(sel, ", ")+" FROM SX1 WHERE "+where+" ORDER BY X1_ORDEM", grupo)
	if err != nil {
		return nil, fmt.Errorf("Pergunte: SX1 de %s: %w", grupo, err)
	}
	var items []*formItem
	for i, r := range rows {
		g := func(c string) string { return strings.TrimSpace(rowGet(r, c)) }
		tam, _ := strconv.Atoi(g("X1_TAMANHO"))
		it := &formItem{name: g("X1_VAR01"), desc: g("X1_PERGUNT"), typ: g("X1_TIPO"), size: tam,
			pict: g("X1_PICTURE"), valid: g("X1_VALID"), kind: "get"}
		if it.name == "" {
			it.name = fmt.Sprintf("MV_PAR%02d", i+1)
		}
		cnt := rowGet(r, "X1_CNT01")
		if strings.EqualFold(g("X1_GSC"), "C") {
			it.kind, it.comboNum = "combo", true
			for _, d := range []string{"X1_DEF01", "X1_DEF02", "X1_DEF03", "X1_DEF04", "X1_DEF05"} {
				if g(d) != "" {
					it.opts = append(it.opts, g(d))
				}
			}
			sel, _ := strconv.Atoi(g("X1_PRESEL"))
			if sel < 1 {
				sel = 1
			}
			it.init = advplrt.NewNumber(float64(sel))
			items = append(items, it)
			continue
		}
		var err error
		if it.typ == "" {
			it.typ = "C"
		}
		if it.init, err = it.value(cnt); err != nil {
			return nil, fmt.Errorf("Pergunte: %s/%s X1_CNT01 %q: %w", grupo, g("X1_ORDEM"), cnt, err)
		}
		items = append(items, it)
	}
	return items, nil
}
