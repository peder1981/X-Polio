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
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"github.com/advpl/compiler/pkg/tools/shared"
)

// identRe validates identifier names (table names, column names, etc)
// to prevent SQL injection. Only allows alphanumeric chars and underscore.
var identRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

type columnInfo struct {
	name    string
	sqlType string
}

// Global table locks (per-table semaphores) to implement RecLock/MsUnlock
// CWE-362: Race Condition prevention
var (
	tableLocksMu sync.Mutex
	tableLocks   = make(map[string]*sync.Mutex)
)

// getTableLock returns or creates a per-table mutex for concurrent record access
func getTableLock(table string) *sync.Mutex {
	tableLocksMu.Lock()
	defer tableLocksMu.Unlock()

	if _, exists := tableLocks[table]; !exists {
		tableLocks[table] = &sync.Mutex{}
	}
	return tableLocks[table]
}

// SQLiteEngine represents a core AdvPP type.
type SQLiteEngine struct {
	db           *sql.DB
	tx           txState   // transação explícita aberta (BeginTx)
	areas        areaState // posição e ordem por área de trabalho
	alias        string
	columns      []columnInfo
	records      []map[string]advplrt.Value
	current      int
	bof          bool // Skip(-n) passou do 1º registro (ponteiro no 1º, Bof()=.T.)
	isLocked     bool         // whether RecLock was called (lock held)
	inserting    bool         // whether Append() was called and not yet committed
	recordsMutex sync.RWMutex // protect concurrent access to records slice
}

// NewSQLiteEngine performs a core operation.
func NewSQLiteEngine(dbPath string) (*SQLiteEngine, error) {
	db, err := shared.OpenSQLite(dbPath)
	if err != nil {
		return nil, err
	}

	return &SQLiteEngine{
		db:      db,
		records: make([]map[string]advplrt.Value, 0),
		current: -1,
	}, nil
}

// loadColumns lê a estrutura física da tabela (nome + tipo declarado de
// cada coluna, na ordem real) — base pra Append (valores em branco
// tipo-apropriados), MsUnlock (UPDATE coluna a coluna) e FieldPos.
func (e *SQLiteEngine) loadColumns() error {
	rows, err := e.tx.runner(e.db).Query(fmt.Sprintf("PRAGMA table_info(%s)", e.alias))
	if err != nil {
		return err
	}
	defer rows.Close()

	e.columns = nil
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		e.columns = append(e.columns, columnInfo{name: strings.ToUpper(name), sqlType: strings.ToUpper(ctype)})
	}
	return rows.Err()
}

func (e *SQLiteEngine) SelectArea(alias string) error { return e.selectArea(alias, false) }

// SelectAreaCached seleciona a área reaproveitando o buffer guardado
// (troca implícita: ALIAS->CAMPO, ALIAS->(expr)), sem reler a tabela.
// ponytail: o buffer não vê gravações de outras conexões até um
// DbSelectArea explícito ou SQL direto nesta conexão.
func (e *SQLiteEngine) SelectAreaCached(alias string) error { return e.selectArea(alias, true) }

func (e *SQLiteEngine) selectArea(alias string, cached bool) error {
	novo := strings.ToUpper(alias)
	// Validate alias to prevent SQL injection (CWE-89, OWASP A03:2021)
	if !identRe.MatchString(novo) {
		return fmt.Errorf("invalid table name: %q", novo)
	}
	e.areas.save(e.alias, e.records, e.current)
	e.recordsMutex.Lock()
	e.areas.keep(e.alias, &areaSnap{e.columns, e.records, e.current, e.isLocked, e.inserting})
	e.alias = novo
	if s := e.areas.take(novo, cached); s != nil {
		e.columns, e.records, e.current, e.isLocked, e.inserting = s.columns, s.records, s.current, s.locked, s.inserting
		e.bof = false
		e.recordsMutex.Unlock()
		return nil
	}
	e.isLocked, e.inserting = false, false
	e.recordsMutex.Unlock()

	if err := e.loadColumns(); err != nil {
		return err
	}

	// Query the table structure
	query := fmt.Sprintf("SELECT * FROM %s LIMIT 0", e.alias)
	rows, err := e.tx.runner(e.db).Query(query)
	if err != nil {
		return fmt.Errorf("table %s not found: %v", e.alias, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return err
	}

	// Load all records
	query = fmt.Sprintf("SELECT * FROM %s", e.alias)
	rows, err = e.tx.runner(e.db).Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()

	e.records = make([]map[string]advplrt.Value, 0)
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return err
		}

		record := make(map[string]advplrt.Value)
		for i, col := range columns {
			record[strings.ToUpper(col)] = convertDBValue(values[i])
		}
		e.records = append(e.records, record)
	}

	sortByKey(e.records, e.areas.customKey(e.alias), -1)
	e.current = e.areas.restore(e.alias, e.records)
	e.bof = false
	return nil
}

