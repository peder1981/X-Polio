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
	"strconv"
	"testing"
)

// TestOpenPostgresIntegration só roda com `go test -tags=integration` contra
// um Postgres real (ex.: `docker run -e POSTGRES_PASSWORD=advpp -p 5432:5432 postgres:16`).
// Configurar via env vars antes de rodar.
func TestOpenPostgresIntegration(t *testing.T) {
	cfg := ConnConfig{
		Host:     envOr("ADVPP_TEST_PG_HOST", "localhost"),
		Port:     envPortOr("ADVPP_TEST_PG_PORT", 5432),
		Service:  envOr("ADVPP_TEST_PG_DB", "postgres"),
		User:     envOr("ADVPP_TEST_PG_USER", "postgres"),
		Password: os.Getenv("ADVPP_TEST_PG_PASSWORD"),
	}
	db, dialect, err := openPostgres(cfg)
	if err != nil {
		t.Fatalf("openPostgres: %v", err)
	}
	defer db.Close()
	if dialect.Placeholder(1) != "$1" {
		t.Errorf("placeholder = %q, want $1", dialect.Placeholder(1))
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// envPortOr lê a porta de teste da variável de ambiente (o ambiente de
// tests/db usa portas locais fora das padrão).
func envPortOr(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}
