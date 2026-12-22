package vm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Ponte para o Protheus: função que o X-Polio não tem (rotina do ERP como
// MATA410, MaFisRet, CalcEst...) é executada num AppServer Protheus de
// verdade, pelo serviço REST XPOLIOPONTE (tools/protheus-ponte). Liga com
// ADVPP_PROTHEUS_REST=<url base do REST, ex. http://srv:8080/rest>; usuário
// e senha do REST em ADVPP_PROTHEUS_USER / ADVPP_PROTHEUS_PASS.
// Os dados ficam no mesmo banco (DBAccess); a área de trabalho e as
// variáveis Private do X-Polio NÃO vão junto — só os argumentos.

var ponteHTTP = &http.Client{Timeout: 120 * time.Second}

func ponteURL() string { return strings.TrimRight(os.Getenv("ADVPP_PROTHEUS_REST"), "/") }

// chamaProtheus tira os argumentos da pilha, chama o Protheus e empilha o retorno.
func (v *VM) chamaProtheus(name string, argCount int) error {
	args := make([]advplrt.Value, argCount)
	for i := argCount - 1; i >= 0; i-- {
		val := v.pop()
		if r, ok := val.(*advplrt.RefValue); ok {
			val = r.Get()
		}
		args[i] = val
	}
	v.namedArgs = v.namedArgs[:0]
	v.argCounter = 0
	enc := make([]any, len(args))
	for i, a := range args {
		x, err := ponteEnc(a)
		if err != nil {
			return advplrt.NewError(fmt.Sprintf("Protheus: %s: argumento %d: %v", name, i+1, err))
		}
		enc[i] = x
	}
	req := map[string]any{"funcao": strings.ToUpper(name), "args": enc}
	if e, err := v.callNat("FWCODEMP"); err == nil && strings.TrimSpace(advplrt.ToString(e)) != "" {
		req["empresa"] = strings.TrimSpace(advplrt.ToString(e))
		if f, err := v.callNat("FWCODFIL"); err == nil {
			req["filial"] = strings.TrimSpace(advplrt.ToString(f))
		}
	}
	body, _ := json.Marshal(req)
	hr, err := http.NewRequest(http.MethodPost, ponteURL()+"/xpolio/chamada", bytes.NewReader(body))
	if err != nil {
		return err
	}
	hr.Header.Set("Content-Type", "application/json")
	if u := os.Getenv("ADVPP_PROTHEUS_USER"); u != "" {
		hr.SetBasicAuth(u, os.Getenv("ADVPP_PROTHEUS_PASS"))
	}
	resp, err := ponteHTTP.Do(hr)
	if err != nil {
		return advplrt.NewError("Protheus: " + err.Error())
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return advplrt.NewError("Protheus: " + err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return advplrt.NewError(fmt.Sprintf("Protheus: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw))))
	}
	var out struct {
		Ok   bool            `json:"ok"`
		Ret  json.RawMessage `json:"ret"`
		Erro string          `json:"erro"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return advplrt.NewError("Protheus: resposta inválida: " + err.Error())
	}
	if !out.Ok {
		return advplrt.NewError("Protheus: " + out.Erro)
	}
	var x any
	if len(out.Ret) > 0 {
		if err := json.Unmarshal(out.Ret, &x); err != nil {
			return advplrt.NewError("Protheus: retorno inválido: " + err.Error())
		}
	}
	val, err := ponteDec(x)
	if err != nil {
		return advplrt.NewError("Protheus: " + err.Error())
	}
	v.push(val)
	return nil
}

// Formato na ponte: número, texto, lógico e Nil viram JSON direto; data é
// {"d":"AAAAMMDD"} ("" = data vazia); array é lista. Bloco de código e
// objeto não atravessam.
func ponteEnc(a advplrt.Value) (any, error) {
	switch x := a.(type) {
	case nil, *advplrt.NilValue:
		return nil, nil
	case *advplrt.NumberValue:
		return x.Val, nil
	case *advplrt.StringValue:
		return x.Val, nil
	case *advplrt.BoolValue:
		return x.Val, nil
	case *advplrt.DateValue:
		if x.Val.IsZero() {
			return map[string]string{"d": ""}, nil
		}
		return map[string]string{"d": x.Val.Format("20060102")}, nil
	case *advplrt.ArrayValue:
		l := make([]any, len(x.Elements))
		for i, e := range x.Elements {
			y, err := ponteEnc(e)
			if err != nil {
				return nil, err
			}
			l[i] = y
		}
		return l, nil
	}
	return nil, fmt.Errorf("tipo %s não atravessa a ponte", a.Type())
}

func ponteDec(x any) (advplrt.Value, error) {
	switch y := x.(type) {
	case nil:
		return advplrt.Nil, nil
	case float64:
		return advplrt.NewNumber(y), nil
	case string:
		return advplrt.NewString(y), nil
	case bool:
		return advplrt.NewBool(y), nil
	case []any:
		l := make([]advplrt.Value, len(y))
		for i, e := range y {
			v, err := ponteDec(e)
			if err != nil {
				return nil, err
			}
			l[i] = v
		}
		return advplrt.NewArray(l), nil
	case map[string]any:
		d, ok := y["d"].(string)
		if !ok {
			return nil, fmt.Errorf("objeto inesperado no retorno")
		}
		if d == "" {
			return advplrt.NewDate(time.Time{}), nil
		}
		t, err := time.Parse("20060102", d)
		if err != nil {
			return nil, fmt.Errorf("data inválida %q", d)
		}
		return advplrt.NewDate(t), nil
	}
	return nil, fmt.Errorf("valor inesperado no retorno")
}