func (e *SQLiteEngine) Seek(key string) (bool, error) {
	parts := e.areas.customKey(e.alias)
	if parts == nil {
		parts = sixKey(e.tx.runner(e.db), func(int) string { return "?" }, e.alias, e.areas.orderOf(e.alias))
	}
	if len(parts) > 0 {
		e.recordsMutex.Lock()
		idx, found, _ := seekIndexed(e.records, parts, key)
		e.current = idx
		e.bof = false
		e.recordsMutex.Unlock()
		return found, nil
	}
	if len(e.records) == 0 {
		return false, nil
	}

	// Simple linear search - in real Protheus this would use indexes
	for i, record := range e.records {
		// Check first field as key
		for _, val := range record {
			if fmt.Sprintf("%v", val) == key {
				e.current = i
				e.bof = false
				return true, nil
			}
		}
	}

	return false, nil
}

// Skip moves the record pointer by count records
// Thread-safe via read-write lock (CWE-362)
//
// Bug fixed 2026-08-10 (task-7 escalation, DBEval invocation-proof test):
// clamping e.current to len(e.records)-1 meant EOF() (e.current >=
// len(e.records)) could NEVER become true once the last record was reached —
// Skip(1) on the last record was a silent no-op forever. Any AdvPL loop of
// the canonical form `While !Eof() ... dbSkip() ... EndDo` (and DBEval's own
// internal iteration) would therefore never terminate on its own; it only
// stopped because DBEval carries a 100000-iteration safety cap. Clamping to
// len(e.records) instead lets the cursor reach the true EOF sentinel
// position, matching dBase/Clipper/AdvPL semantics where Skip() past the
// last record moves to a position where Eof() is .T. FieldGet/FieldPut/
// RecLock already guard on `e.current >= len(e.records)`, so this sentinel
// position was always handled safely by every other reader — only Skip()
// prevented reaching it.
func (e *SQLiteEngine) Skip(count int) error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	if len(e.records) == 0 {
		return nil
	}

	if count != 0 {
		e.bof = false
	}
	e.current += count
	if e.current < 0 {
		e.current = 0
		e.bof = true // Skip(-n) além do 1º registro: BOF, o ponteiro fica no 1º
	}
	if e.current > len(e.records) {
		e.current = len(e.records)
	}

	return nil
}

// GoTop moves the record pointer to the first record
// Thread-safe via read-write lock (CWE-362)
func (e *SQLiteEngine) GoTop() error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	e.current = 0
	e.bof = false
	return nil
}

// GoBottom moves the record pointer to the last record
// Thread-safe via read-write lock (CWE-362)
func (e *SQLiteEngine) GoBottom() error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	if len(e.records) > 0 {
		e.current = len(e.records) - 1
		e.bof = false
	}
	return nil
}

// EOF returns true if record pointer is past end of records
// Thread-safe via read-only lock (CWE-362)
func (e *SQLiteEngine) EOF() bool {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()

	return e.current >= len(e.records)
}

// BOF returns true if record pointer is before beginning of records
// Thread-safe via read-only lock (CWE-362)
// DBName: o banco, para o ChangeQuery traduzir o dialeto.
func (e *SQLiteEngine) DBName() string { return "SQLITE" }

func (e *SQLiteEngine) BOF() bool {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()

	return e.current < 0 || e.bof
}

// FieldGet safely retrieves a field value from the current record
// Uses read-write lock for thread-safe concurrent access (CWE-362)
func (e *SQLiteEngine) FieldGet(field string) (advplrt.Value, error) {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()

	if e.current < 0 || e.current >= len(e.records) {
		return advplrt.Nil, nil
	}

	field = strings.ToUpper(field)
	if val, ok := e.records[e.current][field]; ok {
		return val, nil
	}

	return advplrt.Nil, nil
}

// FieldPut safely sets a field value in the current record
// Must be preceded by RecLock() to prevent concurrent modifications (CWE-362)
// Uses read-write lock for thread-safe concurrent access
func (e *SQLiteEngine) FieldPut(field string, val advplrt.Value) error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	if e.current < 0 || e.current >= len(e.records) {
		return fmt.Errorf("no current record")
	}

	field = strings.ToUpper(field)
	e.records[e.current][field] = val
	return nil
}

