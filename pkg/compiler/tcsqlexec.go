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

package compiler

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
)

// TCSqlExec devolve número no Protheus (0 ok, negativo erro) e lógico nos
// fontes AdvPP (`If !TCSqlExec(...)`). O uso decide cada chamada: comparada
// com número ou guardada em variável n* vira __TCSQLEXECN; o resto segue
// lógico. #pragma TCSQLEXEC fixa o modo (pré-processador).

func tcsqlCall(e ast.Expression) *ast.CallExpr {
	if c, ok := e.(*ast.CallExpr); ok && strings.EqualFold(c.Name, "TCSQLEXEC") {
		return c
	}
	return nil
}

func isNumLit(e ast.Expression) bool {
	if u, ok := e.(*ast.UnaryOp); ok && (u.Op == "-" || u.Op == "+") {
		e = u.Operand
	}
	_, ok := e.(*ast.NumberLit)
	return ok
}

// tcsqlCompare marca a chamada comparada com número literal.
func tcsqlCompare(e *ast.BinaryOp) {
	switch e.Op {
	case "<", ">", "<=", ">=", "=", "==", "!=", "<>", "#":
	default:
		return
	}
	if c := tcsqlCall(e.Left); c != nil && isNumLit(e.Right) {
		c.Name = "__TCSQLEXECN"
	}
	if c := tcsqlCall(e.Right); c != nil && isNumLit(e.Left) {
		c.Name = "__TCSQLEXECN"
	}
}

// tcsqlAssign marca a chamada guardada em variável de prefixo n.
func tcsqlAssign(target string, value ast.Expression) {
	if c := tcsqlCall(value); c != nil && target != "" && (target[0] == 'n' || target[0] == 'N') {
		c.Name = "__TCSQLEXECN"
	}
}

func targetName(e ast.Expression) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
