package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdRpcServidor(t *testing.T) {
	// Pasta própria: o banco da VM do servidor segue aberto até o fim do
	// processo, e o Windows não apaga arquivo aberto (t.TempDir falharia).
	dir, err0 := os.MkdirTemp("", "rpcsrv")
	if err0 != nil {
		t.Fatal(err0)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	fonte := filepath.Join(dir, "srv.prw")
	os.WriteFile(fonte, []byte("User Function Soma(a, b)\nReturn a + b\n"), 0o644)
	if _, _, err := rpcServidor([]string{fonte, "--db-path", filepath.Join(dir, "x.db")}); err == nil || !strings.Contains(err.Error(), "--allow") {
		t.Fatalf("sem lista deveria recusar: %v", err)
	}
	srv, _, err := rpcServidor([]string{fonte, "--port", "4321", "--allow", "U_SOMA", "--db-path", filepath.Join(dir, "x.db")})
	if err != nil {
		t.Fatal(err)
	}
	if srv.Addr != "127.0.0.1:4321" {
		t.Fatalf("endereço: %s", srv.Addr)
	}
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/xpolio/chamada", "application/json", strings.NewReader(`{"funcao":"U_SOMA","args":[2,3]}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if got := strings.TrimSpace(string(b)); got != `{"ok":true,"ret":5}` {
		t.Fatalf("resposta: %s", got)
	}
}
