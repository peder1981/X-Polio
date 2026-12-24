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

package vm

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// testdata/mscb: a matriz (matriz.prw) rodou no Protheus com a porta LPT1
// apontada para um FIFO; <modelo>.bin é cada byte que ele mandou à
// impressora e <modelo>.log os retornos e erros de cada chamada.
func TestMSCBGoldenProtheus(t *testing.T) {
	td, _ := filepath.Abs("testdata/mscb")
	raw, err := os.ReadFile(filepath.Join(td, "matriz.prw"))
	if err != nil {
		t.Fatal(err)
	}
	src, _ := charmap.Windows1252.NewDecoder().String(string(raw))
	casos := []struct{ arq, mod, den, tam string }{
		{"ZEBRA", "ZEBRA", "", ""}, {"ZEBRA_d12_t40", "ZEBRA", "12", "40"}, {"S4M", "S4M", "", ""},
		{"ARGOX", "ARGOX", "", ""}, {"ARGOX_d12_t40", "ARGOX", "12", "40"},
		{"ELTRON", "ELTRON", "", ""}, {"ELTRON_d12_t40", "ELTRON", "12", "40"},
		{"INTERMEC", "INTERMEC", "", ""}, {"INTERMEC_d12_t40", "INTERMEC", "12", "40"},
	}
	reErro := regexp.MustCompile(`^E[0-9]{3} `)
	for _, c := range casos {
		t.Run(c.arq, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range []string{"XPTESTE.BMP", "XPTESTE.PCX"} {
				b, _ := os.ReadFile(filepath.Join(td, f))
				os.WriteFile(filepath.Join(dir, f), b, 0o644)
			}
			t.Chdir(dir)
			t.Setenv("XPMOD", c.mod)
			t.Setenv("XPDEN", c.den)
			t.Setenv("XPTAM", c.tam)
			var porta bytes.Buffer
			ant := mscbEnvia
			mscbEnvia = func(p string, b []byte) error {
				if p != "LPT1" {
					t.Errorf("porta %q", p)
				}
				porta.Write(b)
				return nil
			}
			defer func() { mscbEnvia = ant }()
			_, out, err := rodaPrg(t, src)
			if err != nil {
				t.Fatal(err)
			}
			want, _ := os.ReadFile(filepath.Join(td, c.arq+".bin"))
			if got := porta.Bytes(); !bytes.Equal(got, want) {
				t.Errorf("bytes na porta diferem do Protheus:\n%s", diffLinhas(string(want), string(got)))
			}
			wlog, _ := os.ReadFile(filepath.Join(td, c.arq+".log"))
			var exp, obt []string
			for _, l := range strings.Split(strings.TrimRight(string(wlog), "\n"), "\n") {
				if strings.HasPrefix(l, "R001 ") || strings.HasPrefix(l, "R002 ") {
					continue // eco binário do arquivo de imagem; a porta já confere
				}
				if reErro.MatchString(l) {
					l, _ = charmap.Windows1252.NewDecoder().String(l)
				}
				exp = append(exp, strings.TrimRight(l, " "))
			}
			for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
				if strings.HasPrefix(l, "R001 ") || strings.HasPrefix(l, "R002 ") {
					continue
				}
				obt = append(obt, strings.TrimRight(l, " "))
			}
			if strings.Join(exp, "\n") != strings.Join(obt, "\n") {
				t.Errorf("retornos diferem do Protheus:\n%s", diffLinhas(strings.Join(exp, "\n"), strings.Join(obt, "\n")))
			}
		})
	}
}

// diffLinhas: primeiras linhas divergentes (esperado / obtido), com bytes
// não imprimíveis à mostra.
func diffLinhas(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	var out strings.Builder
	n := 0
	for i := 0; i < len(la) || i < len(lb); i++ {
		var x, y string
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if x != y {
			fmt.Fprintf(&out, "linha %d\n  esperado %q\n  obtido   %q\n", i+1, trunca(x), trunca(y))
			if n++; n >= 8 {
				break
			}
		}
	}
	return out.String()
}

