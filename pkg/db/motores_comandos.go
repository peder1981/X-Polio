package db

import (
	"strconv"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// IsRecLocked informa se a área já tem o registro travado (RecLock), para os
// comandos que gravam (REPLACE, DELETE...) só travarem quando o programa não
// o fez.
func (e *SQLiteEngine) IsRecLocked() bool { return e.isLocked }

// IsRecLocked: ver SQLiteEngine.IsRecLocked.
func (e *RemoteSQLEngine) IsRecLocked() bool { return e.isLocked }

// IsRecLocked: ver SQLiteEngine.IsRecLocked.
func (e *DbapiSQLEngine) IsRecLocked() bool { return e.isLocked }

// goToRecno posiciona no registro cujo R_E_C_N_O_ é nRec entre os
// carregados em memória; false se não existir (o ponteiro não muda).
func goToRecno(records []map[string]advplrt.Value, nRec int) (int, bool) {
	for i, r := range records {
		if n, ok := r["R_E_C_N_O_"].(*advplrt.NumberValue); ok && int(n.Val) == nRec {
			return i, true
		}
	}
	return 0, false
}

// GoTo (DbGoTo) no RemoteSQLEngine: antes o ponteiro não se movia.
func (e *RemoteSQLEngine) GoTo(nRec int) error {
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	if i, ok := goToRecno(e.records, nRec); ok {
		e.current = i
		e.bof = false
	}
	return nil
}

// GoTo (DbGoTo) no DbapiSQLEngine. Com área de trabalho remota o ponteiro é
// do servidor: o movimento é o "goto" da workarea (o mesmo que o Seek usa para
// voltar ao recno achado; não medido contra um DBAccess real).
func (e *DbapiSQLEngine) GoTo(nRec int) error {
	if e.waRemote > 0 {
		if nRec < 1 {
			return nil
		}
		_, err := e.waNav("goto", strconv.Itoa(nRec))
		return err
	}
	e.recordsMutex.Lock()
	defer e.recordsMutex.Unlock()
	if i, ok := goToRecno(e.records, nRec); ok {
		e.current = i
		e.bof = false
	}
	return nil
}
