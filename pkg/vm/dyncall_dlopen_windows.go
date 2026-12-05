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

import "golang.org/x/sys/windows"

// dynCallDlopen/Sym/Close — variante Windows. purego não implementa
// Dlopen/Dlsym/Dlclose neste SO (seu próprio doc comment recomenda
// golang.org/x/sys/windows.LoadLibrary/GetProcAddress/FreeLibrary) — já
// é dependência indireta existente do projeto (go.mod), promovida aqui a
// direta. purego.RegisterFunc, usado pelo resto de dyncall_native.go, é
// agnóstico de como o endereço do símbolo foi obtido — só esta resolução
// de símbolo muda por SO.
func dynCallDlopen(path string) (uintptr, error) {
	h, err := windows.LoadLibrary(path)
	return uintptr(h), err
}

func dynCallDlsym(handle uintptr, name string) (uintptr, error) {
	return windows.GetProcAddress(windows.Handle(handle), name)
}

func dynCallDlclose(handle uintptr) error {
	return windows.FreeLibrary(windows.Handle(handle))
}
