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

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// appendLocksMu/appendLocks: mutex por tabela DEDICADO à seção crítica de
// Append() (scan de max(R_E_C_N_O_) -> INSERT -> append em e.records).
//
// Não reutiliza getTableLock (pkg/db/sqlite.go), que RecLock() já usa e
// mantém preso por tempo arbitrário até MsUnlock(). getTableLock é um
// *sync.Mutex simples, não reentrante: se Append() também tentasse
// getTableLock(e.alias) e o script AdvPL chamasse RecLock() numa área e,
// sem dar MsUnlock(), DbAppend()-asse a mesma área na mesma goroutine (ex.:
// "duplicar registro" mantendo o original travado) — padrão plausível e
// também um bug comum de MsUnlock esquecido em AdvPL real — a segunda
// tentativa de Lock() bloquearia pra sempre na mesma goroutine (mutex Go
// não é reentrante), travando o interpretador sem timeout nem erro. Um
// mutex por tabela separado, exclusivo de Append(), serializa
// Append()↔Append() (fecha a race TOCTOU original) sem jamais contender
// com RecLock()↔MsUnlock() na mesma goroutine.
var (
	appendLocksMu sync.Mutex
	appendLocks   = make(map[string]*sync.Mutex)
)

func getAppendLock(table string) *sync.Mutex {
	appendLocksMu.Lock()
	defer appendLocksMu.Unlock()
	if _, exists := appendLocks[table]; !exists {
		appendLocks[table] = &sync.Mutex{}
	}
	return appendLocks[table]
}

// RemoteSQLEngine implementa DBEngine + SQLEngine (por duck typing, igual
// SQLiteEngine) sobre um *sql.DB real (Postgres/Oracle/MSSQL). Mesmo
// modelo do SQLiteEngine: SelectArea carrega TODAS as linhas em memória e
// a navegação (Skip/GoTop/...) opera sobre esse slice, não sobre um cursor
// de banco — RecLock/MsUnlock usam o mesmo mutex por tabela do pacote
// (getTableLock), sem lock real do banco (mesma limitação honesta do
// SQLiteEngine); Append() usa seu PRÓPRIO mutex por tabela (getAppendLock,
// acima) — deliberadamente distinto de getTableLock, ver comentário ali.
//
// Cobertura real de -race (achado #7 da revisão final da branch multidb,
// pra não ficar implícito nem sobre-reivindicado pelos comentários acima,
// que descrevem só a race do Append fechada de propósito): recordsMutex
// protege o slice `records`/`current` nos métodos que já o usam
// explicitamente (Skip/GoTop/GoBottom/EOF/BOF/FieldGet/FieldPut/RecCount/
// RecNo). SelectArea (que reatribui alias/columns/records/current por
// completo) e Seek (que itera e lê `current`) NÃO tomam recordsMutex, e o
// campo isLocked é lido/escrito em RecLock/MsUnlock fora de qualquer
// mutex — exatamente a mesma lacuna que já existe no SQLiteEngine
// (pkg/db/sqlite.go), não uma regressão nova desta engine. Continua
// seguro no uso real (uma AdvPL workarea por goroutine, SelectArea chamado
// antes de qualquer navegação concorrente), mas não é uma garantia
// "-race safe" para o tipo inteiro.
type RemoteSQLEngine struct {
	db           *sql.DB
	tx           txState   // transação explícita aberta (BeginTx)
	areas        areaState // posição e ordem por área de trabalho
	dialect      Dialect
	alias        string
	columns      []columnInfo
	records      []map[string]advplrt.Value
	current      int
	bof          bool // Skip(-n) passou do 1º registro (ponteiro no 1º, Bof()=.T.)
	isLocked     bool
	recordsMutex sync.RWMutex
	driver       string     // origem, para Clone(); vazio = engine montado à mão
	cfg          ConnConfig // idem
	closeOnce    sync.Once
	queryAreas   map[string]*areaSnap // áreas abertas sobre consulta (OpenQueryArea)
	bsOnce       sync.Once
	bsEscapes    bool
}

// DBName: o banco (POSTGRES, ORACLE, MSSQL), para o ChangeQuery.
func (e *RemoteSQLEngine) DBName() string {
	if e.dialect == nil {
		return ""
	}
	return e.dialect.Name()
}

