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

package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GET /poui-asset — serve assets relativos do cwd com a mesma checagem
// de caminho do upload, exigindo sid de sessão viva.

func assetReq(t *testing.T, sid, p string) *httptest.ResponseRecorder {
	t.Helper()
	ts := httptest.NewServer(New("t.prw", nil).Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/poui-asset?sid=" + sid + "&p=" + p)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	rec := httptest.NewRecorder()
	rec.Code = resp.StatusCode
	rec.Body.Write(body)
	return rec
}

func TestAssetSessaoDesconhecida404(t *testing.T) {
	rec := assetReq(t, "nao-existe", "x.png")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestAssetTraversal403(t *testing.T) {
	srv := New("t.prw", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	srv.mu.Lock()
	srv.sessions["s1"] = &session{sid: "s1"}
	srv.mu.Unlock()
	for _, p := range []string{"../etc/passwd", "..%2F..%2Fetc%2Fpasswd", "a/../../b"} {
		resp, err := http.Get(ts.URL + "/poui-asset?sid=s1&p=" + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusNotFound {
			t.Fatalf("p=%q code=%d", p, resp.StatusCode)
		}
	}
}

func TestAssetOkServeArquivo(t *testing.T) {
	dir := t.TempDir()
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := New("t.prw", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	srv.mu.Lock()
	srv.sessions["s1"] = &session{sid: "s1"}
	srv.mu.Unlock()
	resp, err := http.Get(ts.URL + "/poui-asset?sid=s1&p=logo.png")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "PNG" {
		t.Fatalf("code=%d body=%q", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("content-type = %q", ct)
	}
}

func TestAssetSoImagem403(t *testing.T) {
	dir := t.TempDir()
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"advpp.db", "README.md", "app.prw", ".env", "logo.PNG.db"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("segredo"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	srv := New("t.prw", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	srv.mu.Lock()
	srv.sessions["s1"] = &session{sid: "s1"}
	srv.mu.Unlock()
	for _, p := range []string{"advpp.db", "README.md", "app.prw", ".env", "logo.PNG.db"} {
		resp, err := http.Get(ts.URL + "/poui-asset?sid=s1&p=" + p)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden || string(body) == "segredo" {
			t.Fatalf("p=%q code=%d (deveria ser 403)", p, resp.StatusCode)
		}
	}
}

// A página servida a visitantes não leva o aviso de licença com nome de
// autor (fica só em web/src/index.html): `make web` o remove do dist.
func TestDistIndexSemCabecalhoDeLicenca(t *testing.T) {
	b, err := distFS.ReadFile("dist/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "Copyright") || strings.Contains(string(b), "<!--") {
		t.Fatal("dist/index.html ainda tem o comentário de licença; rode `make web`")
	}
}
