package vm

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFWRestCliente(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/ok":
			w.Write([]byte(r.Method + "|" + r.URL.RawQuery + "|" + string(b) + "|" + r.Header.Get("X-Tok")))
		default:
			w.WriteHeader(404)
			w.Write([]byte("nada"))
		}
	}))
	defer srv.Close()
	out := rodaComDlg(t, nil, strings.ReplaceAll(`
User Function T()
    Local oRest := FWRest():New("URL")
    Local aHead := {"X-Tok: abc"}
    oRest:SetPath("/api/ok")
    oRest:SetPostParams('{"a":1}')
    ConOut(cValToChar(oRest:Post(aHead)) + "#" + oRest:GetResult() + "#" + oRest:GetHTTPCode())
    oRest:SetPath("/api/ok?x=1")
    ConOut(cValToChar(oRest:Get(aHead)) + "#" + oRest:GetResult())
    oRest:SetPath("/api/ok")
    ConOut(cValToChar(oRest:Put(aHead, "corpo")) + "#" + oRest:GetResult())
    ConOut(cValToChar(oRest:Delete(aHead)) + "#" + oRest:GetResult())
    oRest:SetPath("/nao")
    ConOut(cValToChar(oRest:Get()) + "#" + oRest:GetLastError() + "#" + oRest:GetHTTPCode())
    oRest:SetChkStatus(.F.)
    ConOut(cValToChar(oRest:Get()) + "#" + oRest:GetResult() + "#" + oRest:GetHTTPCode())
    oRest := FWRest():New("http://127.0.0.1:1")
    oRest:SetPath("/")
    oRest:SetTimeOut(2)
    ConOut(cValToChar(oRest:Get()) + "#" + cValToChar(!Empty(oRest:GetLastError())))
Return
`, "URL", srv.URL))
	want := "" +
		".T.#POST||{\"a\":1}|abc#200\n" +
		".T.#GET|x=1||abc\n" +
		".T.#PUT||corpo|abc\n" +
		".T.#DELETE|||abc\n" +
		".F.#404 Not Found#404\n" +
		".T.#nada#404\n" +
		".F.#.T."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
