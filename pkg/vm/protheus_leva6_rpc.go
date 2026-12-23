package vm

import (
	"bytes"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// RPC entre servidores (RpcConnect / objeto TRPC), sem o protocolo binário
// do AppServer: a chamada vai como JSON para o endpoint /xpolio/chamada,
// que existe em dois lados:
//   - Protheus: serviço REST XPOLIOPONTE (tools/protheus-ponte), que roda a
//     função com a empresa/filial da conexão (lista XPOLIOPONTE do ini);
//   - X-Polio: `advplc rpc`, com a mesma lista obrigatória de funções.
// Endereço: ADVPP_RPC_MAP="host:porta=urlBase[;host:porta=urlBase]" liga o
// par do RpcConnect à URL (ex. o REST do Protheus); sem entrada, a URL é
// http://host:porta (o `advplc rpc` ouvindo nessa porta). Usuário e senha
// em ADVPP_RPC_USER / ADVPP_RPC_PASS. Servidor com TLS (--tls-cert) é
// percebido sozinho; certificado próprio precisa de ADVPP_RPC_CA (PEM).
//
// Comportamento medido no Protheus (AppServer 20.3.2.14): retorno TRPC;
// CallProc/CallProcEx devolvem o retorno remoto (objeto e bloco viram Nil);
// erro na função remota → Nil e a conexão cai (chamadas seguintes → Nil);
// SetTimeout → Nil; StartJob(cFunc, lEspera, ...) → .T.; RpcDisconnect →
// Nil; servidor, porta ou ambiente inválidos → RpcConnect devolve Nil.
// Divergência: no Protheus, CallProc de funções que o compilador resolve em
// linha (Len, SubStr, AllTrim, Upper, StrZero) devolve Nil; aqui executa.

type l6Rpc struct {
	url, emp, fil string
	cli           *http.Client
	vivo          bool
}

func l6RpcURL(host string, porta int) string {
	chave := strings.ToLower(strings.TrimSpace(host)) + ":" + strconv.Itoa(porta)
	for _, e := range strings.FieldsFunc(os.Getenv("ADVPP_RPC_MAP"), func(r rune) bool { return r == ';' }) {
		k, u, ok := strings.Cut(strings.TrimSpace(e), "=")
		if ok && strings.ToLower(strings.TrimSpace(k)) == chave {
			return strings.TrimRight(strings.TrimSpace(u), "/")
		}
	}
	return "http://" + strings.TrimSpace(host) + ":" + strconv.Itoa(porta)
}

// l6RpcClient: cliente HTTP do RPC; ADVPP_RPC_CA (arquivo PEM) soma
// certificados confiáveis aos do sistema (servidor com certificado próprio).
func l6RpcClient(timeout time.Duration) *http.Client {
	cli := &http.Client{Timeout: timeout}
	if ca := os.Getenv("ADVPP_RPC_CA"); ca != "" {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if b, err := os.ReadFile(ca); err == nil && pool.AppendCertsFromPEM(b) {
			cli.Transport = &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
		}
	}
	return cli
}

// ping manda uma chamada vazia (prova que o servidor está no ar).
func (r *l6Rpc) ping() (*http.Response, []byte, error) {
	hr, err := http.NewRequest(http.MethodPost, r.url+"/xpolio/chamada", strings.NewReader(`{"funcao":"","args":[]}`))
	if err != nil {
		return nil, nil, err
	}
	hr.Header.Set("Content-Type", "application/json")
	if u := os.Getenv("ADVPP_RPC_USER"); u != "" {
		hr.SetBasicAuth(u, os.Getenv("ADVPP_RPC_PASS"))
	}
	ping := *r.cli
	ping.Timeout = 15 * time.Second
	resp, err := ping.Do(hr)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp, raw, nil
}

// chama manda uma chamada; ok=false quando a conexão não respondeu ou a
// função remota deu erro.
func (r *l6Rpc) chama(funcao string, args []advplrt.Value) (advplrt.Value, bool) {
	enc := make([]any, len(args))
	for i, a := range args {
		if ref, ok := a.(*advplrt.RefValue); ok {
			a = ref.Get()
		}
		x, err := ponteEnc(a)
		if err != nil {
			x = nil // objeto e bloco não atravessam, como no Protheus
		}
		enc[i] = x
	}
	req := map[string]any{"funcao": strings.ToUpper(strings.TrimSpace(funcao)), "args": enc}
	if r.emp != "" {
		req["empresa"], req["filial"] = r.emp, r.fil
	}
	body, _ := json.Marshal(req)
	hr, err := http.NewRequest(http.MethodPost, r.url+"/xpolio/chamada", bytes.NewReader(body))
	if err != nil {
		return advplrt.Nil, false
	}
	hr.Header.Set("Content-Type", "application/json")
	if u := os.Getenv("ADVPP_RPC_USER"); u != "" {
		hr.SetBasicAuth(u, os.Getenv("ADVPP_RPC_PASS"))
	}
	resp, err := r.cli.Do(hr)
	if err != nil {
		return advplrt.Nil, false
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return advplrt.Nil, false
	}
	var out struct {
		Ok  bool            `json:"ok"`
		Ret json.RawMessage `json:"ret"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return advplrt.Nil, false
	}
	if !out.Ok {
		return advplrt.Nil, false
	}
	var x any
	if len(out.Ret) > 0 && json.Unmarshal(out.Ret, &x) != nil {
		return advplrt.Nil, false
	}
	val, err := ponteDec(x)
	if err != nil {
		return advplrt.Nil, true
	}
	return val, true
}

func (v *VM) registerLeva6Rpc(n map[string]nativeFn) {
	// RpcConnect(cServer, nPort, cEnv, [cEmp], [cFil], ...) -> oTRPC | Nil.
	n["RPCCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		host := advplrt.ToString(getArg(args, 0))
		porta := int(advplrt.ToFloat(getArg(args, 1)))
		if strings.TrimSpace(host) == "" || porta <= 0 {
			return advplrt.Nil, nil
		}
		r := &l6Rpc{
			url: l6RpcURL(host, porta),
			emp: strings.TrimSpace(advplrt.ToString(getArg(args, 3))),
			fil: strings.TrimSpace(advplrt.ToString(getArg(args, 4))),
			cli: l6RpcClient(120 * time.Second),
		}
		// Conexão = o servidor responde ao endpoint (nome vazio é recusado
		// por ele, mas a resposta prova que está no ar).
		resp, raw, err := r.ping()
		if err == nil && resp.StatusCode == http.StatusBadRequest && strings.HasPrefix(r.url, "http://") &&
			strings.Contains(string(raw), "HTTPS server") {
			// `advplc rpc --tls-cert`: o servidor só fala HTTPS
			r.url = "https://" + strings.TrimPrefix(r.url, "http://")
			resp, raw, err = r.ping()
		}
		if err != nil {
			return advplrt.Nil, nil
		}
		var js map[string]any
		if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &js) != nil {
			return advplrt.Nil, nil
		}
		r.vivo = true
		obj := advplrt.NewObject("TRPC", nil)
		obj.Native = r
		return obj, nil
	}
	n["RPCDISCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if o, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
			if r, ok := o.Native.(*l6Rpc); ok {
				r.vivo = false
			}
		}
		return advplrt.Nil, nil
	}
}

func (v *VM) callTRPCMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	r, ok := obj.Native.(*l6Rpc)
	if !ok {
		return advplrt.NewError("TRPC: objeto sem conexão")
	}
	switch method {
	case "CALLPROC", "CALLPROCEX", "__CALLPROCEXEC":
		if !r.vivo {
			v.push(advplrt.Nil)
			return nil
		}
		f := strings.ToUpper(strings.TrimSpace(advplrt.ToString(getArg(args, 0))))
		if method != "__CALLPROCEXEC" && l6RpcEmbutida[f] {
			// Medido: o Protheus resolve estas no compilador e não as acha
			// pelo nome; devolve Nil e a conexão segue (PCOUNT a derruba).
			// Sem ErrorBlock próprio o programa aborta com RPCERROR.
			if f == "PCOUNT" {
				r.vivo = false
			}
			if v.errorBlock == nil {
				return advplrt.NewError("RPCERROR CallProc " + f + "\nRPCERROR: \nInvalid function call : " + f)
			}
			v.push(advplrt.Nil)
			return nil
		}
		val, ok := r.chama(f, args[min(1, len(args)):])
		if !ok {
			r.vivo = false
		}
		v.push(val)
	case "STARTJOB":
		// StartJob(cFunc, lEspera, ...): .T. (medido, com e sem espera).
		if r.vivo && len(args) > 0 {
			f := advplrt.ToString(args[0])
			var resto []advplrt.Value
			if len(args) > 2 {
				resto = append(resto, args[2:]...)
			}
			if advplrt.ToBool(getArg(args, 1)) {
				r.chama(f, resto)
			} else {
				go r.chama(f, resto)
			}
		}
		v.push(advplrt.True)
	case "SETTIMEOUT":
		if s := advplrt.ToFloat(getArg(args, 0)); s > 0 {
			r.cli.Timeout = time.Duration(s * float64(time.Second))
		}
		v.push(advplrt.Nil)
	case "DISCONNECT":
		r.vivo = false
		v.push(advplrt.Nil)
	default:
		return errSemMetodo(obj, method)
	}
	return nil
}

// RPCHandler é o lado servidor do RPC do X-Polio (`advplc rpc`): atende
// POST /xpolio/chamada com o mesmo contrato da ponte XPOLIOPONTE
// ({"funcao","args","empresa","filial"} → {"ok","ret"|"erro"}). Só roda as
// funções da lista (nomes como o fonte chama, ex. U_SOMA); lista vazia
// recusa tudo. Cada chamada roda numa VM filha, como uma thread do
// AppServer, com RpcSetEnv(empresa, filial) quando a conexão informou.
// Com ADVPP_RPC_USER definido no servidor, exige usuário e senha.
func (v *VM) RPCHandler(permitidas []string) http.Handler {
	ok := map[string]bool{}
	for _, f := range permitidas {
		if f = strings.ToUpper(strings.TrimSpace(f)); f != "" {
			ok[f] = true
		}
	}
	responde := func(w http.ResponseWriter, m map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(m)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, hr *http.Request) {
		if hr.URL.Path != "/xpolio/chamada" || hr.Method != http.MethodPost {
			http.NotFound(w, hr)
			return
		}
		if u := os.Getenv("ADVPP_RPC_USER"); u != "" {
			du, dp, _ := hr.BasicAuth()
			if subtle.ConstantTimeCompare([]byte(du), []byte(u)) != 1 || subtle.ConstantTimeCompare([]byte(dp), []byte(os.Getenv("ADVPP_RPC_PASS"))) != 1 {
				http.Error(w, "nao autorizado", http.StatusUnauthorized)
				return
			}
		}
		var req struct {
			Funcao  string `json:"funcao"`
			Args    []any  `json:"args"`
			Empresa string `json:"empresa"`
			Filial  string `json:"filial"`
		}
		if err := json.NewDecoder(io.LimitReader(hr.Body, 64<<20)).Decode(&req); err != nil {
			responde(w, map[string]any{"ok": false, "erro": "requisicao invalida: " + err.Error()})
			return
		}
		f := strings.ToUpper(strings.TrimSpace(req.Funcao))
		if f == "" || strings.ContainsAny(f, " ()&;:,") {
			responde(w, map[string]any{"ok": false, "erro": "nome de funcao invalido: " + f})
			return
		}
		if !ok[f] {
			responde(w, map[string]any{"ok": false, "erro": "funcao nao permitida: " + f})
			return
		}
		args := make([]advplrt.Value, len(req.Args))
		for i, a := range req.Args {
			x, err := ponteDec(a)
			if err != nil {
				responde(w, map[string]any{"ok": false, "erro": "argumento " + strconv.Itoa(i+1) + ": " + err.Error()})
				return
			}
			args[i] = x
		}
		ret, err := v.rpcExecuta(f, req.Empresa, req.Filial, args)
		if err != nil {
			responde(w, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		x, err := ponteEnc(ret)
		if err != nil {
			x = nil // objeto e bloco voltam Nil, como no Protheus
		}
		responde(w, map[string]any{"ok": true, "ret": x})
	})
}

// l6RpcEmbutida: funções que o compilador do Protheus resolve antes e que
// o CallProc não acha pelo nome (medido no AppServer 20.3.2.14). TYPE não
// entra: no Protheus o CallProc("TYPE") derruba o processo do chamador.
var l6RpcEmbutida = map[string]bool{
	"LEN": true, "SUBSTR": true, "SUBS": true, "UPPER": true, "LOWER": true,
	"ALLTRIM": true, "TRIM": true, "LTRIM": true, "RTRIM": true, "ROUND": true,
	"STRZERO": true, "VAL": true, "PCOUNT": true,
}

func (v *VM) rpcExecuta(f, emp, fil string, args []advplrt.Value) (ret advplrt.Value, err error) {
	job, done, err := v.newChildVM()
	if err != nil {
		return nil, err
	}
	defer done()
	defer func() {
		if r := recover(); r != nil {
			ret, err = nil, advplrt.NewError("erro na funcao remota: "+strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(r), "\n", " ")))
		}
	}()
	if strings.TrimSpace(emp) != "" {
		if _, err := job.callNat("RPCSETENV", advplrt.NewString(emp), advplrt.NewString(fil)); err != nil {
			return nil, err
		}
	}
	if _, achou := job.bc.ResolveFunc(f); achou {
		return job.RunFunction(f, args)
	}
	if n, achou := job.nomeNativo(f); achou {
		return job.callNat(n, args...)
	}
	return nil, advplrt.NewError("InterFunctionCall: cannot find function " + f + " in AppMap")
}
