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

//go:build !windows

package vm

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

func TestParseConKeyKey(t *testing.T) {
	casos := []struct {
		in   []byte
		want string
		n    int
		need bool
	}{
		{[]byte("a"), "a", 1, false},
		{[]byte(" "), " ", 1, false},
		{[]byte("\t"), "\t", 1, false},
		{[]byte("\r"), "\r", 1, false},
		{[]byte{3}, "CTRL+C", 1, false},
		{[]byte("ç"), "ç", 2, false},      // UTF-8 multi-byte completo
		{[]byte{0xc3}, "", 0, true},      // UTF-8 truncado
		{[]byte{0x1b}, "", 0, true},      // ESC sozinho: aguarda sequência
		{[]byte{0x1b, '['}, "", 0, true}, // CSI incompleto
		{[]byte{0x1b, '[', 'A'}, "UP", 3, false},
		{[]byte{0x1b, '[', 'B'}, "DOWN", 3, false},
		{[]byte{0x1b, '[', 'C'}, "RIGHT", 3, false},
		{[]byte{0x1b, '[', 'D'}, "LEFT", 3, false},
		{[]byte{0x1b, 'O', 'A'}, "UP", 3, false},   // SS3 / application mode
		{[]byte{0x1b, 'O', 'D'}, "LEFT", 3, false},
		{[]byte{0x1b, '[', 'H'}, "HOME", 3, false},
		{[]byte{0x1b, '[', 'F'}, "END", 3, false},
		{[]byte{0x1b, '[', '1', '~'}, "HOME", 4, false},
		{[]byte{0x1b, '[', '3', '~'}, "DELETE", 4, false},
		{[]byte{0x1b, '[', '4', '~'}, "END", 4, false},
		{[]byte{0x1b, '[', 'Z'}, "ESC", 1, false}, // CSI desconhecido
		{[]byte{0x1b, 'x'}, "ESC", 1, false},      // ESC + byte solto
		{[]byte{}, "", 0, true},
	}
	for _, c := range casos {
		got, n, need := parseConKeyKey(c.in)
		if got != c.want || n != c.n || need != c.need {
			t.Errorf("parseConKeyKey(%q) = (%q,%d,%v), want (%q,%d,%v)",
				c.in, got, n, need, c.want, c.n, c.need)
		}
	}
}

func TestForceConKeyKey(t *testing.T) {
	if k, n := forceConKeyKey([]byte{0x1b}); k != "ESC" || n != 1 {
		t.Errorf("ESC pendente = (%q,%d)", k, n)
	}
	if k, n := forceConKeyKey([]byte("ab")); k != "a" || n != 1 {
		t.Errorf("force = (%q,%d)", k, n)
	}
}

// TestConKeyPty exercita o ConKey de ponta a ponta num PTY real: raw mode,
// leitura por tecla, setas partidas em vários writes, timeout e restore do
// terminal no fim do Run.
func TestConKeyPty(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skipf("pty indisponível: %v", err)
	}
	defer master.Close()
	defer slave.Close()

	oldStdin := os.Stdin
	os.Stdin = slave
	defer func() { os.Stdin = oldStdin }()

	src := `
User Function Main()
	ConOut("k1=" + ConKey(2000))
	ConOut("k2=" + ConKey(2000))
	ConOut("k3=" + ConKey(200))
	ConOut("k4=" + ConKey())
	ConOut("k5=" + ConKey(100))
	ConOut("fim")
Return
`
	v := NewVM(compilarPrg(t, src), false)
	out := &syncBuf{}
	v.SetOutputWriter(out)

	done := make(chan error, 1)
	go func() {
		_, err := v.Run()
		done <- err
	}()

	// k1: tecla simples. k2: seta para cima (ESC [ A) enviada em pedaços
	// para exercitar o parse de sequência incompleta entre reads.
	master.Write([]byte("a"))
	time.Sleep(50 * time.Millisecond)
	master.Write([]byte{0x1b})
	time.Sleep(20 * time.Millisecond)
	master.Write([]byte{'[', 'A'})
	// k3 não recebe nada -> timeout "" ; k4 bloqueia até escrevermos " ".
	time.Sleep(400 * time.Millisecond)
	master.Write([]byte(" "))
	// k5 expira com 100ms sem tecla -> "".

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("programa não terminou")
	}

	got := out.String()
	for _, want := range []string{"k1=a", "k2=UP", "k3=\n", "k4= \n", "k5=\n", "fim"} {
		if !strings.Contains(got, want) {
			t.Errorf("saída %q não contém %q", got, want)
		}
	}
	// Raw mode restaurado no fim do Run.
	if v.conKeyOld != nil {
		t.Error("conKeyOld não foi limpo — terminal ficou em raw mode")
	}
}

// TestConKeyPoll verifica ConKey(0) sem tecla pendente: devolve "" na hora.
func TestConKeyPoll(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skipf("pty indisponível: %v", err)
	}
	defer master.Close()
	defer slave.Close()

	oldStdin := os.Stdin
	os.Stdin = slave
	defer func() { os.Stdin = oldStdin }()

	v := NewVM(compilarPrg(t, `
User Function Main()
	ConOut("p=" + ConKey(0))
	ConOut("fim")
Return
`), false)
	out := &syncBuf{}
	v.SetOutputWriter(out)
	if _, err := v.Run(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "p=\n") || !strings.Contains(got, "fim") {
		t.Errorf("poll não devolveu \"\": %q", got)
	}
}