func trunca(s string) string {
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}

// Casos de borda medidos: sem MSCBPrinter tudo dá "variable is not an
// object"; sem MSCBBegin o buffer junta tudo e o MSCBEnd envia com ^XZ.
func TestMSCBBordaProtheus(t *testing.T) {
	var porta bytes.Buffer
	ant := mscbEnvia
	mscbEnvia = func(p string, b []byte) error { porta.Write(b); return nil }
	defer func() { mscbEnvia = ant }()
	_, out, err := rodaPrg(t, `
User Function T()
    Local xR, bE := ErrorBlock({|e| Break(e)})
    Begin Sequence
        MSCBSAY(1, 1, "x", "N", "0", "30,30")
    Recover Using oE
        ConOut("1 " + oE:Description)
    End Sequence
    MSCBPRINTER("ZEBRA", "LPT1", , , .T.)
    ConOut("2 " + cValToChar(MSCBCHKSTATUS(.F.)))
    MSCBSAY(1, 1, "x", "N", "0", "30,30")
    MSCBSAYBAR(1, 1, "1", "N", "MB07", 5)
    MSCBBOX(1, 1, 2, 2)
    MSCBLINEH(1, 1, 2)
    MSCBGRAFIC(1, 1, "X")
    xR := MSCBEND()
    ConOut("3 " + StrTran(xR, CHR(13) + CHR(10), "|"))
    ConOut("4 [" + MSCBLOADGRF("NAOEXISTE.GRF") + "]")
    MSCBWRITE("W1")
    MSCBBEGIN(1)
    MSCBBEGIN(2)
    ConOut("5 " + StrTran(MSCBEND(), CHR(13) + CHR(10), "|"))
    ConOut("6 [" + MSCBCLOSEPRINTER() + "]")
    ConOut("7 " + cValToChar(MSCBCHKSTATUS()) + cValToChar(MSCBCHKSTATUS(.T.)))
    Begin Sequence
        MSCBBEGIN("2", "6")
    Recover Using oE
        ConOut("8 " + oE:Description)
    End Sequence
    ErrorBlock(bE)
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	want := "1 variable is not an object \n2 .F.\n" +
		"3 ^FO8,8^A0N,30,30^FH_^FDx^FS|^FO8,8^BY3,2,40^BCN, 40,N,N,N,N^FD1^FS|^FO8,8^GB8,8,3,B^FS|^FO8,8^GB8,0,3,B^FS|^FO8,8^XGX^FS|^XZ|\n" +
		"4 []\n5 W1^XA|^PQ1|^XA|^PQ2|^XZ|\n6 []\n7 .F..T.\n8 argument #0 error, expected N->C,  function str\n"
	if out != want {
		t.Fatalf("saída:\n%q\nesperado:\n%q", out, want)
	}
}

// LPTn/COMn como o Protheus no Linux: o arquivo lptn/comn em minúsculas na
// pasta atual, que precisa existir; host:porta vai por TCP.
func TestMSCBPortaArquivo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Windows LPTn/COMn são os dispositivos")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if err := mscbEnviaPorta("LPT1", []byte("x")); err == nil {
		t.Fatal("sem o arquivo lpt1 deveria falhar como o Protheus")
	}
	os.WriteFile("com2", nil, 0o644)
	if err := mscbEnviaPorta("COM2:9600,n,8,1", []byte("ab")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile("com2"); string(b) != "ab" {
		t.Fatalf("com2 = %q", b)
	}
	if err := mscbEnviaPorta(filepath.Join(dir, "etq.prn"), []byte("zz")); err != nil {
		t.Fatal(err)
	}
	if err := mscbEnviaPorta("FILA", []byte("x")); err == nil || err.Error() != "falha na abertura da porta" {
		t.Fatalf("erro %v", err)
	}
}
