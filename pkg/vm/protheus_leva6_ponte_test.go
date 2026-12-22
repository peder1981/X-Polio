package vm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// Função que o X-Polio não tem vai para o Protheus pela ponte REST
// (ADVPP_PROTHEUS_REST). O servidor falso faz o papel do serviço
// XPOLIOPONTE instalado no AppServer.
func TestLeva6PonteChamaProtheus(t *testing.T) {
	var recebido struct {
		Funcao string `json:"funcao"`
		Args   []any  `json:"args"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if r.URL.Path != "/rest/xpolio/chamada" || u != "admin" || p != "segredo" {
			http.Error(w, "nao", http.StatusUnauthorized)
			return
		}
		json.NewDecoder(r.Body).Decode(&recebido)
		if recebido.Funcao == "FALHA" {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": "variable does not exist X"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": []any{"a", 2.5, true, nil, map[string]any{"d": "20261222"}, map[string]any{"d": ""}}})
	}))
	defer srv.Close()
	t.Setenv("ADVPP_PROTHEUS_REST", srv.URL+"/rest")
	t.Setenv("ADVPP_PROTHEUS_USER", "admin")
	t.Setenv("ADVPP_PROTHEUS_PASS", "segredo")
	out := rodaComBanco(t, `
User Function T()
    Local aR := MaFisRetXP("x", 1, .F., SToD("20260101"), {"y", Nil})
    Local oE
    Local bOld := ErrorBlock({|e| Break(e)})
    ConOut(aR[1] + "|" + cValToChar(aR[2]) + "|" + cValToChar(aR[3]) + "|" + ValType(aR[4]) + "|" + DToS(aR[5]) + "|" + cValToChar(Empty(aR[6])))
    Begin Sequence
        Falha()
    Recover Using oE
        ConOut("erro: " + oE:Description)
    End Sequence
Return
`)
	if out != "a|2.5|.T.|U|20261222|.T.\nerro: Protheus: variable does not exist X" {
		t.Fatalf("obtido %q", out)
	}
	b, _ := json.Marshal(recebido.Args)
	if recebido.Funcao != "FALHA" || string(b) != `[]` {
		t.Fatalf("última chamada: %s %s", recebido.Funcao, b)
	}
}

func TestLeva6PonteArgs(t *testing.T) {
	var args json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]json.RawMessage
		json.NewDecoder(r.Body).Decode(&m)
		args = m["args"]
		w.Write([]byte(`{"ok":true,"ret":null}`))
	}))
	defer srv.Close()
	t.Setenv("ADVPP_PROTHEUS_REST", srv.URL)
	rodaComBanco(t, `
User Function T()
    MaFisRetXP("x", 1, .F., SToD("20260101"), {"y", Nil}, CToD(""))
Return
`)
	if string(args) != `["x",1,false,{"d":"20260101"},["y",null],{"d":""}]` {
		t.Fatalf("args %s", args)
	}
}

// Sem a ponte configurada, continua o erro de função inexistente.
func TestLeva6PonteDesligada(t *testing.T) {
	t.Setenv("ADVPP_PROTHEUS_REST", "")
	v := NewVM(compilarPrg(t, "User Function T()\n MaFisRetXP()\nReturn\n"), false)
	if _, err := v.Run(); err == nil {
		t.Fatal("esperava erro")
	}
}

// Contra um AppServer de verdade (ADVPP_PROTHEUS_IT=1 e ADVPP_PROTHEUS_REST),
// com a ponte e a função de eco U_XP6ECO compiladas no RPO (roteiro de teste).
func TestLeva6PonteProtheusReal(t *testing.T) {
	if os.Getenv("ADVPP_PROTHEUS_IT") != "1" {
		t.Skip("sem Protheus de teste")
	}
	out := rodaComBanco(t, `
User Function T()
    Local aR := U_XP6ECO("abc", 1.5, .T., SToD("20261222"), {1, Nil})
    Local oE
    Local bOld := ErrorBlock({|e| Break(e)})
    ConOut(aR[1] + "|" + cValToChar(aR[2]) + "|" + cValToChar(aR[3]) + "|" + DToS(aR[4]) + "|" + cValToChar(aR[5][1]) + ValType(aR[5][2]) + "|" + aR[6] + "|" + aR[7])
    Begin Sequence
        NaoExisteNemLa(1)
    Recover Using oE
        ConOut("erro: " + oE:Description)
    End Sequence
Return
`)
	want := "abc|1.5|.T.|20261222|1U|20261222|ABC\nerro: Protheus: InterFunctionCall: cannot find function NAOEXISTENEMLA in AppMap"
	if out != want {
		t.Fatalf("obtido %q\nesperado %q", out, want)
	}
}
