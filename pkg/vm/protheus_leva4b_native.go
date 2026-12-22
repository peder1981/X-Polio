package vm

// Leva 4b: empresa (SM0), trava simples, aCols, log, perguntas (PutSX1),
// confirmações e legenda de tela.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// sm0Phys: tabela física das empresas — SM0 se existir, senão SYS_COMPANY
// (Protheus 12 com DBAccess).
func (v *VM) sm0Phys() string {
	if len(v.l4Cols("SM0")) > 0 {
		return "SM0"
	}
	if len(v.l4Cols("SYS_COMPANY")) > 0 {
		return "SYS_COMPANY"
	}
	return ""
}

func (v *VM) dynStr(name string) string {
	return strings.TrimSpace(advplrt.ToString(v.dynEnv[name]))
}

func (v *VM) callSM0UtilMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "NEW":
		v.push(obj)
		return nil
	case "GETSM0DATA":
	default:
		return l4Err("unknown method %s on FWSM0Util", method)
	}
	// GetSM0Data([cEmp], [cFil], aCampos) -> {{campo, valor}, ...}
	fis := v.sm0Phys()
	var out []advplrt.Value
	campos, _ := getArg(args, 2).(*advplrt.ArrayValue)
	if fis != "" && campos != nil {
		have := v.l4Cols(fis)
		emp, fil := getArgString(args, 0, v.dynStr("CEMPANT")), getArgString(args, 1, v.dynStr("CFILANT"))
		where, qa := "1 = 1"+notDel(have), []any{}
		if strings.TrimSpace(emp) != "" {
			where += " AND RTRIM(M0_CODIGO) = ?"
			qa = append(qa, strings.TrimSpace(emp))
		}
		if strings.TrimSpace(fil) != "" {
			where += " AND RTRIM(M0_CODFIL) = ?"
			qa = append(qa, strings.TrimSpace(fil))
		}
		rows, err := v.l4Rows("SELECT * FROM "+fis+" WHERE "+where+" ORDER BY M0_CODIGO, M0_CODFIL", qa...)
		if err != nil {
			return l4Err("FWSM0Util: %w", err)
		}
		for _, e := range campos.Elements {
			c := strings.ToUpper(strings.TrimSpace(advplrt.ToString(e)))
			var val advplrt.Value = advplrt.Nil
			if len(rows) > 0 && have[c] {
				val = advplrt.NewString(rowGet(rows[0], c))
			}
			out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(c), val}))
		}
	}
	v.push(advplrt.NewArray(out))
	return nil
}

var sx1Cols = strings.Fields(`X1_GRUPO X1_ORDEM X1_PERGUNT X1_PERSPA X1_PERENG X1_VARIAVL X1_TIPO X1_TAMANHO
X1_DECIMAL X1_PRESEL X1_GSC X1_VALID X1_F3 X1_GRPSXG X1_PYME X1_VAR01 X1_DEF01 X1_DEFSPA1 X1_DEFENG1 X1_CNT01
X1_DEF02 X1_DEFSPA2 X1_DEFENG2 X1_DEF03 X1_DEFSPA3 X1_DEFENG3 X1_DEF04 X1_DEFSPA4 X1_DEFENG4 X1_DEF05 X1_DEFSPA5
X1_DEFENG5`)