// BackslashEscapes diz se o servidor trata "\\" como escape em literal:
// só o MySQL, e só quando o sql_mode da conexão não tem NO_BACKSLASH_ESCAPES
// (as conexões do X-Polio o ligam — ver mysqlSQLMode). Lido do servidor, uma
// vez; se a leitura falhar, assume que escapa (o lado seguro).
func (e *RemoteSQLEngine) BackslashEscapes() bool {
	if e.dialect == nil || e.dialect.Name() != "MYSQL" {
		return false
	}
	e.bsOnce.Do(func() {
		var mode sql.NullString
		if err := e.tx.runner(e.db).QueryRow("SELECT @@sql_mode").Scan(&mode); err != nil {
			e.bsEscapes = true
			return
		}
		e.bsEscapes = !strings.Contains(strings.ToUpper(mode.String), "NO_BACKSLASH_ESCAPES")
	})
	return e.bsEscapes
}

func NewRemoteSQLEngine(sqlDB *sql.DB, dialect Dialect) *RemoteSQLEngine {
	return &RemoteSQLEngine{db: sqlDB, dialect: dialect, current: -1}
}

// NewRemoteSQLEngineFrom abre a conexão (OpenRemote) e guarda driver+
// configuração, para Clone() abrir outra igual (VMs-filhas: REST, jobs).
func NewRemoteSQLEngineFrom(driver string, cfg ConnConfig) (*RemoteSQLEngine, error) {
	sqlDB, dialect, err := OpenRemote(driver, cfg)
	if err != nil {
		return nil, err
	}
	e := NewRemoteSQLEngine(sqlDB, dialect)
	e.driver, e.cfg = driver, cfg
	return e, nil
}

// Clone abre uma conexão NOVA com a mesma configuração: nasce com o
// search_path padrão do SGBD, nunca herda a empresa selecionada pelo pai.
func (e *RemoteSQLEngine) Clone() (*RemoteSQLEngine, error) {
	if e.driver == "" {
		return nil, fmt.Errorf("RemoteSQLEngine.Clone: engine sem configuração de origem")
	}
	return NewRemoteSQLEngineFrom(e.driver, e.cfg)
}

func (e *RemoteSQLEngine) SelectArea(alias string) error { return e.selectArea(alias, false) }

// SelectAreaCached: como no SQLiteEngine — troca implícita sem reler a
// tabela (cada ALIAS->CAMPO custava duas cargas completas pela rede).
func (e *RemoteSQLEngine) SelectAreaCached(alias string) error { return e.selectArea(alias, true) }

func (e *RemoteSQLEngine) selectArea(alias string, cached bool) error {
	novo := strings.ToUpper(alias)
	if !identRe.MatchString(novo) {
		return fmt.Errorf("invalid table name: %q", novo)
	}
	e.areas.save(e.alias, e.records, e.current)
	e.recordsMutex.Lock()
	e.areas.keep(e.alias, &areaSnap{e.columns, e.records, e.current, e.isLocked, false})
	e.alias = novo
	if s := e.areas.take(novo, cached); s != nil {
		e.columns, e.records, e.current, e.isLocked = s.columns, s.records, s.current, s.locked
		e.bof = false
		e.recordsMutex.Unlock()
		return nil
	}
	if qa := e.queryAreas[novo]; qa != nil {
		e.columns, e.records = qa.columns, qa.records
		e.current = e.areas.restore(novo, e.records)
		e.isLocked, e.bof = false, false
		e.recordsMutex.Unlock()
		return nil
	}
	e.isLocked = false
	e.recordsMutex.Unlock()

	// A sonda da tabela vai entre SAVEPOINTs no Postgres: tabela ausente
	// (SX2/SX7 opcionais do MVC) não pode abortar a transação em curso.
	// ColumnTypes() na mesma *sql.Rows: dá o nome do tipo físico
	// (DatabaseTypeName) que cada driver de rede devolve — varia por
	// SGBD (Postgres costuma devolver INT4/NUMERIC/TIMESTAMP, MSSQL
	// INT/DECIMAL/DATETIME, Oracle NUMBER/DATE) — usado por Append() pra
	// escolher um valor em branco tipo-apropriado (0 pra numérico, ""
	// pra texto), igual o SQLiteEngine já faz com PRAGMA table_info.
	// Best-effort: se o driver não suportar bem, columnInfo.sqlType fica
	// vazio e Append() cai no branch de texto (comportamento anterior).
	cols, colTypes, ctErr, err := e.probeTable(e.alias)
	if err != nil {
		return fmt.Errorf("table %s not found: %v", e.alias, err)
	}

	e.columns = nil
	for i, c := range cols {
		sqlType := ""
		if ctErr == nil && i < len(colTypes) {
			sqlType = strings.ToUpper(colTypes[i].DatabaseTypeName())
		}
		e.columns = append(e.columns, columnInfo{name: strings.ToUpper(c), sqlType: sqlType})
	}

	rows, err := e.tx.runner(e.db).Query(fmt.Sprintf("SELECT * FROM %s", e.alias))
	if err != nil {
		return err
	}
	defer rows.Close()

	e.records = make([]map[string]advplrt.Value, 0)
	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		record := make(map[string]advplrt.Value)
		for i, c := range cols {
			record[strings.ToUpper(c)] = remoteValue(values[i], e.columns[i].sqlType)
		}
		e.records = append(e.records, record)
	}
	sortByKey(e.records, e.areas.customKey(e.alias), -1)
	e.current = e.areas.restore(e.alias, e.records)
	e.bof = false
	return rows.Err()
}

