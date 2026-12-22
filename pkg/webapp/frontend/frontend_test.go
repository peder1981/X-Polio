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

package frontend

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// ZIP no meio de um binário, como no webapp.so: lixo antes e depois, e um
// "PK\x05\x06" falso no sufixo que não pode ser confundido com o EOCD.
func TestOpenZipEmbutido(t *testing.T) {
	var z bytes.Buffer
	zw := zip.NewWriter(&z)
	for name, body := range map[string]string{
		"index.html": "<html>", "resources/js/webapp-9.8.7-frontend.min.js": "ot={MS_ACTION:1}",
	} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	so := append([]byte("\x7fELF...código..."), z.Bytes()...)
	so = append(so, []byte("...mais código PK\x05\x06 falso...")...)
	p := filepath.Join(t.TempDir(), "webapp.so")
	os.WriteFile(p, so, 0o644)

	fe, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	js, err := fe.FrontendJS()
	if fe.Version != "9.8.7" || js != "ot={MS_ACTION:1}" || err != nil {
		t.Fatalf("versão %q js %q err %v", fe.Version, js, err)
	}
	os.WriteFile(p, []byte("\x7fELF sem zip"), 0o644)
	if _, err := Open(p); err == nil {
		t.Fatal("aceitou .so sem ZIP")
	}
}

// Com WEBAPP_SO apontando para o webapp.so instalado, confere o arquivo real.
func TestOpenWebappReal(t *testing.T) {
	so := os.Getenv("WEBAPP_SO")
	if so == "" {
		t.Skip("WEBAPP_SO não definido")
	}
	fe, err := Open(so)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fe.ReadFile("index.html"); err != nil || fe.Version == "" {
		t.Fatalf("versão %q: %v", fe.Version, err)
	}
	t.Logf("front-end %s", fe.Version)
}
