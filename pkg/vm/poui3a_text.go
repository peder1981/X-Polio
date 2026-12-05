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

// Onda 3a.3 — texto especializado: PoEmail, PoUrl, PoDecimal, PoRichText,
// PoSearch. PoPassword/PoTextarea/PoNumber já existem desde a fase 2.
// PoRichText devolve o HTML cru do editor (sem sanitização — quem exibe
// sanitiza, conforme o plano).

// po3aTextMethod despacha os métodos específicos dos campos de texto.
// Devolve true quando o método foi tratado.
func (v *VM) po3aTextMethod(c *poComp, method string, args []advplrt.Value) (bool, advplrt.Value, error) {
	a := c.app
	switch c.typ {
	case "decimal":
		switch method {
		case "SETDECIMALS":
			a.setProp(c, "decimalsLength", int(advplrt.ToFloat(getArg(args, 0))))
		case "SETMIN":
			a.setProp(c, "min", advplrt.ToFloat(getArg(args, 0)))
		case "SETMAX":
			a.setProp(c, "max", advplrt.ToFloat(getArg(args, 0)))
		default:
			return false, advplrt.Nil, nil
		}
	case "richtext":
		switch method {
		case "SETHEIGHT":
			a.setProp(c, "height", advplrt.ToString(getArg(args, 0)))
		default:
			return false, advplrt.Nil, nil
		}
	case "search":
		switch method {
		case "SETITEMS":
			a.setProp(c, "items", poToJSON(getArg(args, 0)))
		case "SETFILTERKEYS":
			a.setProp(c, "filterKeys", poToJSON(getArg(args, 0)))
		case "ONFILTER":
			c.handlers["filter"] = getArg(args, 0)
		default:
			return false, advplrt.Nil, nil
		}
	default:
		return false, advplrt.Nil, nil
	}
	return true, advplrt.Nil, nil
}

// poRestPrefixURL: URL de upload/download — mesma regra do poFilterURL.
func poRestPrefixURL(x advplrt.Value) string {
	return poFilterURL(x)
}