func (e *RemoteSQLEngine) Seek(key string) (bool, error) {
	parts := e.areas.customKey(e.alias)
	_ = e.tx.guarded(e.db, e.isPostgres(), func(r sqlRunner) error {
		if parts != nil {
			return nil
		}
		parts = sixKey(r, e.dialect.Placeholder, e.alias, e.areas.orderOf(e.alias))
		if parts == nil {
			return errSemSIX // desfaz o savepoint: a consulta pode ter falhado
		}
		return nil
	})
	if len(parts) > 0 {
		e.recordsMutex.Lock()
		idx, found, _ := seekIndexed(e.records, parts, key)
		e.current = idx
		e.bof = false
		e.recordsMutex.Unlock()
		return found, nil
	}
	for i, record := range e.records {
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

func (e *RemoteSQLEngine) Skip(count int) error {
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

func (e *RemoteSQLEngine) GoTop() error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	e.current = 0
	e.bof = false
	return nil
}

func (e *RemoteSQLEngine) GoBottom() error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	if len(e.records) > 0 {
		e.current = len(e.records) - 1
		e.bof = false
	}
	return nil
}

func (e *RemoteSQLEngine) EOF() bool {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	return e.current >= len(e.records)
}

func (e *RemoteSQLEngine) BOF() bool {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	return e.current < 0 || e.bof
}

func (e *RemoteSQLEngine) FieldGet(field string) (advplrt.Value, error) {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	if e.current < 0 || e.current >= len(e.records) {
		return advplrt.Nil, nil
	}
	if val, ok := e.records[e.current][strings.ToUpper(field)]; ok {
		return val, nil
	}
	return advplrt.Nil, nil
}

func (e *RemoteSQLEngine) FieldPut(field string, val advplrt.Value) error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	if e.current < 0 || e.current >= len(e.records) {
		return fmt.Errorf("no current record")
	}
	e.records[e.current][strings.ToUpper(field)] = val
	return nil
}

