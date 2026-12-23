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
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/advpl/compiler/pkg/vm"
	"golang.org/x/text/encoding/charmap"
)

var (
	aphBinOnce sync.Once
	aphBinPath string
	aphBinErr  error
)

// aphBin builda o advplc uma vez para os testes de .aph.
func aphBin(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builda o binário; pulado com -short")
	}
	aphBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "aphbin")
		if err != nil {
			aphBinErr = err
			return
		}
		name := "advplc"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		aphBinPath = filepath.Join(dir, name)
		root, _ := filepath.Abs("../..")
		c := exec.Command("go", "build", "-o", aphBinPath, "./cmd/advplc")
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			aphBinErr = &exec.ExitError{Stderr: out}
		}
	})
	if aphBinErr != nil {
		t.Fatalf("go build: %v", aphBinErr)
	}
	return aphBinPath
}

func aphRoda(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	c := exec.Command(aphBin(t), args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	return string(out), err
}

func aphEscreve(t *testing.T, dir, nome, conteudo string) string {
	t.Helper()
	p := filepath.Join(dir, nome)
	if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAPHHtmlPuro(t *testing.T) {
	dir := t.TempDir()
	aphEscreve(t, dir, "pura.aph", "<html>\n<body>ola</body>\n</html>\n")
	out, err := aphRoda(t, dir, "run", "pura.aph")
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if out != "<html>\r\n<body>ola</body>\r\n</html>\r\n" {
		t.Fatalf("saída inesperada: %q", out)
	}
	if o, err := aphRoda(t, dir, "check", "pura.aph"); err != nil {
		t.Fatalf("check: %v\n%s", err, o)
	}
}

func TestAPHLacoFor(t *testing.T) {
	dir := t.TempDir()
	aphEscreve(t, dir, "lista.aph", "<%\nLocal n\n%>\n<ul>\n<% For n := 1 to 3 %>\n<li><%=n%></li>\n<% Next %>\n</ul>\n")
	out, err := aphRoda(t, dir, "run", "lista.aph")
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if out != "\r\n<ul>\r\n<li>1</li>\r\n<li>2</li>\r\n<li>3</li>\r\n</ul>\r\n" {
		t.Fatalf("saída inesperada: %q", out)
	}
}

func TestAPHAspasECP1252(t *testing.T) {
	dir := t.TempDir()
	html := "<a href=\"x\" title='y'>Ação \"nº\" 'ok'</a>\n"
	cp, err := charmap.Windows1252.NewEncoder().String(html)
	if err != nil {
		t.Fatal(err)
	}
	aphEscreve(t, dir, "acento.aph", cp)
	out, err := aphRoda(t, dir, "run", "acento.aph")
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	html = strings.TrimSuffix(html, "\n") + "\r\n" // o Protheus termina toda linha em CRLF
	if out != html {
		t.Fatalf("saída %q, esperado %q", out, html)
	}
}

func TestAPHErroDeSintaxeNaLinhaCerta(t *testing.T) {
	dir := t.TempDir()
	aphEscreve(t, dir, "erro.aph", "<html>\n<p>um</p>\n<% If ( %>\n<p>dois</p>\n</html>\n")
	out, err := aphRoda(t, dir, "check", "erro.aph")
	if err == nil {
		t.Fatalf("esperava falha no check; saída: %s", out)
	}
	if !strings.Contains(out, "erro.aph:3") {
		t.Fatalf("a mensagem devia apontar a linha 3 do .aph: %s", out)
	}
}

// Projeto (diretório): W_ define Private e chama H_; o <%= %> enxerga a Private.
func TestAPHProjetoWebFunctionChamaH(t *testing.T) {
	dir := t.TempDir()
	aphEscreve(t, dir, "ola.aph", "<p><%=cNome%> tem <%=nIdade + 1%> anos</p>\n")
	aphEscreve(t, dir, "main.prw", `Function W_Ola()
	Private cNome := "Ana"
	Private nIdade := 41
	Return H_Ola()
`)
	bc, err := compilaDiretorio(dir, &Options{})
	if err != nil {
		t.Fatalf("compilaDiretorio: %v", err)
	}
	v := vm.NewVM(bc, false)
	if _, err := v.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	r, err := v.RunFunction("W_Ola", nil)
	if err != nil {
		t.Fatalf("W_Ola: %v", err)
	}
	if got := r.String(); got != "<p>Ana tem 42 anos</p>\r\n" {
		t.Fatalf("saída inesperada: %q", got)
	}
	if o, err := aphRoda(t, dir, "check", "ola.aph", "main.prw"); err != nil {
		t.Fatalf("check: %v\n%s", err, o)
	}
}

// deploy: o .aph passa pelo check e vai ao compilador externo; .aph com erro bloqueia.
func TestAPHDeploy(t *testing.T) {
	perfil, prw, saida := preparaDeploy(t, "[compile]\nprogram={fontes}\n", fonteOK)
	dir := filepath.Dir(prw)
	bom := aphEscreve(t, dir, "pagina.aph", "<p><%=Upper('ok')%></p>\n")
	var out bytes.Buffer
	if rc, err := cmdDeploy([]string{bom, "--perfil", perfil}, &out, &out); err != nil || rc != 0 {
		t.Fatalf("rc=%d err=%v out=%s", rc, err, out.String())
	}
	got, err := os.ReadFile(saida)
	if err != nil || !strings.Contains(string(got), bom) {
		t.Fatalf("compilador externo não recebeu o .aph: %v %q", err, got)
	}
	os.Remove(saida)
	ruim := aphEscreve(t, dir, "ruim.aph", "<p>x</p>\n<% If ( %>\n")
	out.Reset()
	if rc, err := cmdDeploy([]string{ruim, "--perfil", perfil}, &out, &out); err == nil || rc == 0 {
		t.Fatalf("esperava bloqueio do deploy; rc=%d out=%s", rc, out.String())
	}
	if _, err := os.Stat(saida); err == nil {
		t.Fatal("o compilador externo foi chamado com .aph inválido")
	}
}

// Casos medidos no Protheus (AppServer 20.3.2.14): cada linha de saída termina
// em CRLF, mesmo sem LF no fim do fonte; linha só de código não gera saída;
// texto antes de <% %> fecha a linha ali; <%= %> não quebra.
func TestAPHSaidaMedidaNoProtheus(t *testing.T) {
	casos := []struct{ src, esperado string }{
		{"texto", "texto\r\n"},
		{"<%= 1 %>", "1\r\n"},
		{"<% x := 1 %> \r\n", ""},
		{"  <% x := 1 %>\r\nB\r\n", "B\r\n"},
		{"<% x := 1 %>A\r\n", "A\r\n"},
		{"A<% x := 1 %>\r\n", "A\r\n\r\n"},
		{"a<% x := 1 %> b\r\n", "a\r\n b\r\n"},
		{" <% x := 1 %> a\r\n", " \r\n a\r\n"},
		{"<%= \"a\" %><%= \"b\" %>\r\n", "ab\r\n"},
		{"a<% x := 1 %><% y := 2 %>b\r\n", "a\r\nb\r\n"},
		{"<%\r\nx := 1\r\n%>\r\nline\r\n", "\r\nline\r\n"},
		{"A<%= 1 %>\r\n<% x := 1 %>\r\nB\r\n", "A1\r\nB\r\n"},
		{"a\r\n   \r\nb\r\n", "a\r\n   \r\nb\r\n"},
		{"<%= 1/3 %>|<%= .T. %>|<%= Nil %>|<%= 0.1+0.2 %>|<%= {1} %>\r\n", "0.33333333|.T.||0.3|\r\n"},
	}
	dir := t.TempDir()
	for i, c := range casos {
		aphEscreve(t, dir, "m.aph", c.src)
		out, err := aphRoda(t, dir, "run", "m.aph")
		if err != nil {
			t.Fatalf("caso %d: %v\n%s", i, err, out)
		}
		if out != c.esperado {
			t.Errorf("caso %d %q: saída %q, esperado %q", i, c.src, out, c.esperado)
		}
	}
}