// RecLock locks the current record in the current work area.
// Implements per-table semaphore to prevent concurrent modifications (CWE-362: Race Condition).
// Returns error if no record is current or already locked.
// TryRecLock é o RecLock sem esperar (SimpleLock): false se outra área
// tem a tabela travada; a área que já tem a trava segue com ela.
func (e *SQLiteEngine) TryRecLock() (bool, error) {
	e.recordsMutex.RLock()
	if e.current < 0 || e.current >= len(e.records) {
		e.recordsMutex.RUnlock()
		return false, nil
	}
	e.recordsMutex.RUnlock()
	if e.isLocked {
		return true, nil
	}
	if !getTableLock(e.alias).TryLock() {
		return false, nil
	}
	e.isLocked = true
	return true, nil
}

func (e *SQLiteEngine) RecLock() error {
	// Validate that we have a current record
	e.recordsMutex.RLock()
	if e.current < 0 || e.current >= len(e.records) {
		e.recordsMutex.RUnlock()
		return fmt.Errorf("RecLock: no current record")
	}
	e.recordsMutex.RUnlock()

	if e.isLocked {
		return fmt.Errorf("RecLock: record already locked")
	}

	// Acquire table-level lock to serialize access to this table
	tableLock := getTableLock(e.alias)
	tableLock.Lock()
	e.isLocked = true
	return nil
}

// MsUnlock releases the record lock and persists changes to the database via UPDATE.
// Completes the DbAppend/RecLock -> FieldPut (via alias->campo) -> MsUnlock cycle.
// Before this fix, it was a no-op: all mutations via FieldPut stayed in memory and were lost.
// Now: atomic UPDATE writes changes to disk; lock is released for other work areas.
// CWE-362: Race Condition prevention via per-table semaphore
func (e *SQLiteEngine) MsUnlock() error {
	if !e.isLocked {
		// Not locked, nothing to unlock
		return nil
	}

	e.recordsMutex.RLock()
	if e.current < 0 || e.current >= len(e.records) {
		e.recordsMutex.RUnlock()
		e.isLocked = false

		// Release table-level lock
		tableLock := getTableLock(e.alias)
		tableLock.Unlock()

		return nil
	}
	record := e.records[e.current]
	e.recordsMutex.RUnlock()

	recno, ok := record["R_E_C_N_O_"]
	if !ok {
		e.isLocked = false

		// Release table-level lock
		tableLock := getTableLock(e.alias)
		tableLock.Unlock()

		return fmt.Errorf("MsUnlock: registro sem R_E_C_N_O_")
	}

	var setClauses []string
	var vals []any
	for _, c := range e.columns {
		if c.name == "R_E_C_N_O_" {
			continue
		}
		setClauses = append(setClauses, c.name+" = ?")
		vals = append(vals, valueToSQL(record[c.name]))
	}
	vals = append(vals, valueToSQL(recno))

	query := fmt.Sprintf("UPDATE %s SET %s WHERE R_E_C_N_O_ = ?", e.alias, strings.Join(setClauses, ", "))
	_, err := e.tx.runner(e.db).Exec(query, vals...)

	// Always release lock, even if UPDATE failed
	e.isLocked = false
	tableLock := getTableLock(e.alias)
	tableLock.Unlock()

	return err
}

// valueToSQL converte um advplrt.Value de volta pro tipo Go que o driver
// SQL espera — inverso de convertDBValue.
func valueToSQL(v advplrt.Value) any {
	if v == nil {
		return nil
	}
	switch v.Type() {
	case "N":
		return v.(*advplrt.NumberValue).Val
	case "C", "M":
		return v.(*advplrt.StringValue).Val
	case "L":
		if v.(*advplrt.BoolValue).Val {
			return 1
		}
		return 0
	case "D":
		// Passa o time.Time nativo pro driver em vez de v.String() (que
		// formata DD/MM/YYYY, sem sentido pra um DATE/TIMESTAMP remoto) —
		// completa o round-trip de convertDBValue's case time.Time (achado
		// #4 da revisão final da branch multidb): sem isso, um valor lido
		// de uma coluna DATE remota e regravado via MsUnlock (FieldPut +
		// MsUnlock) enviaria uma string no formato AdvPL, que Postgres/
		// MSSQL/Oracle podem rejeitar ou interpretar errado.
		return v.(*advplrt.DateValue).Val
	case "U":
		// NilValue -> SQL NULL de verdade, não a string "Nil" que
		// v.String() devolveria. Relevante pro blank de data que
		// RemoteSQLEngine.Append() grava em coluna DATE/TIMESTAMP
		// (advplrt.Nil, ver pkg/db/remote_engine.go) quando ainda não
		// regravado via FieldPut — sem este case, um MsUnlock sem
		// FieldPut prévio no campo mandaria a string "Nil" pro banco.
		return nil
	default:
		return v.String()
	}
}