// TryRecLock é o RecLock sem esperar (SimpleLock): false se outra área
// tem a tabela travada; a área que já tem a trava segue com ela.
func (e *RemoteSQLEngine) TryRecLock() (bool, error) {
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

func (e *RemoteSQLEngine) RecLock() error {
	e.recordsMutex.RLock()
	if e.current < 0 || e.current >= len(e.records) {
		e.recordsMutex.RUnlock()
		return fmt.Errorf("RecLock: no current record")
	}
	e.recordsMutex.RUnlock()
	if e.isLocked {
		return fmt.Errorf("RecLock: record already locked")
	}
	getTableLock(e.alias).Lock()
	e.isLocked = true
	return nil
}

func (e *RemoteSQLEngine) MsUnlock() error {
	if !e.isLocked {
		return nil
	}
	defer func() {
		e.isLocked = false
		getTableLock(e.alias).Unlock()
	}()

	e.recordsMutex.RLock()
	if e.current < 0 || e.current >= len(e.records) {
		e.recordsMutex.RUnlock()
		return nil
	}
	record := e.records[e.current]
	e.recordsMutex.RUnlock()

	recno, ok := record["R_E_C_N_O_"]
	if !ok {
		return fmt.Errorf("MsUnlock: registro sem R_E_C_N_O_")
	}

	var setClauses []string
	var vals []any
	pos := 1
	for _, c := range e.columns {
		if c.name == "R_E_C_N_O_" {
			continue
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = %s", c.name, e.dialect.Placeholder(pos)))
		vals = append(vals, valueToSQL(record[c.name]))
		pos++
	}
	vals = append(vals, valueToSQL(recno))
	query := fmt.Sprintf("UPDATE %s SET %s WHERE R_E_C_N_O_ = %s",
		e.alias, strings.Join(setClauses, ", "), e.dialect.Placeholder(pos))
	_, err := e.tx.runner(e.db).Exec(query, vals...)
	return err
}

// Append calcula R_E_C_N_O_ no cliente (max atual + 1) em vez de depender
// de LastInsertId()/RETURNING — ver nota de design da Task 6 do plano.
//
// Sem lock de banco real (mesma limitação honesta do resto do arquivo), o
// cálculo client-side do recno é vulnerável a TOCTOU entre duas chamadas
// concorrentes de Append() na mesma tabela: ambas podem ler o mesmo
// max(R_E_C_N_O_) antes que a primeira termine o INSERT, gerando recno
// duplicado no banco remoto. getAppendLock(e.alias) — mutex por tabela
// DEDICADO a Append, distinto de getTableLock (usado por RecLock/MsUnlock)
// — serializa TODA a seção crítica (scan → INSERT → append em
// e.records), não só o acesso ao slice em memória, para que só uma
// chamada de Append() por tabela esteja em voo por vez. Ver comentário
// junto a getAppendLock sobre por que não é o mesmo mutex de RecLock.
func (e *RemoteSQLEngine) Append() error {
	if e.alias == "" || len(e.columns) == 0 {
		return fmt.Errorf("DbAppend: nenhuma área selecionada")
	}

	appendLock := getAppendLock(e.alias)
	appendLock.Lock()
	defer appendLock.Unlock()

	e.recordsMutex.RLock()
	var maxRecno float64
	for _, r := range e.records {
		if n, ok := r["R_E_C_N_O_"].(*advplrt.NumberValue); ok && n.Val > maxRecno {
			maxRecno = n.Val
		}
	}
	newRecno := maxRecno + 1
	e.recordsMutex.RUnlock()

	// Postgres: o número vem da sequência IDENTITY da tabela, posicionada
	// acima do maior R_E_C_N_O_ gravado. Antes era "máximo em memória + 1"
	// sem avançar a sequência — um INSERT por SQL depois colidia na chave
	// (e um INSERT por SQL antes deixava a cópia em memória desatualizada).
	if e.dialect != nil && e.dialect.Name() == "POSTGRES" {
		var seq sql.NullString
		if err := e.tx.runner(e.db).QueryRow("SELECT pg_get_serial_sequence($1, 'r_e_c_n_o_')", strings.ToLower(e.alias)).Scan(&seq); err == nil && seq.Valid {
			var n int64
			q := fmt.Sprintf("SELECT setval($1, GREATEST(nextval($1), (SELECT COALESCE(MAX(R_E_C_N_O_), 0) FROM %s) + 1))", e.alias)
			if err := e.tx.runner(e.db).QueryRow(q, seq.String).Scan(&n); err == nil {
				newRecno = float64(n)
			}
		}
	}

	var cols []string
	var placeholders []string
	var vals []any
	blank := make(map[string]advplrt.Value)
	pos := 1
	for _, c := range e.columns {
		switch c.name {
		case "R_E_C_N_O_":
			cols = append(cols, c.name)
			placeholders = append(placeholders, e.dialect.Placeholder(pos))
			vals = append(vals, newRecno)
			blank[c.name] = advplrt.NewNumber(newRecno)
			pos++
			continue
		case "D_E_L_E_T_":
			blank[c.name] = advplrt.NewString(" ")
			vals = append(vals, " ")
		default:
			switch {
			case isRemoteNumericSQLType(c.sqlType):
				// Achado #3 da revisão final: sem isso, todo Append()
				// mandava "" (string vazia) pra colunas numéricas — real
				// Postgres/Oracle/MSSQL rejeitam ''  num INT/NUMERIC/etc.
				// Mesmo tratamento do SQLiteEngine.Append (pkg/db/sqlite.go),
				// adaptado pros nomes de tipo que sql.ColumnType.
				// DatabaseTypeName() devolve por driver (ver comentário em
				// SelectArea sobre a variação Postgres/MSSQL/Oracle).
				blank[c.name] = advplrt.NewNumber(0)
				vals = append(vals, 0)
			case isRemoteDateSQLType(c.sqlType):
				// NULL em vez de "" — "" não é um DATE/TIMESTAMP válido em
				// nenhum dos 3 dialetos remotos (ao contrário do SQLite,
				// que aceita qualquer texto numa coluna DATE declarada).
				blank[c.name] = advplrt.Nil
				vals = append(vals, nil)
			default:
				blank[c.name] = advplrt.NewString("")
				vals = append(vals, "")
			}
		}
		cols = append(cols, c.name)
		placeholders = append(placeholders, e.dialect.Placeholder(pos))
		pos++
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", e.alias, strings.Join(cols, ","), strings.Join(placeholders, ","))
	if _, err := e.tx.runner(e.db).Exec(query, vals...); err != nil {
		return err
	}

	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	e.records = append(e.records, blank)
	e.current = len(e.records) - 1
	e.bof = false
	return nil
}

func (e *RemoteSQLEngine) FieldPos(field string) int {
	field = strings.ToUpper(field)
	for i, c := range e.columns {
		if c.name == field {
			return i + 1
		}
	}
	return 0
}

// FieldName devolve o nome do campo na posição 1-based ("" fora da faixa).
func (e *RemoteSQLEngine) FieldName(pos int) string {
	if pos < 1 || pos > len(e.columns) {
		return ""
	}
	return e.columns[pos-1].name
}

func (e *RemoteSQLEngine) RecCount() int {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	return len(e.records)
}

func (e *RemoteSQLEngine) RecNo() int {
	e.recordsMutex.RLock()
	defer e.recordsMutex.RUnlock()
	if e.current < 0 || e.current >= len(e.records) {
		return 0
	}
	if n, ok := e.records[e.current]["R_E_C_N_O_"].(*advplrt.NumberValue); ok {
		return int(n.Val)
	}
	return e.current + 1
}

// pragmaTableInfoRe reconhece "PRAGMA table_info(NOME)" — a única sintaxe
// de introspecção SQLite que browseColumns (pkg/vm/browse.go, FWMBrowse) e
// TCSTRUCT/DBSTRUCT (pkg/vm/dbaccess_native.go) emitem contra o SQLEngine
// ativo, sem saber se é local (SQLite) ou remoto.
var pragmaTableInfoRe = regexp.MustCompile(`(?i)^\s*PRAGMA\s+table_info\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)\s*;?\s*$`)

// QueryRows intercepta PRAGMA table_info(X) e sintetiza a mesma forma que o
// SQLite devolve (colunas NAME/TYPE/NOTNULL/...) usando introspecção
// genérica do database/sql (SELECT ... WHERE 1=0 + ColumnTypes()) — a
// mesma técnica que SelectArea já usa mais acima neste arquivo. Isso faz
// FWMBrowse e TCSTRUCT/DBSTRUCT funcionarem sobre qualquer um dos 3 bancos
// remotos (Postgres/Oracle/MSSQL) sem SQL específico por dialeto: o driver
// Go de cada um já sabe descrever suas próprias colunas.
func (e *RemoteSQLEngine) QueryRows(query string, args ...any) ([]map[string]string, error) {
	if m := pragmaTableInfoRe.FindStringSubmatch(query); m != nil {
		return e.pragmaTableInfo(m[1])
	}
	var out []map[string]string
	err := e.tx.guarded(e.db, e.isPostgres(), func(r sqlRunner) error {
		var err error
		out, err = queryRowsMaps(r, e.rebind(query, len(args)), args...)
		return err
	})
	return out, err
}

// QueryRowsOrdered é o QueryRows com as colunas na ordem do SELECT (TCGenQry
// e áreas abertas sobre consulta dependem dela).
func (e *RemoteSQLEngine) QueryRowsOrdered(query string, args ...any) ([]string, []map[string]string, error) {
	var cols []string
	var out []map[string]string
	err := e.tx.guarded(e.db, e.isPostgres(), func(r sqlRunner) error {
		var err error
		cols, out, err = queryRowsOrdered(r, e.rebind(query, len(args)), args...)
		return err
	})
	return cols, out, err
}

func (e *RemoteSQLEngine) isPostgres() bool {
	return e.dialect != nil && e.dialect.Name() == "POSTGRES"
}

var errSemSIX = fmt.Errorf("SIX sem chave")

func queryRowsMaps(r sqlRunner, query string, args ...any) ([]map[string]string, error) {
	_, out, err := queryRowsOrdered(r, query, args...)
	return out, err
}

// queryRowsOrdered é o queryRowsMaps que também devolve os nomes das colunas
// NA ORDEM do SELECT (o mapa por linha perde a ordem).
func queryRowsOrdered(r sqlRunner, query string, args ...any) ([]string, []map[string]string, error) {
	rows, err := r.Query(query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	colTypes, _ := rows.ColumnTypes()
	upperCols := make([]string, len(cols))
	for i, c := range cols {
		upperCols[i] = strings.ToUpper(c)
	}
	var out []map[string]string
	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		row := make(map[string]string)
		for i, c := range cols {
			// NULL vira "" (igual ao motor SQLite); Value.String() do Nil
			// e' representacao de depuracao ("Nil") e nao pode virar dado.
			if values[i] == nil {
				row[strings.ToUpper(c)] = ""
				continue
			}
			txt := convertDBValue(values[i]).String()
			if i < len(colTypes) && isDecimalSQLType(strings.ToUpper(colTypes[i].DatabaseTypeName())) {
				txt = trimDecimalZeros(txt)
			}
			row[strings.ToUpper(c)] = txt
		}
		out = append(out, row)
	}
	return upperCols, out, rows.Err()
}

// pragmaTableInfo devolve, no formato do PRAGMA table_info(X) do SQLite
// (colunas CID/NAME/TYPE/NOTNULL/DFLT_VALUE/PK), a estrutura física de uma
// tabela remota — obtida via SELECT ... WHERE 1=0 + ColumnTypes(), que
// funciona igual em qualquer driver database/sql (Postgres/Oracle/MSSQL).
func (e *RemoteSQLEngine) pragmaTableInfo(table string) ([]map[string]string, error) {
	table = strings.ToUpper(table)
	if !identRe.MatchString(table) {
		return nil, fmt.Errorf("invalid table name: %q", table)
	}
	cols, colTypes, ctErr, err := e.probeTable(table)
	if err != nil {
		return nil, fmt.Errorf("table %s not found: %v", table, err)
	}
	out := make([]map[string]string, 0, len(cols))
	for i, c := range cols {
		sqlType := ""
		notNull := "0"
		if ctErr == nil && i < len(colTypes) {
			sqlType = strings.ToUpper(colTypes[i].DatabaseTypeName())
			if nullable, ok := colTypes[i].Nullable(); ok && !nullable {
				notNull = "1"
			}
		}
		out = append(out, map[string]string{
			"CID":        strconv.Itoa(i),
			"NAME":       strings.ToUpper(c),
			"TYPE":       sqlType,
			"NOTNULL":    notNull,
			"DFLT_VALUE": "",
			"PK":         "0",
		})
	}
	return out, nil
}

// OpenQueryArea executa a consulta e registra o resultado como uma área de
// trabalho de nome name (SelectArea(name) a abre), sem criar tabela no banco:
// o BeginSql/TCQuery/MPSysOpenQuery do Protheus abre um cursor, e o usuário
// do banco de produção pode nem ter permissão de CREATE TABLE.
func (e *RemoteSQLEngine) OpenQueryArea(name, query string, args ...any) error {
	name = strings.ToUpper(name)
	if !identRe.MatchString(name) {
		return fmt.Errorf("invalid table name: %q", name)
	}
	var snap *areaSnap
	err := e.tx.guarded(e.db, e.isPostgres(), func(r sqlRunner) error {
		rows, err := r.Query(e.rebind(query, len(args)), args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return err
		}
		colTypes, ctErr := rows.ColumnTypes()
		snap = &areaSnap{records: make([]map[string]advplrt.Value, 0)}
		for i, c := range cols {
			sqlType := ""
			if ctErr == nil && i < len(colTypes) {
				sqlType = strings.ToUpper(colTypes[i].DatabaseTypeName())
			}
			snap.columns = append(snap.columns, columnInfo{name: strings.ToUpper(c), sqlType: sqlType})
		}
		for rows.Next() {
			values := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
			for i := range values {
				ptrs[i] = &values[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return err
			}
			rec := make(map[string]advplrt.Value, len(cols))
			for i := range cols {
				rec[snap.columns[i].name] = remoteValue(values[i], snap.columns[i].sqlType)
			}
			snap.records = append(snap.records, rec)
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	e.recordsMutex.Lock()
	if e.queryAreas == nil {
		e.queryAreas = map[string]*areaSnap{}
	}
	e.queryAreas[name] = snap
	e.recordsMutex.Unlock()
	return nil
}

// DropQueryArea esquece a área aberta por OpenQueryArea.
func (e *RemoteSQLEngine) DropQueryArea(name string) {
	name = strings.ToUpper(name)
	e.recordsMutex.Lock()
	delete(e.queryAreas, name)
	e.recordsMutex.Unlock()
}

// probeTable lê nomes e tipos das colunas pela consulta vazia
// (SELECT ... WHERE 1=0). Vai entre SAVEPOINTs no Postgres: tabela ausente
// (SX2/SX7 opcionais do MVC, sonda de PRAGMA) não pode abortar a transação
// em curso.
func (e *RemoteSQLEngine) probeTable(table string) (cols []string, colTypes []*sql.ColumnType, ctErr, err error) {
	err = e.tx.guarded(e.db, e.isPostgres(), func(r sqlRunner) error {
		rows, qerr := r.Query(fmt.Sprintf("SELECT * FROM %s WHERE 1=0", table))
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		if cols, qerr = rows.Columns(); qerr != nil {
			return qerr
		}
		colTypes, ctErr = rows.ColumnTypes()
		return nil
	})
	return
}

func (e *RemoteSQLEngine) Exec(query string, args ...any) error {
	e.areas.dropClean()
	return e.tx.exec(e.db, e.rebind(query, len(args)), args...)
}

// rebind traduz placeholders "?" (estilo SQLite, que o código chamador
// usa por convenção — FWAdapterBaseV2, FwApiManager, resolveFilial) para
// a sintaxe do dialeto remoto ($N Postgres, :N Oracle, @pN MSSQL). Sem
// ele, queries com "?" chegavam literalmente ao driver remoto — Postgres
// respondia "syntax error at end of input" (achado no GEBAN/LXC106:
// resolveFilial gerava SELECT ... WHERE TABELA = ? a cada consulta).
// So' reescreve "?" fora de literais de string (aspas simples, ” como
// escape); "?" dentro de literal ou o operador JSON do Postgres em
// query sem args passam intactos. Com args a mais que placeholders o
// excedente sobra como "?": o erro de bind seguinte e' honesto.
func (e *RemoteSQLEngine) rebind(query string, nargs int) string {
	if nargs == 0 || e.dialect == nil || !strings.ContainsRune(query, '?') {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + nargs*4)
	inStr := false
	pos := 0
	for i := 0; i < len(query); i++ {
		c := query[i]
		if inStr {
			b.WriteByte(c)
			if c == '\'' {
				if i+1 < len(query) && query[i+1] == '\'' {
					b.WriteByte(query[i+1])
					i++
				} else {
					inStr = false
				}
			}
			continue
		}
		if c == '\'' {
			inStr = true
			b.WriteByte(c)
			continue
		}
		if c == '?' && pos < nargs {
			pos++
			b.WriteString(e.dialect.Placeholder(pos))
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// Close fecha a conexão real (*sql.DB) subjacente. Achado #5 da revisão
// final da branch multidb: dbaccessCloseConnLocked (pkg/vm/dbaccess_native.go)
// já tentava fechar via um type assertion `interface{ Close() error }` — sem
// este método, RemoteSQLEngine nunca satisfazia essa interface e a conexão
// vazava (nunca era devolvida ao pool/fechada no SGBD remoto).
// Idempotente; engines abertos por NewRemoteSQLEngineFrom devolvem a vaga
// do limite de conexões (ver OpenRemote).
func (e *RemoteSQLEngine) Close() error {
	var err error
	e.closeOnce.Do(func() {
		if e.db != nil {
			_ = e.tx.end(false) // tx esquecida aberta: desfaz, não confirma
			err = e.db.Close()
		}
		if e.driver != "" {
			releaseRemoteSlot()
		}
	})
	return err
}

// isRemoteNumericSQLType/isRemoteDateSQLType: casamento permissivo por
// substring sobre o nome de tipo devolvido por sql.ColumnType.
// DatabaseTypeName(), que varia por driver — não há um enum estável entre
// Postgres (INT4/INT8/NUMERIC/FLOAT8/...), MSSQL (INT/DECIMAL/FLOAT/...) e
// Oracle (NUMBER/...) para tipos numéricos, e DATE/TIMESTAMP/DATETIME/TIME
// pros de data — deliberadamente permissivo (substring) em vez de
// enumerar exaustivamente cada nome exato de cada driver.
// remoteValue converte o valor escaneado considerando o tipo físico da
// coluna: o pgx entrega NUMERIC/DECIMAL como texto ("1234567.89"); numa
// coluna numérica isso tem de virar número na área de trabalho, senão a
// aritmética AdvPL vira concatenação de texto.
func remoteValue(raw interface{}, sqlType string) advplrt.Value {
	v := convertDBValue(raw)
	if sv, ok := v.(*advplrt.StringValue); ok && isRemoteNumericSQLType(sqlType) {
		if f, err := strconv.ParseFloat(strings.TrimSpace(sv.Val), 64); err == nil {
			return advplrt.NewNumber(f)
		}
	}
	return v
}

// isDecimalSQLType: tipos exatos que os drivers entregam como texto com a
// escala da coluna ("65.00").
func isDecimalSQLType(sqlType string) bool {
	return sqlType == "NUMERIC" || sqlType == "DECIMAL" || sqlType == "MONEY" || sqlType == "SMALLMONEY"
}

// trimDecimalZeros tira os zeros à direita da parte fraccionária ("65.00"
// vira "65", "3.10" vira "3.1"), sem passar por float: não perde precisão.
func trimDecimalZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func isRemoteNumericSQLType(sqlType string) bool {
	if sqlType == "" {
		return false
	}
	for _, substr := range []string{"INT", "REAL", "NUM", "DEC", "FLOAT", "DOUBLE", "MONEY"} {
		if strings.Contains(sqlType, substr) {
			return true
		}
	}
	return false
}

func isRemoteDateSQLType(sqlType string) bool {
	if sqlType == "" {
		return false
	}
	for _, substr := range []string{"DATE", "TIME"} {
		if strings.Contains(sqlType, substr) {
			return true
		}
	}
	return false
}

// SetOrder seleciona a ordem do SIX ("1".."9","A".."Z") da área corrente (DbSetOrder).
func (e *RemoteSQLEngine) SetOrder(ordem string) {
	e.areas.setOrder(e.alias, ordem)
	if parts := e.areas.customKey(e.alias); parts != nil {
		e.recordsMutex.Lock()
		e.current = sortByKey(e.records, parts, e.current)
		e.recordsMutex.Unlock()
	}
}

// SetOrderKey registra a chave da ordem da área corrente fora do SIX
// (índice de tabela temporária, IndRegua); parts nil apaga as da área.
func (e *RemoteSQLEngine) SetOrderKey(ordem string, parts []string) {
	e.areas.setKey(e.alias, ordem, parts)
}

// OrderKeyParts: partes da chave da ordem corrente registrada por
// SetOrderKey (nil se a ordem é do SIX ou não tem chave conhecida).
func (e *RemoteSQLEngine) OrderKeyParts() []string { return e.areas.customKey(e.alias) }

// SetBOF marca BOF com o ponteiro no registro corrente (usado pelo filtro de
// navegação da VM ao recuar além do primeiro registro visível).
func (e *RemoteSQLEngine) SetBOF() {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	e.bof = true
}
