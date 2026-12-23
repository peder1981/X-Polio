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

//go:build linux

package main

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Quando o processo do teste morre de repente (timeout do go test, Ctrl+C,
// kill), nenhum defer nem t.Cleanup roda: o filho tem de morrer junto.
// O teste reexecuta o próprio binário como "pai", que sobe um filho e fica
// parado; o pai leva SIGKILL e o filho precisa sumir.
func TestFilhoMorreComOTeste(t *testing.T) {
	if os.Getenv("XP_PAPEL_PAI") == "1" {
		filho := exec.Command("sleep", "120")
		morreComOPai(filho)
		if err := filho.Start(); err != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString(strconv.Itoa(filho.Process.Pid) + "\n")
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	pai := exec.Command(os.Args[0], "-test.run=^TestFilhoMorreComOTeste$")
	pai.Env = append(os.Environ(), "XP_PAPEL_PAI=1")
	out, err := pai.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := pai.Start(); err != nil {
		t.Fatal(err)
	}
	linha, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		pai.Process.Kill()
		t.Fatalf("pai não informou o filho: %v", err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(linha))
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	pai.Process.Kill()
	pai.Wait()
	for i := 0; i < 30; i++ {
		if !processoVivo(pid) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("filho %d continuou vivo depois que o pai morreu", pid)
}

// processoVivo: existe e não é zumbi (zumbi já morreu, só espera o reaper).
func processoVivo(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	s := string(b)
	i := strings.LastIndex(s, ")")
	return i < 0 || i+2 >= len(s) || s[i+2] != 'Z'
}
