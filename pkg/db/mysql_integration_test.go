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

//go:build integration

package db

import (
	"strings"
	"testing"
)

// TestOpenMySQLIntegration só roda com `go test -tags=integration` contra um
// MySQL real (tests/db/up.sh). Confere também o sql_mode da conexão: sem
// NO_BACKSLASH_ESCAPES a barra invertida abriria brecha de injeção.
func TestOpenMySQLIntegration(t *testing.T) {
	var d itDB
	for _, x := range itDBs() {
		if x.name == "mysql" {
			d = x
		}
	}
	if d.cfg.Password == "" {
		t.Skip("mysql: senha não configurada")
	}
	db, dialect, err := openMySQL(d.cfg)
	if err != nil {
		t.Fatalf("openMySQL: %v", err)
	}
	defer db.Close()
	if dialect.Placeholder(1) != "?" || dialect.Name() != "MYSQL" {
		t.Errorf("dialeto = %s %q", dialect.Name(), dialect.Placeholder(1))
	}
	var mode string
	if err := db.QueryRow("SELECT @@sql_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mode, "NO_BACKSLASH_ESCAPES") {
		t.Errorf("sql_mode = %q, falta NO_BACKSLASH_ESCAPES", mode)
	}
}
