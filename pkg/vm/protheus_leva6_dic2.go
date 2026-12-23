package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo dic (parte 2): help, perguntas/ParamBox, SetMV e as classes
// FWSX1Util / FWSX2Util / FWSX6Util.

// l6Help guarda os textos do PutHelp quando não há banco conectado.
var (
	l6HelpMu  sync.Mutex
	l6HelpMem = map[string]string{}
)

const l6HelpTab = "XPOLIO_HELP"

func (v *VM) l6HelpPut(chave, texto string, atualiza bool) error {
	chave = strings.TrimRight(chave, " ")
	eng, ok := v.tcSQLEngine()
	if !ok {
		l6HelpMu.Lock()
		defer l6HelpMu.Unlock()
		if _, ex := l6HelpMem[chave]; !ex || atualiza {
			l6HelpMem[chave] = texto
		}
		return nil
	}
	if !tableExists(eng, l6HelpTab) {
		err := eng.Exec("CREATE TABLE " + l6HelpTab + " (CHAVE VARCHAR(80) NOT NULL, TEXTO VARCHAR(4000), PRIMARY KEY (CHAVE))")
		if err != nil && !tableExists(eng, l6HelpTab) {
			return l4Err("PutHelp: %w", err)
		}
	}
	rows, err := l4Query(eng, "SELECT CHAVE FROM "+l6HelpTab+" WHERE CHAVE = ?", chave)
	if err != nil {
		return l4Err("PutHelp: %w", err)
	}
	if len(rows) > 0 {
		if !atualiza {
			return nil
		}
		err = l4Exec(eng, "UPDATE "+l6HelpTab+" SET TEXTO = ? WHERE CHAVE = ?", texto, chave)
	} else {
		err = l4Exec(eng, "INSERT INTO "+l6HelpTab+" (CHAVE, TEXTO) VALUES (?, ?)", chave, texto)
	}
	if err != nil {
		return l4Err("PutHelp: %w", err)
	}
	return nil
}

func (v *VM) l6HelpGet(chave string) string {
	chave = strings.TrimRight(chave, " ")
	if eng, ok := v.tcSQLEngine(); ok && tableExists(eng, l6HelpTab) {
		if rows, err := l4Query(eng, "SELECT TEXTO FROM "+l6HelpTab+" WHERE CHAVE = ?", chave); err == nil && len(rows) > 0 {
			return rowGet(rows[0], "TEXTO")
		}
		return ""
	}
	l6HelpMu.Lock()
	defer l6HelpMu.Unlock()
	return l6HelpMem[chave]
}

// l6Lines junta as linhas de um array de textos (uma por linha, CRLF no fim).
func l6Lines(x advplrt.Value) string {
	var b strings.Builder
	for _, e := range arr(x) {
		b.WriteString(advplrt.ToString(e))
		b.WriteString("\r\n")
	}
	return b.String()
}

// l6ParamKey: o arquivo de respostas do ParamBox (ParamLoad/ParamSave).
func l6ParamKey(f string) string { return "PARAMBOX_" + strings.TrimSpace(f) }

func l6ProfVal(x advplrt.Value) profVal { return profVal{typeOf(x), valueText(x)} }

func l6FromProf(pv profVal) advplrt.Value {
	switch pv.T {
	case "N":
		f, _ := parseNum(pv.V)
		return advplrt.NewNumber(f)
	case "D":
		if strings.TrimSpace(pv.V) == "" {
			return advplrt.NewDate(time.Time{})
		}
		if d, err := parseDate(pv.V); err == nil {
			return d
		}
		return advplrt.NewDate(time.Time{})
	case "L":
		return advplrt.NewBool(pv.V == "T")
	}
	return advplrt.NewString(pv.V)
}

