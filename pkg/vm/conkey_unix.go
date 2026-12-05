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
	"time"

	"golang.org/x/sys/unix"
)

// conKeyWaitMore espera até wait por dados legíveis no stdin (fd 0) e, se
// houver, lê até 64 bytes de uma vez para v.conKeyPending — o excedente de
// uma sequência de tecla fica pendente para a próxima chamada do ConKey.
// wait < 0 espera indefinidamente; wait == 0 só confirma o que já está
// legível (poll). Funciona em terminal E em pipe — select/poll não exige
// fd interativo.
func (v *VM) conKeyWaitMore(wait time.Duration) conKeyStatus {
	fd := int(os.Stdin.Fd())

	var rfds unix.FdSet
	rfds.Set(fd)
	var tv *unix.Timeval
	if wait >= 0 {
		// NsecToTimeval em vez de montar o Timeval na mão: o tipo de Usec
		// varia entre plataformas (int64 no Linux, int32 no Darwin/BSD).
		tv = func() *unix.Timeval { t := unix.NsecToTimeval(wait.Nanoseconds()); return &t }()
	}
	n, err := unix.Select(fd+1, &rfds, nil, nil, tv)
	if err != nil {
		if err == unix.EINTR {
			return conKeyRetry
		}
		// fd inválido/fechado: trata como "sem dados" em vez de travar.
		return conKeyTimeout
	}
	if n == 0 {
		return conKeyTimeout
	}

	buf := make([]byte, 64)
	nr, err := unix.Read(fd, buf)
	if err != nil {
		if err == unix.EINTR {
			return conKeyRetry
		}
		return conKeyEOF
	}
	if nr == 0 {
		return conKeyEOF
	}
	v.conKeyPending = append(v.conKeyPending, buf[:nr]...)
	return conKeyData
}
