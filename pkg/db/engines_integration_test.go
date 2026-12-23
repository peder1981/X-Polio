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
	"strings"
	"testing"
)

// itDB descreve um banco real de teste (ambiente de tests/db/up.sh).
type itDB struct {
	name, driver string
	cfg          ConnConfig
	// tipos físicos do DDL de teste
	char, num, intT string
}

func itDBs() []itDB {
	return []itDB{
		{name: "postgres", driver: "POSTGRES", char: "VARCHAR(%d)", num: "NUMERIC(12,2)", intT: "INTEGER",
			cfg: ConnConfig{Host: envOr("ADVPP_TEST_PG_HOST", "localhost"), Port: envPortOr("ADVPP_TEST_PG_PORT", 5432),
				Service: envOr("ADVPP_TEST_PG_DB", "postgres"), User: envOr("ADVPP_TEST_PG_USER", "postgres"),
				Password: os.Getenv("ADVPP_TEST_PG_PASSWORD")}},
		{name: "mssql", driver: "MSSQL", char: "VARCHAR(%d)", num: "DECIMAL(12,2)", intT: "INT",
			cfg: ConnConfig{Host: envOr("ADVPP_TEST_MSSQL_HOST", "localhost"), Port: envPortOr("ADVPP_TEST_MSSQL_PORT", 1433),
				Service: envOr("ADVPP_TEST_MSSQL_DB", "master"), User: envOr("ADVPP_TEST_MSSQL_USER", "sa"),
				Password: os.Getenv("ADVPP_TEST_MSSQL_PASSWORD")}},
		{name: "oracle", driver: "ORACLE", char: "VARCHAR2(%d)", num: "NUMBER(12,2)", intT: "NUMBER(10)",
			cfg: ConnConfig{Host: envOr("ADVPP_TEST_ORA_HOST", "localhost"), Port: envPortOr("ADVPP_TEST_ORA_PORT", 1521),
				Service: envOr("ADVPP_TEST_ORA_SERVICE", "FREEPDB1"), User: envOr("ADVPP_TEST_ORA_USER", "system"),
				Password: os.Getenv("ADVPP_TEST_ORA_PASSWORD")}},
		{name: "mysql", driver: "MYSQL", char: "VARCHAR(%d)", num: "DECIMAL(12,2)", intT: "INT",
			cfg: ConnConfig{Host: envOr("ADVPP_TEST_MYSQL_HOST", "localhost"), Port: envPortOr("ADVPP_TEST_MYSQL_PORT", 3306),
				Service: envOr("ADVPP_TEST_MYSQL_DB", "xptest"), User: envOr("ADVPP_TEST_MYSQL_USER", "root"),
				Password: os.Getenv("ADVPP_TEST_MYSQL_PASSWORD")}},
	}
}

// eachIT roda fn em cada banco com senha configurada (sem senha: pula).
func eachIT(t *testing.T, fn func(t *testing.T, d itDB, e *RemoteSQLEngine)) {
	for _, d := range itDBs() {
		d := d
		t.Run(d.name, func(t *testing.T) {
			if d.cfg.Password == "" {
				t.Skipf("%s: senha não configurada", d.name)
			}
			e, err := NewRemoteSQLEngineFrom(d.driver, d.cfg)
			if err != nil {
				t.Fatalf("conexão: %v", err)
			}
			t.Cleanup(func() { e.Close() })
			fn(t, d, e)
		})
	}
}

// TestRemoteSelectAreaAusenteNaTx: abrir área de uma tabela que não existe,
// dentro de transação, deve dar erro sem abortar a transação (no Postgres um
// erro fora de SAVEPOINT derruba a tx inteira: o MVC lê SX2/SX7 opcionais).
func TestRemoteSelectAreaAusenteNaTx(t *testing.T) {
	eachIT(t, func(t *testing.T, d itDB, e *RemoteSQLEngine) {
		_ = e.Exec("DROP TABLE ZZT")
		if err := e.Exec("CREATE TABLE ZZT (ZZT_COD " + d.c(6) + ", D_E_L_E_T_ " + d.c(1) + ", R_E_C_N_O_ " + d.intT + ")"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.Exec("DROP TABLE ZZT") })
		if err := e.BeginTx(); err != nil {
			t.Fatal(err)
		}
		if err := e.SelectArea("ZZNAOEXISTE"); err == nil {
			t.Fatal("área inexistente deveria dar erro")
		}
		if err := e.Exec("INSERT INTO ZZT (ZZT_COD, D_E_L_E_T_, R_E_C_N_O_) VALUES ('A', ' ', 1)"); err != nil {
			t.Fatalf("a transação foi abortada pelo erro da área ausente: %v", err)
		}
		if err := e.CommitTx(); err != nil {
			t.Fatal(err)
		}
		if err := e.SelectArea("ZZT"); err != nil || e.RecCount() != 1 {
			t.Fatalf("depois do commit: err=%v reccount=%d", err, e.RecCount())
		}
	})
}

func (d itDB) c(n int) string { return fmtChar(d.char, n) }

func fmtChar(tpl string, n int) string { return strings.Replace(tpl, "%d", strconv.Itoa(n), 1) }

// TestRemoteQueryRowsDecimalSemZeros: DECIMAL/NUMERIC chega do driver como
// texto com a escala da coluna ("65.00"); o mesmo programa AdvPL tem de ver
// "65" em qualquer banco (como no SQLite e no Oracle), sem perder casas
// significativas ("11.25").
func TestRemoteQueryRowsDecimalSemZeros(t *testing.T) {
	eachIT(t, func(t *testing.T, d itDB, e *RemoteSQLEngine) {
		_ = e.Exec("DROP TABLE ZZD")
		if err := e.Exec("CREATE TABLE ZZD (ZZD_VAL " + d.num + ")"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.Exec("DROP TABLE ZZD") })
		for _, v := range []string{"5.25", "6", "0.50", "-3.10"} {
			if err := e.Exec("INSERT INTO ZZD (ZZD_VAL) VALUES (" + v + ")"); err != nil {
				t.Fatal(err)
			}
		}
		rows, err := e.QueryRows("SELECT SUM(ZZD_VAL) AS S, MAX(ZZD_VAL) AS M, MIN(ZZD_VAL) AS N, COUNT(*) AS C FROM ZZD")
		if err != nil || len(rows) != 1 {
			t.Fatalf("consulta: %v %v", rows, err)
		}
		r := rows[0]
		if r["S"] != "8.65" || r["M"] != "6" || r["N"] != "-3.1" || r["C"] != "4" {
			t.Fatalf("valores = %v, quer S=8.65 M=6 N=-3.1 C=4", r)
		}
	})
}
