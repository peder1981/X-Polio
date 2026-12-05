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

// registerTratamentodeemailNatives registra funções de tratamento de email:
// GetMailObj, SetMailObj.
func (v *VM) registerTratamentodeemailNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// GetMailObj(cID) -> oMail
	natives["GETMAILOBJ"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cID := advplrt.ToString(getArg(args, 0))

		v.mailObjectsMu.Lock()
		defer v.mailObjectsMu.Unlock()

		if obj, exists := v.mailObjects[cID]; exists {
			return obj, nil
		}
		return advplrt.Nil, nil
	}

	// SetMailObj(cID, oMailObj) -> Nil
	natives["SETMAILOBJ"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cID := advplrt.ToString(getArg(args, 0))
		oMailObj := getArg(args, 1)

		v.mailObjectsMu.Lock()
		defer v.mailObjectsMu.Unlock()

		if oMailObj == advplrt.Nil {
			// Remove the object if Nil is passed
			delete(v.mailObjects, cID)
		} else {
			// Store the object
			v.mailObjects[cID] = oMailObj
		}
		return advplrt.Nil, nil
	}
}
