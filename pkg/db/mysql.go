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
	"net"
	"strconv"

	"github.com/go-sql-driver/mysql" // registra o driver "mysql" em database/sql
)

// mysqlSQLMode é o sql_mode das conexões do X-Polio: os padrões do MySQL 8
// mais NO_BACKSLASH_ESCAPES. O SQL do AdvPL (BeginSql, FWPreparedStatement,
// %Exp%) escapa texto só dobrando a aspa simples, como no Protheus; sem esse
// modo o MySQL trata a barra invertida como escape e um valor terminado em
// "\" abre brecha de injeção.
const mysqlSQLMode = "ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION,NO_BACKSLASH_ESCAPES"

// openMySQL abre uma conexão real com um servidor MySQL (ou MariaDB) via
// go-sql-driver/mysql, puro Go, sem CGO. cfg.Service é o nome do banco.
func openMySQL(cfg ConnConfig) (*sql.DB, Dialect, error) {
	c := mysql.NewConfig()
	c.User = cfg.User
	c.Passwd = cfg.Password
	c.Net = "tcp"
	c.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	c.DBName = cfg.Service
	c.ParseTime = true // DATE/DATETIME chegam como time.Time, como nos outros motores
	c.Params = map[string]string{"sql_mode": "'" + mysqlSQLMode + "'"}
	connector, err := mysql.NewConnector(c)
	if err != nil {
		return nil, nil, err
	}
	db := sql.OpenDB(connector)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("mysql: %w", err)
	}
	return db, mysqlDialect{}, nil
}
