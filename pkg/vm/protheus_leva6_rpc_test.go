package vm

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/advpl/compiler/pkg/db"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// RpcConnect/TRPC medidos no Protheus 12.1 (AppServer 20.3.2.14):
// objeto TRPC; CallProc/CallProcEx devolvem o retorno da função remota;
// SetTimeout devolve Nil; StartJob devolve .T.; erro na função remota faz
// CallProc devolver Nil e derruba a conexão (as chamadas seguintes também
// devolvem Nil); RpcDisconnect devolve Nil; servidor inalcançável → Nil.
func TestLeva6RpcConnect(t *testing.T) {
	var chamadas int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/xpolio/chamada" {
			http.NotFound(w, r)
			return
		}
		var req struct {
			Funcao  string `json:"funcao"`
			Args    []any  `json:"args"`
			Empresa string `json:"empresa"`
			Filial  string `json:"filial"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		atomic.AddInt32(&chamadas, 1)
		switch {
		case req.Funcao == "":
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": "nome de funcao invalido: "})
		case req.Funcao == "U_SOMA" && req.Empresa == "99" && req.Filial == "01":
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": req.Args[0].(float64) + req.Args[1].(float64)})
		default:
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": "type mismatch on +"})
		}
	}))
	defer srv.Close()
	t.Setenv("ADVPP_RPC_MAP", "10.9.9.9:1234="+srv.URL+"/rest")
	out := rodaComBanco(t, `
User Function T()
    Local oS := RpcConnect("10.9.9.9", 1234, "P12", "99", "01")
    Local oX := RpcConnect("127.0.0.1", 1, "P12", "99", "01")
    ConOut(ValType(oS) + "|" + GetClassName(oS) + "|" + ValType(oX))
    ConOut(cValToChar(oS:CallProc("U_SOMA", 2, 3)) + "|" + cValToChar(oS:CallProcEx("U_SOMA", 4, 5)))
    ConOut(ValType(oS:SetTimeout(30)) + "|" + cValToChar(oS:StartJob("U_SOMA", .T., 1, 2)))
    ConOut(ValType(oS:CallProc("U_ERRO")) + "|" + ValType(oS:CallProc("U_SOMA", 1, 1)))
    ConOut(ValType(RpcDisconnect(oS)))
Return
`)
	if out != "O|TRPC|U\n5|9\nU|.T.\nU|U\nU" {
		t.Fatalf("obtido %q", out)
	}
	// ping na conexão + 2 + StartJob + erro; depois do erro nada mais vai ao servidor.
	if n := atomic.LoadInt32(&chamadas); n != 5 {
		t.Fatalf("chamadas ao servidor: %d", n)
	}
}

// RpcDisconnect também derruba a conexão.
func TestLeva6RpcDisconnect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": "x"})
	}))
	defer srv.Close()
	t.Setenv("ADVPP_RPC_MAP", "h:1="+srv.URL)
	out := rodaComBanco(t, `
User Function T()
    Local oS := RpcConnect("h", 1, "P12")
    ConOut(cValToChar(oS:CallProc("DATE")))
    RpcDisconnect(oS)
    ConOut(ValType(oS:CallProc("DATE")))
Return
`)
	if out != "x\nU" {
		t.Fatalf("obtido %q", out)
	}
}

// O lado servidor do X-Polio (`advplc rpc`): mesma API da ponte, lista de
// funções obrigatória, cada chamada numa VM filha com a empresa/filial da
// conexão.
func TestLeva6RpcServidor(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	sv := NewVM(compilarPrg(t, `
User Function Soma(a, b)
Return a + b
User Function Erro()
    Local o := Nil
Return o:Falha()
User Function Emp()
Return FWCodEmp() + "/" + FWCodFil()
User Function Fora()
Return "nunca"
`), false)
	sv.SetDBEngine(eng)
	srv := httptest.NewServer(sv.RPCHandler([]string{"u_soma", "U_ERRO", "U_EMP", "DTOS"}))
	defer srv.Close()

	post := func(body string) string {
		resp, err := http.Post(srv.URL+"/xpolio/chamada", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return strings.TrimSpace(string(b))
	}
	if got := post(`{"funcao":"U_FORA","args":[]}`); got != `{"erro":"funcao nao permitida: U_FORA","ok":false}` {
		t.Fatalf("fora da lista: %s", got)
	}
	if got := post(`{"funcao":"","args":[]}`); got != `{"erro":"nome de funcao invalido: ","ok":false}` {
		t.Fatalf("nome vazio: %s", got)
	}

	t.Setenv("ADVPP_RPC_MAP", "xp:1234="+srv.URL)
	out := rodaComBanco(t, `
User Function T()
    Local oS := RpcConnect("xp", 1234, "P12", "99", "01")
    ConOut(cValToChar(oS:CallProc("U_SOMA", 2, 3)) + "|" + oS:CallProc("U_EMP") + "|" + oS:CallProc("DTOS", SToD("20261222")))
    ConOut(ValType(oS:CallProc("U_FORA")) + "|" + ValType(oS:CallProc("U_SOMA", 1, 1)))
    oS := RpcConnect("xp", 1234, "P12", "99", "01")
    ConOut(ValType(oS:CallProc("U_ERRO")) + "|" + ValType(oS:CallProc("U_SOMA", 1, 1)))
Return
`)
	if out != "5|99/01|20261222\nU|U\nU|U" {
		t.Fatalf("obtido %q", out)
	}
}

// RpcSetEnv(cEmp, cFil) — forma do Protheus — abre o ambiente: devolve .T.
// e preenche cEmpAnt, cFilAnt e cNumEmp. A forma do X-Polio,
// RpcSetEnv(cFilial de 6), continua como era.
func TestLeva6RpcSetEnvEmpresaFilial(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local lR := RpcSetEnv("99", "01")
    ConOut(cValToChar(lR) + "|" + cEmpAnt + "|" + cFilAnt + "|" + cNumEmp + "|" + FWCodEmp() + "|" + FWCodFil())
    ConOut(cValToChar(RpcSetEnv("0101")) + "|" + cValToChar(RpcSetEnv("010101")))
Return
`)
	if out != ".T.|99|01|9901|99|01\n.F.|.T." {
		t.Fatalf("obtido %q", out)
	}
}

