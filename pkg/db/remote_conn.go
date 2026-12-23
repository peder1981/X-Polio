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
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

// ConnConfig são os dados de conexão de um banco externo real — nunca
// contém um valor hardcoded: quem chama Open()/DbConnection:New() decide
// de onde vem a senha (GetEnv, cofre, etc).
type ConnConfig struct {
	Host     string
	Port     int
	Service  string // nome do banco (Postgres/MSSQL) ou SID/service name (Oracle)
	User     string
	Password string
}

// Dialect isola a única diferença de SQL entre os drivers remotos: a
// sintaxe de placeholder de parâmetro. Tudo o mais (paginação, locking)
// não existe — RemoteSQLEngine carrega os registros em memória e navega
// em Go, igual ao SQLiteEngine.
type Dialect interface {
	Name() string
	Placeholder(pos int) string
}

type postgresDialect struct{}

func (postgresDialect) Name() string               { return "POSTGRES" }
func (postgresDialect) Placeholder(pos int) string { return fmt.Sprintf("$%d", pos) }

type oracleDialect struct{}

func (oracleDialect) Name() string               { return "ORACLE" }
func (oracleDialect) Placeholder(pos int) string { return fmt.Sprintf(":%d", pos) }

type mssqlDialect struct{}

func (mssqlDialect) Name() string               { return "MSSQL" }
func (mssqlDialect) Placeholder(pos int) string { return fmt.Sprintf("@p%d", pos) }

type mysqlDialect struct{}

func (mysqlDialect) Name() string           { return "MYSQL" }
func (mysqlDialect) Placeholder(int) string { return "?" }

func dialectFor(driver string) (Dialect, bool) {
	switch strings.ToUpper(strings.TrimSpace(driver)) {
	case "POSTGRES", "POSTGRESQL":
		return postgresDialect{}, true
	case "ORACLE":
		return oracleDialect{}, true
	case "MSSQL", "SQLSERVER":
		return mssqlDialect{}, true
	case "MYSQL", "MARIADB":
		return mysqlDialect{}, true
	}
	return nil, false
}

// maxRemoteConns limita quantas conexões remotas (uma por sessão/requisição,
// ver pinPool) o processo mantém abertas. ADVPP_MAX_REMOTE_CONNS sobrescreve.
var maxRemoteConns = envInt("ADVPP_MAX_REMOTE_CONNS", 50)

var (
	remoteSlotsMu sync.Mutex
	remoteSlots   int
)

func acquireRemoteSlot() error {
	remoteSlotsMu.Lock()
	defer remoteSlotsMu.Unlock()
	if remoteSlots >= maxRemoteConns {
		return fmt.Errorf("limite de conexoes remotas atingido (%d)", maxRemoteConns)
	}
	remoteSlots++
	return nil
}

func releaseRemoteSlot() {
	remoteSlotsMu.Lock()
	if remoteSlots > 0 {
		remoteSlots--
	}
	remoteSlotsMu.Unlock()
}

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return def
}

// pinPool prende o *sql.DB a UMA conexão física: SET search_path (e qualquer
// estado de sessão do SGBD) passa a valer para todo comando seguinte deste
// *sql.DB. Sem isto o pool do database/sql espalhava os comandos entre
// conexões diferentes e o search_path ficava só na conexão onde caiu.
// Se o driver repõe uma conexão caída, a nova nasce no search_path padrão
// (public): o erro é "tabela não existe", nunca dado de outra empresa.
func pinPool(sqlDB *sql.DB) {
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)
	sqlDB.SetConnMaxIdleTime(0)
}

// OpenRemote abre uma conexão real de banco externo pelo nome do driver
// declarado em DbConnection:New()/TCLINK ("POSTGRES", "ORACLE", "MSSQL", "MYSQL"),
// presa a uma conexão física (pinPool) e contada no limite do processo —
// quem abre devolve a vaga com releaseRemoteSlot ao fechar (RemoteSQLEngine.Close).
func OpenRemote(driver string, cfg ConnConfig) (*sql.DB, Dialect, error) {
	if err := acquireRemoteSlot(); err != nil {
		return nil, nil, err
	}
	var (
		sqlDB   *sql.DB
		dialect Dialect
		err     error
	)
	switch strings.ToUpper(strings.TrimSpace(driver)) {
	case "POSTGRES", "POSTGRESQL":
		sqlDB, dialect, err = openPostgres(cfg)
	case "ORACLE":
		sqlDB, dialect, err = openOracle(cfg)
	case "MSSQL", "SQLSERVER":
		sqlDB, dialect, err = openMSSQL(cfg)
	case "MYSQL", "MARIADB":
		sqlDB, dialect, err = openMySQL(cfg)
	default:
		err = fmt.Errorf("OpenRemote: driver desconhecido %q (use POSTGRES, ORACLE, MSSQL ou MYSQL)", driver)
	}
	if err != nil {
		releaseRemoteSlot()
		return nil, nil, err
	}
	pinPool(sqlDB)
	return sqlDB, dialect, nil
}