// putSX1 inclui a pergunta (grupo + ordem) no SX1 se ainda não existe; cria
// o SX1 com as colunas padrão quando o banco não tem.
func (v *VM) putSX1(args []advplrt.Value) error {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return advplrt.NewError("PutSX1: nenhum banco de dados conectado")
	}
	have := tableCols(eng, "SX1")
	padrao := func() map[string]bool { // colunas do SX1 que o PutSX1 cria
		m := map[string]bool{"X1_HELP": true, "D_E_L_E_T_": true, "R_E_C_N_O_": true}
		for _, c := range sx1Cols {
			m[c] = true
		}
		return m
	}
	if len(have) == 0 && tableExists(eng, "SX1") {
		have = padrao() // DBAccess com SX1 vazio: não lê a estrutura
	}
	if len(have) == 0 {
		var defs []string
		for _, c := range sx1Cols {
			t := "VARCHAR(60)"
			switch c {
			case "X1_TAMANHO", "X1_DECIMAL", "X1_PRESEL":
				t = "NUMERIC(6)"
			case "X1_GRUPO":
				t = "VARCHAR(10)"
			}
			defs = append(defs, c+" "+t)
		}
		defs = append(defs, "X1_HELP VARCHAR(250)", "D_E_L_E_T_ VARCHAR(1) DEFAULT ' '", "R_E_C_N_O_ NUMERIC(10)")
		if err := eng.Exec("CREATE TABLE SX1 (" + strings.Join(defs, ", ") + ")"); err != nil && !tableExists(eng, "SX1") {
			return l4Err("PutSX1: criar SX1: %w", err)
		}
		have = padrao()
	}
	grupo, ordem := getArgString(args, 0, ""), getArgString(args, 1, "")
	rows, err := l4Query(eng, "SELECT X1_ORDEM FROM SX1 WHERE RTRIM(X1_GRUPO) = ? AND RTRIM(X1_ORDEM) = ?"+notDel(have),
		strings.TrimSpace(grupo), strings.TrimSpace(ordem))
	if err != nil {
		return l4Err("PutSX1: %w", err)
	}
	if len(rows) > 0 {
		return nil // já existe: o PutSX1 não altera pergunta gravada
	}
	var cols, marks []string
	var vals []any
	for i, c := range sx1Cols {
		if !have[c] {
			continue
		}
		var x any
		switch a := getArg(args, i); c {
		case "X1_TAMANHO", "X1_DECIMAL", "X1_PRESEL":
			x = advplrt.ToFloat(a)
		default:
			s := advplrt.ToString(a)
			if advplrt.IsNil(a) || s == "" {
				s = " " // Oracle grava '' como NULL
			}
			x = s
		}
		cols, marks, vals = append(cols, c), append(marks, "?"), append(vals, x)
	}
	if have["X1_HELP"] {
		var help []string
		if h, ok := getArg(args, 32).(*advplrt.ArrayValue); ok {
			for _, e := range h.Elements {
				help = append(help, advplrt.ToString(e))
			}
		}
		s := strings.Join(help, " ")
		if s == "" {
			s = " "
		}
		cols, marks, vals = append(cols, "X1_HELP"), append(marks, "?"), append(vals, s)
	}
	if have["D_E_L_E_T_"] {
		cols, marks, vals = append(cols, "D_E_L_E_T_"), append(marks, "?"), append(vals, " ")
	}
	if have["R_E_C_N_O_"] {
		n, err := mvcNextRecno(eng, "SX1")
		if err != nil {
			return err
		}
		cols, marks, vals = append(cols, "R_E_C_N_O_"), append(marks, "?"), append(vals, n)
	}
	if err := l4Exec(eng, "INSERT INTO SX1 ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(marks, ", ")+")", vals...); err != nil {
		return l4Err("PutSX1: %w", err)
	}
	return nil
}