// CallProc de função que o compilador do Protheus resolve antes (Len,
// SubStr, Upper...): medido no AppServer 20.3.2.14, devolve Nil sem
// executar e a conexão continua viva; sem ErrorBlock próprio é erro
// "Invalid function call". PCOUNT derruba a conexão. #pragma CALLPROC
// EXECUTA executa essas funções mesmo assim.
func TestLeva6RpcCallProcEmbutida(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	sv := NewVM(compilarPrg(t, "User Function Um()\nReturn 1\n"), false)
	sv.SetDBEngine(eng)
	srv := httptest.NewServer(sv.RPCHandler([]string{"U_UM", "LEN", "PCOUNT"}))
	defer srv.Close()
	t.Setenv("ADVPP_RPC_MAP", "xp:1234="+srv.URL)

	out := rodaComBanco(t, `
User Function T()
    Local oS := RpcConnect("xp", 1234, "P12", "99", "01")
    Local bOld := ErrorBlock({|e| Break(e)})
    ConOut(ValType(oS:CallProc("LEN", "abcd")) + cValToChar(oS:CallProc("U_UM")))
    ConOut(ValType(oS:CallProc("PCOUNT")) + ValType(oS:CallProc("U_UM")))
    ErrorBlock(bOld)
Return
`)
	if out != "U1\nUU" {
		t.Fatalf("obtido %q", out)
	}

	_, err = rodaComBancoErr(t, `
User Function T()
    Local oS := RpcConnect("xp", 1234, "P12", "99", "01")
    oS:CallProc("Len", "abcd")
Return
`)
	if err == nil || !strings.Contains(err.Error(), "Invalid function call : LEN") {
		t.Fatalf("sem ErrorBlock: err = %v", err)
	}

	out = rodaComBanco(t, `
#pragma CALLPROC EXECUTA
User Function T()
    Local oS := RpcConnect("xp", 1234, "P12", "99", "01")
    ConOut(cValToChar(oS:CallProc("LEN", "abcd")))
Return
`)
	if out != "4" {
		t.Fatalf("pragma: %q", out)
	}
}

// rodaComBancoErr: como rodaComBanco, mas devolve o erro da execução.
func rodaComBancoErr(t *testing.T, src string) (string, error) {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	_, err = v.Run()
	return strings.TrimSpace(out.String()), err
}

// `advplc rpc --tls-cert/--tls-key` com certificado próprio: RpcConnect sem
// ADVPP_RPC_MAP percebe o servidor HTTPS e passa a usá-lo, confiando no
// certificado de ADVPP_RPC_CA (PEM). Antes devolvia Nil.
func TestLeva6RpcConnectTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Funcao string `json:"funcao"`
			Args   []any  `json:"args"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Funcao == "U_SOMA" {
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": req.Args[0].(float64) + req.Args[1].(float64)})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": false})
	}))
	defer srv.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	pemCert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(ca, pemCert, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ADVPP_RPC_MAP", "")
	t.Setenv("ADVPP_RPC_CA", ca)
	u, _ := url.Parse(srv.URL)
	out := rodaComBanco(t, `
User Function T()
    Local oS := RpcConnect("`+u.Hostname()+`", `+u.Port()+`, "P12")
    ConOut(ValType(oS) + "|" + cValToChar(oS:CallProc("U_SOMA", 20, 22)))
Return
`)
	if out != "O|42" {
		t.Fatalf("obtido %q", out)
	}
	// sem a CA, o certificado próprio não é aceito: Nil, como servidor inválido
	t.Setenv("ADVPP_RPC_CA", "")
	out = rodaComBanco(t, `
User Function T()
    ConOut(ValType(RpcConnect("`+u.Hostname()+`", `+u.Port()+`, "P12")))
Return
`)
	if out != "U" {
		t.Fatalf("sem CA: obtido %q", out)
	}
}