func (v *VM) l6ProfWrite(key string, m map[string]profVal) error {
	p := v.profilePath(key)
	if p == "" {
		return nil
	}
	b, _ := json.Marshal(m)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

func (v *VM) registerLeva6DicB(n map[string]nativeFn) {
	str := advplrt.NewString

	// PutHelp(cChave, aPor, aEng, aSpa, [lAtualiza], [cStatus]): grava o texto
	// de help (em português) na tabela XPOLIO_HELP; sem lAtualiza, mantém o
	// texto que já existe.
	n["PUTHELP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		chave := strings.TrimRight(getArgString(args, 0, ""), " ")
		if chave == "" {
			return advplrt.Nil, l4Err("PutHelp: chave do help em branco")
		}
		return advplrt.Nil, v.l6HelpPut(chave, l6Lines(getArg(args, 1)), advplrt.ToBool(getArg(args, 4)))
	}
	// GetHlpSoluc(cChave) -> {problema, solução}; chave sem help: {"", ""}.
	n["GETHLPSOLUC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		k := strings.TrimRight(getArgString(args, 0, ""), " ")
		if k == "" {
			return advplrt.NewArray([]advplrt.Value{str(""), str("")}), nil
		}
		return advplrt.NewArray([]advplrt.Value{str(v.l6HelpGet("P" + k)), str(v.l6HelpGet("S" + k))}), nil
	}

	mostra := func(titulo, msg string) error {
		_, err := v.callNat("HELP", advplrt.Nil, advplrt.Nil, str(titulo), advplrt.Nil, str(msg), advplrt.NewNumber(1), advplrt.NewNumber(0))
		return err
	}
	// FWAlertHelp(cProblema, cSolução, [cTitulo]): em lote só registra a
	// mensagem (como o Help); com tela, mostra.
	n["FWALERTHELP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, l4Err("FWAlertHelp: informe o problema")
		}
		msg := getArgString(args, 0, "")
		if s := strings.TrimSpace(getArgString(args, 1, "")); s != "" {
			msg += "\n" + s
		}
		return advplrt.Nil, mostra(getArgString(args, 2, "FWAlertHelp"), msg)
	}
	// ShowHelpDlg(cTitulo, aProblema, nLinP, aSolução, nLinS) e
	// ShowHelpCpo(cCampo, aTextos, nLin): mostram o help; em lote só registram.
	n["SHOWHELPDLG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		msg := strings.TrimSpace(strings.Join(strs(getArg(args, 1)), "\n") + "\n" + strings.Join(strs(getArg(args, 3)), "\n"))
		return advplrt.Nil, mostra(getArgString(args, 0, ""), msg)
	}
	n["SHOWHELPCPO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, mostra(getArgString(args, 0, ""), strings.Join(strs(getArg(args, 1)), "\n"))
	}
	n["HELPAUTOMA"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// SetMV: grava o parâmetro como o PutMV.
	n["SETMV"] = n["PUTMV"]

	// SetMVValue(cGrupo, cMV_PARxx, xValor): atribui a resposta da pergunta.
	n["SETMVVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
		if strings.HasPrefix(nome, "MV_PAR") && len(nome) > 6 {
			v.setCallerPrivate(nome, getArg(args, 2))
		}
		return advplrt.True, nil
	}
	// AcessaPerg(cGrupo, [lTela]): o Pergunte do grupo.
	n["ACESSAPERG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("PERGUNTE", getArg(args, 0), getArg(args, 1))
	}

	// ParamSave(cArq, aPerg, [cChave]) / ParamLoad(cArq, aPerg, nPos, xPadrao):
	// guardam o valor de cada item do ParamBox no perfil do usuário.
	n["PARAMSAVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := map[string]profVal{}
		for i, e := range arr(getArg(args, 1)) {
			val := e
			if it, ok := e.(*advplrt.ArrayValue); ok {
				val = advplrt.Nil
				if len(it.Elements) >= 3 {
					val = it.Elements[2]
				} else if len(it.Elements) > 0 {
					val = it.Elements[0]
				}
			}
			m["P"+l6Itoa(i+1)] = l6ProfVal(val)
		}
		return advplrt.Nil, v.l6ProfWrite(l6ParamKey(getArgString(args, 0, "")), m)
	}
	n["PARAMLOAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		pos := int(advplrt.ToFloat(getArg(args, 2)))
		if m := v.profileLoad(l6ParamKey(getArgString(args, 0, ""))); m != nil {
			if pv, ok := m["P"+l6Itoa(pos)]; ok {
				return l6FromProf(pv), nil
			}
		}
		return getArg(args, 3), nil
	}

	// Obrigatorio(aGets, aTela): os campos obrigatórios (X3_RESERV) estão
	// preenchidos nas variáveis de memória M->. ponytail: só o caso vazio foi
	// medido (.T.); o laço sobre os campos segue a regra documentada.
	n["OBRIGATORIO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		gets, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l4Err("Obrigatorio: aGets inválido")
		}
		for _, e := range gets.Elements {
			if a, isArr := e.(*advplrt.ArrayValue); isArr && len(a.Elements) > 0 {
				e = a.Elements[0]
			}
			campo := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(advplrt.ToString(e))), "M->")))
			if campo == "" {
				continue
			}
			if r, ok := v.l6X3Row(campo, "X3_RESERV", "X3_OBRIGAT"); !ok || !l6Obrigat(r) {
				continue
			}
			x, err := v.evalMacroString("M->" + campo)
			if err != nil {
				continue
			}
			if l6Vazio(x) {
				if err := mostra("Obrigatorio", "Campo obrigatório não preenchido: "+campo); err != nil {
					return advplrt.Nil, err
				}
				return advplrt.False, nil
			}
		}
		return advplrt.True, nil
	}

	// GetTabExtra(@aTab, cFil, cTurno, ...): tabela de horas extras (SP4) —
	// sem dados, .F. e aTab intocado.
	n["GETTABEXTRA"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }

	n["FWSX1UTIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWSX1Util", nil)
		o.Native = &l6Sx1Util{}
		return o, nil
	}
	n["FWSX2UTIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWSX2Util", nil)
		o.Native = &l6Sx2Util{}
		return o, nil
	}
	n["FWSX6UTIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWSX6Util", nil)
		o.Native = &l6Sx6Util{}
		return o, nil
	}
}

