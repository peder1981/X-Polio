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
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// dbCreateRemote cria a tabela do DbCreate num banco remoto. aStruct é o
// array {nome, tipo, tamanho, decimais} do programa e cols os nomes já
// validados e truncados em 10 posições (mesma ordem). Se a tabela já existe
// não faz nada (o IF NOT EXISTS do SQLite, que os outros bancos não têm).
func (v *VM) dbCreateRemote(eng SQLEngine, tabela string, aStruct *advplrt.ArrayValue, cols []string) error {
	if _, err := eng.QueryRows("SELECT * FROM " + tabela + " WHERE 1=0"); err == nil {
		return nil
	}
	var err error
	for _, memo := range []string{"TEXT", "CLOB"} {
		defs := []string{"R_E_C_N_O_ INTEGER PRIMARY KEY", "D_E_L_E_T_ VARCHAR(1) DEFAULT ' '"}
		for i, f := range aStruct.Elements {
			campo := append([]advplrt.Value{}, arr(f)...)
			campo[0] = advplrt.NewString(cols[i])
			c, e := tmpColumn(campo, memo)
			if e != nil {
				return e
			}
			defs = append(defs, c)
		}
		if err = eng.Exec(fmt.Sprintf("CREATE TABLE %s (%s)", tabela, strings.Join(defs, ", "))); err == nil {
			return nil
		}
	}
	return err
}
