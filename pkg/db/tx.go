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
	mu    sync.Mutex
	tx    *sql.Tx
	recno map[string]*sync.Mutex // locks de R_E_C_N_O_ seguros até o fim da tx
}

var (
	recnoLocksMu sync.Mutex
	recnoLocks   = map[string]*sync.Mutex{}
)

// lockRecno serializa o cálculo do próximo R_E_C_N_O_ da tabela no
// processo: dentro de tx o lock fica até o commit/rollback (a linha
// incluída só fica visível para as outras conexões depois dele).
// ponytail: só no processo — vários processos no mesmo banco ainda podem
// colidir (o índice único do R_E_C_N_O_ recusa e a tx desfaz); e duas tx
// que incluam em tabelas em ordem inversa podem se travar.
func (s *txState) lockRecno(table string) (release func()) {
	recnoLocksMu.Lock()
	l := recnoLocks[strings.ToUpper(table)]
	if l == nil {
		l = &sync.Mutex{}
		recnoLocks[strings.ToUpper(table)] = l
	}
	recnoLocksMu.Unlock()
	s.mu.Lock()
	inTx, held := s.tx != nil, s.recno[strings.ToUpper(table)] != nil
	s.mu.Unlock()
	if held {
		return func() {}
	}
	l.Lock()
	if !inTx {
		return l.Unlock
	}
	s.mu.Lock()
	if s.recno == nil {
		s.recno = map[string]*sync.Mutex{}
	}
	s.recno[strings.ToUpper(table)] = l
	s.mu.Unlock()
	return func() {}
}

var errSemTx = errors.New("nenhuma transação aberta")

// guarded roda uma leitura que pode falhar (tabela de dicionário ausente,
// sintaxe de outro banco) sem estragar a transação: no Postgres um erro
// dentro da tx aborta a tx inteira até o rollback, então a leitura vai
// entre SAVEPOINT e ROLLBACK TO. Nos outros bancos (e fora de tx) roda
// direto.
func (s *txState) guarded(db *sql.DB, pg bool, fn func(sqlRunner) error) error {
	s.mu.Lock()
	tx := s.tx
	s.mu.Unlock()
	if tx == nil || !pg {
		return fn(s.runner(db))
	}
	if _, err := tx.Exec("SAVEPOINT xpolio_leitura"); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_, _ = tx.Exec("ROLLBACK TO SAVEPOINT xpolio_leitura")
		return err
	}
	_, err := tx.Exec("RELEASE SAVEPOINT xpolio_leitura")
	return err
}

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
	held := s.recno
	s.recno = nil
	s.mu.Unlock()
	defer func() {
		for _, l := range held {
			l.Unlock()
		}
	}()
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
	defer e.tx.lockRecno(table)()
	return maxRecnoMaisUm(e.tx.runner(e.db), table)
}

func (e *RemoteSQLEngine) NextRecno(table string) (int64, error) {
	defer e.tx.lockRecno(table)()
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
