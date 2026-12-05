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

import (
	"database/sql"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"strings"
	"testing"
)

func TestRemoteSlots(t *testing.T) {
	old := maxRemoteConns
	maxRemoteConns = 2
	defer func() { maxRemoteConns = old }()
	if err := acquireRemoteSlot(); err != nil {
		t.Fatal(err)
	}
	if err := acquireRemoteSlot(); err != nil {
		t.Fatal(err)
	}
	err := acquireRemoteSlot()
	if err == nil || !strings.Contains(err.Error(), "limite de conexoes remotas atingido (2)") {
		t.Fatalf("terceira vaga deveria falhar, veio %v", err)
	}
	releaseRemoteSlot()
	if err := acquireRemoteSlot(); err != nil {
		t.Fatalf("vaga liberada deveria ser reaproveitada: %v", err)
	}
	releaseRemoteSlot()
	releaseRemoteSlot()
}

// sql.Open não conecta: dá para conferir a configuração do pool sem servidor.
func TestPinPool(t *testing.T) {
	sqlDB, err := sql.Open("pgx", "postgres://x@127.0.0.1:1/x")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	pinPool(sqlDB)
	if got := sqlDB.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections = %d, want 1", got)
	}
}

// NUMERIC chega do pgx como texto ("1234567.89"); em coluna numérica o
// valor da área de trabalho tem de ser número (senão AdvPL concatena).
func TestRemoteValueNumericFromText(t *testing.T) {
	v := remoteValue("1234567.89", "NUMERIC")
	n, ok := v.(*advplrt.NumberValue)
	if !ok || n.Val != 1234567.89 {
		t.Fatalf("NUMERIC '1234567.89' virou %#v, want numero 1234567.89", v)
	}
	if _, ok := remoteValue("abc", "TEXT").(*advplrt.StringValue); !ok {
		t.Fatal("TEXT deve continuar texto")
	}
	if _, ok := remoteValue(nil, "NUMERIC").(*advplrt.NilValue); !ok {
		t.Fatal("NULL numerico deve continuar Nil")
	}
}
