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
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerSincronismoNatives registra funções de sincronismo de dados:
// GlbNmLock, GlbNmUnlock.
func (v *VM) registerSincronismoNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// GlbNmLock(cText) -> lLck — realiza o bloqueio de um identificador nomeado
	// Retorna .T. se o bloqueio foi obtido com sucesso, .F. se já está bloqueado.
	natives["GLBNMLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cText := getArg(args, 0)
		lockName := ""
		if str, ok := cText.(*advplrt.StringValue); ok {
			lockName = str.Val
		} else {
			// Convert to string if needed
			lockName = advplrt.ToString(cText)
		}

		v.namedLocksMu.Lock()
		defer v.namedLocksMu.Unlock()

		if v.namedLocks[lockName] {
			// Already locked - return false
			return advplrt.NewBool(false), nil
		}

		// Acquire lock
		v.namedLocks[lockName] = true
		return advplrt.NewBool(true), nil
	}

	// GlbNmUnlock(cText) -> lLck — libera um bloqueio de um identificador nomeado
	// Retorna .T. se o bloqueio foi liberado com sucesso, .F. se não existe ou não pertence ao processo.
	natives["GLBNMUNLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cText := getArg(args, 0)
		lockName := ""
		if str, ok := cText.(*advplrt.StringValue); ok {
			lockName = str.Val
		} else {
			// Convert to string if needed
			lockName = advplrt.ToString(cText)
		}

		v.namedLocksMu.Lock()
		defer v.namedLocksMu.Unlock()

		if !v.namedLocks[lockName] {
			// Lock doesn't exist - can't unlock
			return advplrt.NewBool(false), nil
		}

		// Release the lock
		delete(v.namedLocks, lockName)
		return advplrt.NewBool(true), nil
	}
}
