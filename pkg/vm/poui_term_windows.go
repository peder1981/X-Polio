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

//go:build windows

package vm

import (
	"errors"
	"io"
)

// ptyDisponivel: sem pseudo-terminal no Windows nesta versão (ConPTY fica
// para depois); AdvTerminal:New devolve erro claro.
const ptyDisponivel = false

func abrirPty(string, []string) (poPtyProc, io.Reader, func() int, error) {
	return nil, nil, nil, errors.New("AdvTerminal: terminal indisponível no Windows nesta versão")
}