func l6Itoa(i int) string { return valueText(advplrt.NewNumber(float64(i))) }

// l6Vazio é o Empty() do AdvPL para os tipos comuns.
func l6Vazio(x advplrt.Value) bool {
	switch t := x.(type) {
	case *advplrt.NumberValue:
		return t.Val == 0
	case *advplrt.DateValue:
		return t.Val.IsZero()
	case *advplrt.BoolValue:
		return !t.Val
	case *advplrt.ArrayValue:
		return len(t.Elements) == 0
	}
	return advplrt.IsNil(x) || strings.TrimSpace(advplrt.ToString(x)) == ""
}

// --- FWSX2Util ---

type l6Sx2Util struct{}

func (l6Sx2Util) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	have := v.l4Cols("SX2")
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	linha := func(cols ...string) (map[string]string, error) {
		if !have["X2_CHAVE"] || alias == "" {
			return nil, nil
		}
		rows, err := v.l4Rows("SELECT * FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return rows[0], nil
	}
	switch method {
	case "GETFILE", "GETX2NAME":
		r, err := linha()
		if err != nil {
			return advplrt.Nil, catchable(l4Err("FWSX2Util: %w", err))
		}
		col := "X2_ARQUIVO"
		if method == "GETX2NAME" {
			col = "X2_NOME"
		}
		return advplrt.NewString(strings.TrimSpace(rowGet(r, col))), nil
	case "SEEKX2FILE":
		if !have["X2_ARQUIVO"] {
			return advplrt.False, nil
		}
		f := strings.TrimRight(getArgString(args, 0, ""), " ")
		rows, err := v.l4Rows("SELECT X2_ARQUIVO FROM SX2 WHERE RTRIM(X2_ARQUIVO) LIKE ?"+notDel(have), strings.ReplaceAll(f, "%", "")+"%")
		if err != nil {
			return advplrt.Nil, catchable(l4Err("FWSX2Util: %w", err))
		}
		return advplrt.NewBool(len(rows) > 0), nil
	case "GETSX2DATA":
		r, err := linha()
		if err != nil {
			return advplrt.Nil, catchable(l4Err("FWSX2Util: %w", err))
		}
		if r == nil {
			return advplrt.NewArray(nil), nil
		}
		var campos []string
		for _, e := range arr(getArg(args, 1)) {
			campos = append(campos, advplrt.ToString(e))
		}
		if len(campos) == 0 {
			if eng, ok := v.tcSQLEngine(); ok {
				for _, c := range physColumns(eng, "SX2") {
					if u := strings.ToUpper(c.nome); u != "D_E_L_E_T_" && u != "R_E_C_N_O_" && u != "R_E_C_D_E_L_" {
						campos = append(campos, u)
					}
				}
			}
		}
		var out []advplrt.Value
		for _, c := range campos {
			u := strings.ToUpper(strings.TrimSpace(c))
			if !have[u] {
				return advplrt.Nil, l4Err("FWSX2Util:GetSX2data: campo %s não existe no SX2", u)
			}
			out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(c), advplrt.NewString(rowGet(r, u))}))
		}
		return advplrt.NewArray(out), nil
	}
	return advplrt.Nil, errSemMetodoEm("FWSX2Util", method)
}

