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
	"os"
	"testing"
)

// TestOpenMSSQLIntegration só roda com `go test -tags=integration` contra
// um SQL Server real (ex.: mcr.microsoft.com/mssql/server no Docker).
func TestOpenMSSQLIntegration(t *testing.T) {
	cfg := ConnConfig{
		Host:     envOr("ADVPP_TEST_MSSQL_HOST", "localhost"),
		Port:     envPortOr("ADVPP_TEST_MSSQL_PORT", 1433),
		Service:  envOr("ADVPP_TEST_MSSQL_DB", "master"),
		User:     envOr("ADVPP_TEST_MSSQL_USER", "sa"),
		Password: os.Getenv("ADVPP_TEST_MSSQL_PASSWORD"),
	}
	db, dialect, err := openMSSQL(cfg)
	if err != nil {
		t.Fatalf("openMSSQL: %v", err)
	}
	defer db.Close()
	if dialect.Placeholder(1) != "@p1" {
		t.Errorf("placeholder = %q, want @p1", dialect.Placeholder(1))
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