// Append inserts a blank record (with type-appropriate default values)
// and positions to it — DbAppend() in AdvPL.
// Thread-safe via write lock (CWE-362)
// Before this fix, it was a no-op: RecCount() didn't change.
func (e *SQLiteEngine) Append() error {
	if e.alias == "" || len(e.columns) == 0 {
		return fmt.Errorf("DbAppend: nenhuma área selecionada")
	}

	var cols []string
	var placeholders []string
	var vals []any
	blank := make(map[string]advplrt.Value)
	for _, c := range e.columns {
		if c.name == "R_E_C_N_O_" {
			continue
		}
		var v any
		switch {
		case c.name == "D_E_L_E_T_":
			v = " "
			blank[c.name] = advplrt.NewString(" ")
		case c.name == "R_E_C_D_E_L_":
			v = 0
			blank[c.name] = advplrt.NewNumber(0)
		case strings.Contains(c.sqlType, "INT") || strings.Contains(c.sqlType, "REAL") || strings.Contains(c.sqlType, "NUM"):
			v = 0
			blank[c.name] = advplrt.NewNumber(0)
		default:
			v = ""
			blank[c.name] = advplrt.NewString("")
		}
		cols = append(cols, c.name)
		placeholders = append(placeholders, "?")
		vals = append(vals, v)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", e.alias, strings.Join(cols, ","), strings.Join(placeholders, ","))
	res, err := e.tx.runner(e.db).Exec(query, vals...)
	if err != nil {
		return err
	}
	newRecno, err := res.LastInsertId()
	if err != nil {
		return err
	}
	blank["R_E_C_N_O_"] = advplrt.NewNumber(float64(newRecno))

	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	e.records = append(e.records, blank)
	e.current = len(e.records) - 1
	e.bof = false
	e.inserting = true
	return nil
}

// FieldPos devolve a posição 1-based da coluna física — 0 se não existir.
// Antes desta correção era um stub, sempre devolvia 0.
func (e *SQLiteEngine) FieldPos(field string) int {
	field = strings.ToUpper(field)
	for i, c := range e.columns {
		if c.name == field {
			return i + 1
		}
	}
	return 0
}

// FieldName devolve o nome do campo na posição 1-based ("" fora da faixa).
func (e *SQLiteEngine) FieldName(pos int) string {
	if pos < 1 || pos > len(e.columns) {
		return ""
	}
	return e.columns[pos-1].name
}

// RecCount returns the total number of records in the current work area
// Thread-safe via read-only lock (CWE-362)
func (e *SQLiteEngine) RecCount() int {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()

	return len(e.records)
}

// RecNo returns the current record number (1-based)
// Thread-safe via read-only lock (CWE-362)
func (e *SQLiteEngine) RecNo() int {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()

	return e.current + 1
}

// GoTo posiciona o ponteiro de registro no recno físico informado (1-based).
// Se o recno não existir, o ponteiro permanece e o retorno é nil (a native
// DBGoTo do Protheus também não falha para recno inexistente; o posicionamento
// simplesmente não ocorre). Extensão opcional da DBEngine usada por DBGoTo.
func (e *SQLiteEngine) GoTo(nRec int) error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()

	if nRec < 1 || nRec > len(e.records) {
		return nil
	}
	e.current = nRec - 1
	e.bof = false
	return nil
}

// InInsert devolve .T. se o registro corrente foi criado via Append() e ainda
// não foi persistido (commit). Extensão opcional da DBEngine usada por DBInInsert.
func (e *SQLiteEngine) InInsert() bool {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	return e.inserting
}

// SetInserting ajusta o estado de inserção da área (Append marca, commit limpa).
func (e *SQLiteEngine) SetInserting(b bool) {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	e.inserting = b
}

