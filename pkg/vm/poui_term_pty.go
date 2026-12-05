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
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// ptyDisponivel: há pseudo-terminal nesta plataforma.
const ptyDisponivel = true

type ptyProc struct {
	f   *os.File
	cmd *exec.Cmd
}

func (p *ptyProc) Write(b []byte) (int, error) { return p.f.Write(b) }

func (p *ptyProc) Resize(cols, rows uint16) error {
	return pty.Setsize(p.f, &pty.Winsize{Cols: cols, Rows: rows})
}

func (p *ptyProc) Kill() {
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

// abrirPty roda prog SEM shell num pty 80x24. Devolve o processo, a saída e
// a espera pelo fim (código de saída; -1 se morto/sem código).
func abrirPty(prog string, args []string) (poPtyProc, io.Reader, func() int, error) {
	cmd := exec.Command(prog, args...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 80, Rows: 24})
	if err != nil {
		return nil, nil, nil, err
	}
	espera := func() int {
		err := cmd.Wait()
		f.Close()
		if err == nil {
			return 0
		}
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() >= 0 {
			return ee.ExitCode()
		}
		return -1
	}
	return &ptyProc{f: f, cmd: cmd}, f, espera, nil
}
