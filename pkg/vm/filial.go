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
	"strconv"
	"strings"
)

// resolveFilial computa a filial "efetiva" pra uma tabela: a filial ativa
// da sessão (RpcSetEnv), truncada/espacada conforme o NIVEL configurado em
// X2_FILIAL_COMPART pra essa tabela. Sem engine conectado, sem a tabela de
// config, ou sem linha pro alias -- default NIVEL=6 (mais restritivo,
// falha segura: nunca vaza dado achando que uma tabela e compartilhada
// quando ninguem configurou nada).
func (v *VM) resolveFilial(eng SQLEngine, alias string) string {
	nivel := 6
	if eng != nil {
		// Literal interpolado, nao placeholder: DbapiSQLEngine rejeita args
		// por design e nem todo engine remoto fazia rebind de "?" (achado
		// LXC106/GEBAN — Postgres logava syntax error a cada chamada).
		// Alias e' identificador interno (nome de tabela); ainda assim
		// escapado contra quote duplicado.
		safe := strings.ReplaceAll(strings.ToUpper(alias), "'", "''")
		rows, err := eng.QueryRows("SELECT NIVEL FROM X2_FILIAL_COMPART WHERE TABELA = '" + safe + "'")
		if err == nil && len(rows) > 0 {
			if n, convErr := strconv.Atoi(strings.TrimSpace(rows[0]["NIVEL"])); convErr == nil {
				nivel = n
			}
		}
	}
	return truncarFilial(v.filialAtiva, nivel)
}

// truncarFilial mantem os primeiros nivel caracteres da filial e completa
// o resto com espaco ate 6 -- mesma regra usada pro valor GRAVADO em cada
// linha (ver browse.go, Task 3), por isso uma comparacao de igualdade
// simples (WHERE FILIAL = ?) funciona pra qualquer nivel sem CASE/lógica
// condicional na query.
func truncarFilial(filial string, nivel int) string {
	if nivel < 0 {
		nivel = 0
	}
	if nivel > 6 {
		nivel = 6
	}
	base := filial
	for len(base) < 6 {
		base += " "
	}
	base = base[:6]
	return base[:nivel] + strings.Repeat(" ", 6-nivel)
}
