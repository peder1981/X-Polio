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

// TestOpenOracleIntegration só roda com `go test -tags=integration` contra
// um Oracle real (ex.: gvenzl/oracle-free no Docker). Configurar via env
// vars antes de rodar.
func TestOpenOracleIntegration(t *testing.T) {
	cfg := ConnConfig{
		Host:     envOr("ADVPP_TEST_ORA_HOST", "localhost"),
		Port:     envPortOr("ADVPP_TEST_ORA_PORT", 1521),
		Service:  envOr("ADVPP_TEST_ORA_SERVICE", "FREEPDB1"),
		User:     envOr("ADVPP_TEST_ORA_USER", "system"),
		Password: os.Getenv("ADVPP_TEST_ORA_PASSWORD"),
	}
	db, dialect, err := openOracle(cfg)
	if err != nil {
		t.Fatalf("openOracle: %v", err)
	}
	defer db.Close()
	if dialect.Placeholder(1) != ":1" {
		t.Errorf("placeholder = %q, want :1", dialect.Placeholder(1))
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
