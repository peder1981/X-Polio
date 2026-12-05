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

import "github.com/ebitengine/purego"

// dynCallDlopen/Sym/Close abstraem a resolução de símbolos de biblioteca
// dinâmica por SO: purego.Dlopen/Dlsym/Dlclose cobrem Linux/macOS/BSD.
// purego explicitamente NÃO implementa essas três em Windows (ver
// dyncall_dlopen_windows.go) — cada plataforma tem seu próprio arquivo
// com a mesma assinatura, nenhuma lógica de tRunDll depende de qual.
func dynCallDlopen(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func dynCallDlsym(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}

func dynCallDlclose(handle uintptr) error {
	return purego.Dlclose(handle)
}