// --- FWSX6Util ---

type l6Sx6Util struct{}

func (l6Sx6Util) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if method != "EXISTSPARAM" {
		return advplrt.Nil, errSemMetodoEm("FWSX6Util", method)
	}
	p := l6Arg(args, 0)
	if !l6IsStr(p) {
		return advplrt.Nil, l4Err("FWSX6Util:ExistsParam: nome do parâmetro inválido")
	}
	have := v.l4Cols("SX6")
	nome := strings.ToUpper(strings.TrimRight(advplrt.ToString(p), " "))
	if !have["X6_VAR"] || nome == "" {
		return advplrt.False, nil
	}
	rows, err := v.l4Rows("SELECT X6_VAR FROM SX6 WHERE RTRIM(X6_VAR) = ?"+notDel(have), nome)
	if err != nil {
		return advplrt.Nil, catchable(l4Err("FWSX6Util: %w", err))
	}
	return advplrt.NewBool(len(rows) > 0), nil
}

// --- FWSX1Util ---

type l6Sx1Util struct {
	grupos []string
	dados  map[string][]map[string]string
}

func (u *l6Sx1Util) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "ADDGROUP":
		u.grupos = append(u.grupos, strings.TrimSpace(getArgString(args, 0, "")))
		return advplrt.Nil, nil
	case "SEARCHGROUP":
		u.dados = map[string][]map[string]string{}
		have := v.l4Cols("SX1")
		if !have["X1_GRUPO"] {
			return advplrt.Nil, nil
		}
		for _, g := range u.grupos {
			rows, err := v.l4Rows("SELECT * FROM SX1 WHERE RTRIM(X1_GRUPO) = ?"+notDel(have)+" ORDER BY X1_ORDEM", g)
			if err != nil {
				return advplrt.Nil, catchable(l4Err("FWSX1Util: %w", err))
			}
			if len(rows) > 0 {
				u.dados[g] = rows
			}
		}
		return advplrt.Nil, nil
	case "GETGROUP":
		g := getArgString(args, 0, "")
		if g != strings.TrimSpace(g) { // a chave tem de casar exata (medido)
			return advplrt.NewArray(nil), nil
		}
		rows, ok := u.dados[g]
		if !ok || g == "" {
			return advplrt.NewArray(nil), nil
		}
		perg := make([]advplrt.Value, 0, len(rows))
		for _, r := range rows {
			o := advplrt.NewObject("FWSX1Question", nil)
			for c, val := range r {
				if strings.HasPrefix(c, "X1_") {
					o.SetProp("C"+c, advplrt.NewString(val))
				}
			}
			perg = append(perg, o)
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewString(g), advplrt.NewArray(perg)}), nil
	}
	if method == "EXISTPERGUNTE" {
		return v.l8dExistPergunte(args)
	}
	return advplrt.Nil, errSemMetodoEm("FWSX1Util", method)
}