func (v *VM) registerLeva4bNatives(n map[string]nativeFn) {
	str := advplrt.NewString

	// OpenSM0(): abre o cadastro de empresas como alias SM0.
	n["OPENSM0"] = func(args []advplrt.Value) (advplrt.Value, error) {
		fis := v.sm0Phys()
		if fis == "" {
			return advplrt.Nil, advplrt.NewError("OpenSM0: cadastro de empresas (SM0/SYS_COMPANY) não encontrado")
		}
		s := v.dbGenStateFor()
		s.mu.Lock()
		s.physTable["SM0"] = fis
		s.mu.Unlock()
		return advplrt.Nil, nil
	}
	n["OPENSM0EXCL"] = n["OPENSM0"]
	n["FWGRPCOMPANY"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(v.dynStr("CEMPANT")), nil }
	n["FWSM0UTIL"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewObject("FWSM0Util", nil), nil }

	// GdDeleted([nLinha], [aHeader], [aCols]): a linha está apagada (último
	// elemento); sem nLinha, a linha n.
	n["GDDELETED"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, c := v.gdArrays(getArg(args, 1), getArg(args, 2))
		l := v.gdLine(getArg(args, 0))
		if c == nil || l < 1 || l > len(c.Elements) {
			return advplrt.False, nil
		}
		row, ok := c.Elements[l-1].(*advplrt.ArrayValue)
		if !ok || len(row.Elements) == 0 {
			return advplrt.False, nil
		}
		return advplrt.NewBool(advplrt.ToBool(row.Elements[len(row.Elements)-1])), nil
	}
	// SimpleLock([cAlias]): trava o registro atual sem incluir; .F. fora de
	// um registro válido.
	n["SIMPLELOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil {
			return advplrt.False, nil
		}
		ok := false
		err := v.withArea(strings.TrimSpace(getArgString(args, 0, "")), func() error {
			if v.dbEngine.EOF() || v.dbEngine.RecNo() <= 0 {
				return nil
			}
			// sem esperar: .F. se outra área tem a tabela travada
			if t, isTry := v.dbEngine.(interface{ TryRecLock() (bool, error) }); isTry {
				var err error
				ok, err = t.TryRecLock()
				return catchable(err)
			}
			ok = v.dbEngine.RecLock() == nil
			return nil
		})
		return advplrt.NewBool(ok), err
	}
	// FWLogMsg(cSeveridade, cTransacao, cGrupo, cCategoria, cPasso, cMsgId,
	// cMensagem, nMedida, nTempo, aMensagem): uma linha estruturada no log
	// do X-Polio (ADVPP_LOG, padrão x-polio/advpp.log na pasta de cache do
	// usuário). O
	// AppServer padrão não escreve nada no console.
	n["FWLOGMSG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		campos := []string{time.Now().Format(time.RFC3339)}
		for i := 0; i < 9; i++ {
			s := strings.TrimSpace(advplrt.ToString(getArg(args, i)))
			if advplrt.IsNil(getArg(args, i)) {
				s = ""
			}
			campos = append(campos, s)
		}
		if a, ok := getArg(args, 9).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				campos = append(campos, advplrt.ToString(e))
			}
		}
		// padrão na pasta de cache do usuário (privada): na pasta temporária
		// compartilhada, outro usuário poderia criar o arquivo antes
		logPath := os.Getenv("ADVPP_LOG")
		if logPath == "" {
			dir, err := os.UserCacheDir()
			if err != nil {
				return advplrt.Nil, nil
			}
			dir = filepath.Join(dir, "x-polio")
			if os.MkdirAll(dir, 0o700) != nil {
				return advplrt.Nil, nil
			}
			logPath = filepath.Join(dir, "advpp.log")
		}
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return advplrt.Nil, nil // log é best-effort, como o LogMsg
		}
		defer f.Close()
		fmt.Fprintln(f, strings.Join(campos, "|"))
		return advplrt.Nil, nil
	}
	n["PUTSX1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.putSX1(args)
	}
	// RpcConnect: conexão RPC proprietária entre AppServers Protheus — não
	// existe no X-Polio; devolve Nil, que é o retorno de conexão recusada.
	n["RPCCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// --- tela ---
	yesNo := func(fn string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			if v.uiProvider == nil {
				return advplrt.Nil, advplrt.NewError(fn + ": requer interface com o usuário (sem interface, verifique IsBlind())")
			}
			return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
		}
	}
	n["APMSGYESNO"] = yesNo("ApMsgYesNo")
	n["FWALERTYESNO"] = yesNo("FWAlertYesNo")
	// BrwLegenda(cTitulo, cSubtitulo, aLegenda{{cCor, cDescricao}}).
	n["BRWLEGENDA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ui, err := v.dialogUI("BrwLegenda")
		if err != nil {
			return advplrt.Nil, err
		}
		spec := dialogSpec{Title: getArgString(args, 0, "")}
		if s := getArgString(args, 1, ""); s != "" {
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: s}})
		}
		if a, ok := getArg(args, 2).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				if l, ok := e.(*advplrt.ArrayValue); ok && len(l.Elements) >= 2 {
					spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: advplrt.ToString(l.Elements[1]) + " (" + legendaCor(advplrt.ToString(l.Elements[0])) + ")"}})
				}
			}
		}
		spec.Buttons = []*dlgControl{{Kind: "button", Text: "Ok"}}
		data, _ := json.Marshal(spec)
		ui.Dialog(data)
		return advplrt.Nil, nil
	}
}

// legendaCor traduz as cores de legenda do Protheus (BR_VERDE, ENABLE...)
// no nome da cor, para qualquer interface.
func legendaCor(c string) string {
	c = strings.ToUpper(strings.TrimSpace(c))
	switch c {
	case "ENABLE":
		return "verde"
	case "DISABLE":
		return "vermelho"
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(c, "BR_"), "_", " "))
}
