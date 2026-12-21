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
	"errors"
	"fmt"
	"strings"
	"sync"
)

// sqlRunner é o que *sql.DB e *sql.Tx têm em comum: com transação aberta
// TODO acesso do engine passa pela tx. Os engines remotos usam uma única
// conexão (SetMaxOpenConns(1)); uma leitura por fora da tx travaria.
type sqlRunner interface {
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

// txState guarda a transação aberta de um engine (uma por engine; o
// aninhamento é contado pela VM).
type txState struct {
	mu sync.Mutex
	tx *sql.Tx
}

var errSemTx = errors.New("nenhuma transação aberta")

func (s *txState) runner(db *sql.DB) sqlRunner {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tx != nil {
		return s.tx
	}
	return db
}

func (s *txState) begin(db *sql.DB) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tx != nil {
		return errors.New("transação já aberta")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	s.tx = tx
	return nil
}

func (s *txState) end(commit bool) error {
	s.mu.Lock()
	tx := s.tx
	s.tx = nil
	s.mu.Unlock()
	if tx == nil {
		return errSemTx
	}
	if commit {
		return tx.Commit()
	}
	return tx.Rollback()
}

// exec roda o comando: dentro da tx direto (um erro deixa a decisão de
// rollback com quem abriu a tx); fora, com o desfazer-em-erro de sempre.
func (s *txState) exec(db *sql.DB, query string, args ...any) error {
	s.mu.Lock()
	tx := s.tx
	s.mu.Unlock()
	if tx != nil {
		_, err := tx.Exec(query, args...)
		return err
	}
	return execDesfazendoEmErro(db, query, args...)
}

func (s *txState) active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tx != nil
}

// BeginTx/CommitTx/RollbackTx/InTx: transação explícita (MVC FWFormCommit,
// TCCommit). EndTx fecha confirmando se ainda houver tx (EndCmtCtl).
func (e *SQLiteEngine) BeginTx() error    { return e.tx.begin(e.db) }
func (e *SQLiteEngine) CommitTx() error   { return e.tx.end(true) }
func (e *SQLiteEngine) RollbackTx() error { e.areas.dropClean(); return e.tx.end(false) }
func (e *SQLiteEngine) InTx() bool        { return e.tx.active() }
func (e *SQLiteEngine) EndTx() error {
	if !e.tx.active() {
		return nil
	}
	return e.tx.end(true)
}

func (e *RemoteSQLEngine) BeginTx() error    { return e.tx.begin(e.db) }
func (e *RemoteSQLEngine) CommitTx() error   { return e.tx.end(true) }
func (e *RemoteSQLEngine) RollbackTx() error { e.areas.dropClean(); return e.tx.end(false) }
func (e *RemoteSQLEngine) InTx() bool        { return e.tx.active() }
func (e *RemoteSQLEngine) EndTx() error {
	if !e.tx.active() {
		return nil
	}
	return e.tx.end(true)
}

// NextRecno devolve o próximo R_E_C_N_O_ da tabela (dentro da tx, se
// houver). SQLite/MSSQL/Oracle: MAX+1 sob o lock de append da tabela;
// Postgres: a sequência IDENTITY, posicionada acima do maior gravado
// (mesma regra do Append).
func (e *SQLiteEngine) NextRecno(table string) (int64, error) {
	return maxRecnoMaisUm(e.tx.runner(e.db), table)
}

func (e *RemoteSQLEngine) NextRecno(table string) (int64, error) {
	r := e.tx.runner(e.db)
	if e.dialect != nil && e.dialect.Name() == "POSTGRES" {
		var seq sql.NullString
		if err := r.QueryRow("SELECT pg_get_serial_sequence($1, 'r_e_c_n_o_')", strings.ToLower(table)).Scan(&seq); err == nil && seq.Valid {
			var n int64
			q := fmt.Sprintf("SELECT setval($1, GREATEST(nextval($1), (SELECT COALESCE(MAX(R_E_C_N_O_), 0) FROM %s) + 1))", table)
			if err := r.QueryRow(q, seq.String).Scan(&n); err == nil {
				return n, nil
			}
		}
	}
	return maxRecnoMaisUm(r, table)
}

func maxRecnoMaisUm(r sqlRunner, table string) (int64, error) {
	if !identRe.MatchString(table) {
		return 0, fmt.Errorf("nome de tabela inválido: %q", table)
	}
	var n sql.NullFloat64
	if err := r.QueryRow(fmt.Sprintf("SELECT MAX(R_E_C_N_O_) FROM %s", table)).Scan(&n); err != nil {
		return 0, err
	}
	return int64(n.Float64) + 1, nil
}