// QueryRows executa SQL direto e devolve as linhas como mapas coluna→string
// (chaves em maiúsculas) — extensão vm.SQLEngine usada pelo FWMBrowse.
func (e *SQLiteEngine) QueryRows(query string, args ...any) ([]map[string]string, error) {
	rows, err := e.tx.runner(e.db).Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := []map[string]string{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		ptrs := make([]interface{}, len(columns))
		for i := range columns {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		record := map[string]string{}
		for i, col := range columns {
			if values[i] == nil {
				record[strings.ToUpper(col)] = ""
			} else {
				record[strings.ToUpper(col)] = celulaTexto(values[i])
			}
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

// Exec executa um comando SQL (INSERT/UPDATE/DELETE) — extensão vm.SQLEngine.
func (e *SQLiteEngine) Exec(query string, args ...any) error {
	e.areas.dropClean()
	return e.tx.exec(e.db, query, args...)
}

// QueryRowsOrdered executa SQL direto e devolve as colunas NA ORDEM REAL
// retornada pelo SGBD (rows.Columns()) junto com as linhas como mapas
// coluna→string (chaves em maiúsculas) — extensão da vm.SQLEngine usada
// pelas funções DB DBAccess (TCSqlToArr/TCGenQry/TCSqlPlan), que precisam
// preservar a ordem das colunas do SELECT no array de retorno. O QueryRows
// clássico devolve apenas mapas, perdendo a ordem das colunas.
func (e *SQLiteEngine) QueryRowsOrdered(query string, args ...any) ([]string, []map[string]string, error) {
	rows, err := e.tx.runner(e.db).Query(query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	result := []map[string]string{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		ptrs := make([]interface{}, len(columns))
		for i := range columns {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		record := map[string]string{}
		for i, col := range columns {
			if values[i] == nil {
				record[strings.ToUpper(col)] = ""
			} else {
				record[strings.ToUpper(col)] = celulaTexto(values[i])
			}
		}
		result = append(result, record)
	}
	return columns, result, rows.Err()
}

func (e *SQLiteEngine) Close() error {
	if e.db != nil {
		_ = e.tx.end(false) // tx esquecida aberta: desfaz, não confirma
		return e.db.Close()
	}
	return nil
}

// celulaTexto converte uma célula escaneada em texto. REAL sai em notação
// decimal (1048576, não "1.048576e+06" do %v, que o Val() lê
// como 1.048576).
func celulaTexto(v interface{}) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprintf("%v", v)
}

func convertDBValue(value interface{}) advplrt.Value {
	if value == nil {
		return advplrt.Nil
	}

	switch v := value.(type) {
	case int:
		return advplrt.NewNumber(float64(v))
	case int64:
		return advplrt.NewNumber(float64(v))
	case float64:
		return advplrt.NewNumber(v)
	case string:
		return advplrt.NewString(v)
	case bool:
		return advplrt.NewBool(v)
	case []byte:
		return advplrt.NewString(string(v))
	case time.Time:
		// Drivers de rede (pgx, go-mssqldb, go-ora) escaneiam colunas
		// DATE/TIMESTAMP como time.Time — sem este caso, caía no branch
		// default (fmt.Sprintf("%v", v)), produzindo uma string tipo
		// "2026-09-16 00:00:00 +0000 UTC" que corrompe/erra no write-back
		// via MsUnlock (achado #4 da revisão final da branch multidb).
		return advplrt.NewDate(v)
	default:
		return advplrt.NewString(fmt.Sprintf("%v", v))
	}
}

// SetOrder seleciona a ordem do SIX ("1".."9","A".."Z") da área corrente (DbSetOrder).
func (e *SQLiteEngine) SetOrder(ordem string) {
	e.areas.setOrder(e.alias, ordem)
	if parts := e.areas.customKey(e.alias); parts != nil {
		e.recordsMutex.Lock()
		e.current = sortByKey(e.records, parts, e.current)
		e.recordsMutex.Unlock()
	}
}

// SetOrderKey registra a chave da ordem da área corrente fora do SIX
// (índice de tabela temporária, IndRegua); parts nil apaga as da área.
func (e *SQLiteEngine) SetOrderKey(ordem string, parts []string) {
	e.areas.setKey(e.alias, ordem, parts)
}

// OrderKeyParts: partes da chave da ordem corrente registrada por
// SetOrderKey (nil se a ordem é do SIX ou não tem chave conhecida).
func (e *SQLiteEngine) OrderKeyParts() []string { return e.areas.customKey(e.alias) }

// SetBOF marca BOF com o ponteiro no registro corrente (usado pelo filtro de
// navegação da VM ao recuar além do primeiro registro visível).
func (e *SQLiteEngine) SetBOF() {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	e.bof = true
}
