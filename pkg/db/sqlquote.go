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

package db

import "strings"

// SQLString devolve o literal SQL de um texto: aspa simples dobrada e, se
// backslash for true (servidor em que a barra invertida escapa, como o MySQL
// sem NO_BACKSLASH_ESCAPES), a barra também dobrada — sem isso um valor
// terminado em "\" anula a aspa de fechamento e abre brecha de injeção.
func SQLString(s string, backslash bool) string {
	if backslash {
		s = strings.ReplaceAll(s, `\`, `\\`)
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// BackslashEscaper é implementado pelos motores que sabem se o servidor
// trata "\" como escape dentro de literal. Sem a interface, vale falso.
type BackslashEscaper interface{ BackslashEscapes() bool }
