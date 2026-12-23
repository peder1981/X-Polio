package parser

import (
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

func parseStd(t *testing.T, cmd string) ([]ast.Statement, []Aviso) {
	t.Helper()
	toks, err := lexer.Tokenize("User Function T()\n"+cmd+"\nReturn\n", "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	p := NewParser(toks, "t.prw", nil)
	prog, err := p.Parse()
	if err != nil {
		t.Fatalf("%q: %v", cmd, err)
	}
	var corpo []ast.Statement
	for _, f := range prog.Functions {
		for _, st := range f.Body {
			if _, ok := st.(*ast.ReturnStmt); !ok {
				corpo = append(corpo, st)
			}
		}
	}
	return corpo, p.Avisos()
}

func nomeChamada(st ast.Statement) string {
	if es, ok := st.(*ast.ExprStmt); ok {
		switch e := es.Expr.(type) {
		case *ast.CallExpr:
			return e.Name
		case *ast.AreaExpr:
			if c, ok := e.Expr.(*ast.CallExpr); ok {
				return e.Alias + "->" + c.Name
			}
		}
	}
	if as, ok := st.(*ast.AssignStmt); ok {
		if c, ok := as.Value.(*ast.CallExpr); ok {
			return ":=" + c.Name
		}
	}
	return ""
}

// Cada comando do std.ch vira uma única chamada, com o nome esperado.
func TestComandosStdViramChamadas(t *testing.T) {
	casos := []struct{ cmd, nome string }{
		{"GO TOP", "DBGOTOP"}, {"GO BOTTOM", "DBGOBOTTOM"}, {"GO BOTT", "DBGOBOTTOM"},
		{"GO 5", "DBGOTO"}, {"GO nReg", "DBGOTO"}, {"GOTO 2", "DBGOTO"}, {"GOTO TOP", "DBGOTOP"},
		{"SKIP", "DBSKIP"}, {"SKIP 3", "DBSKIP"}, {"SKIP -1", "DBSKIP"},
		{"SKIP 2 ALIAS X", "X->DBSKIP"}, {"SKIP ALIAS (cA)", "->DBSKIP"},
		{`SEEK "A"`, "SEEK_RECORD"}, {`SEEK xFilial("A") + cCod SOFTSEEK`, "SEEK_RECORD"}, {`SEEK cCod LAST`, "SEEK_RECORD"},
		{"FIND abc", "SEEK_RECORD"}, {`FIND "abc"`, "SEEK_RECORD"},
		{"SELECT 1", "DBSELECTAREA"}, {"SELECT ZZA", "DBSELECTAREA"}, {`SELECT "ZZA"`, "DBSELECTAREA"},
		{"SELE (cArea)", "DBSELECTAREA"}, {"SELECT (cArea)", "DBSELECTAREA"},
		{"APPEND BLANK", "DBAPPEND"}, {"PACK", "__DBPACK"}, {"ZAP", "__DBZAP"},
		{"COMMIT", "DBCOMMITALL"}, {"UNLOCK", "DBUNLOCK"}, {"UNLOCK ALL", "DBUNLOCKALL"},
		{"REINDEX", "ORDLISTREBUILD"},
		{"CLOSE", "DBCLOSEAREA"}, {"CLOSE ALL", "DBCLOSEALL"}, {"CLOSE DATABASES", "DBCLOSEALL"},
		{"CLOSE INDEXES", "DBCLEARINDEX"}, {"CLOSE ALTERNATE", "SET_ALTERNATE"},
		{"CLOSE ZZA", "ZZA->DBCLOSEAREA"}, {"CLOSE FORMAT", "CMD_SEM_EFEITO"},
		{`TCQUERY cQry ALIAS "T" NEW`, "DBUSEAREA"}, {"TCQUERY cQry", "DBUSEAREA"},
		{"SET RELATION TO A INTO B", "SET_RELATION"}, {"SET RELATION TO", "SET_RELATION"},
		{"SET RELATION TO A INTO B, C INTO D", "SET_RELATION"}, {"SET RELATION ADDITIVE TO A INTO B", "SET_RELATION"},
		{"SET RELATION TO A INTO B ADDITIVE", "SET_RELATION"},
		{"EJECT", "CMD_SEM_EFEITO"}, {"QUIT", "__QUIT"}, {"CANCEL", "__QUIT"},
		{"CLS", "CMD_SEM_EFEITO"}, {"CLEAR", "CMD_SEM_EFEITO"}, {"CLEAR SCREEN", "CMD_SEM_EFEITO"},
		{"CLEAR GETS", "CMD_SEM_EFEITO"}, {"CLEAR TYPEAHEAD", "CMD_SEM_EFEITO"}, {"CLEAR ALL", "CLEAR_ALL"},
		{"CLEAR MEMORY", "CLEAR_MEMORY"}, {`KEYBOARD "x"`, "CMD_SEM_EFEITO"},
		{"WAIT", "CONIN"}, {`WAIT "m"`, "CONIN"}, {`WAIT "m" TO x`, ":=CONIN"}, {"WAIT TO x", ":=CONIN"},
		{`INPUT "m" TO x`, ":=INPUT_VAR"}, {"INPUT TO x", ":=INPUT_VAR"},
		{"DO Proc", "Proc"}, {"DO Proc WITH 1, x", "Proc"},
		{`RUN "ls"`, "WAITRUN"}, {`TYPE "a.txt"`, "TYPE_FILE"},
		{`SAVE TO "a"`, "SAVE_MEMORY"}, {`SAVE TO a ALL LIKE c*`, "SAVE_MEMORY"}, {`RESTORE FROM "a"`, "RESTORE_MEMORY"},
		{`RESTORE FROM a ADDITIVE`, "RESTORE_MEMORY"},
		{`? "a", b`, "QOUT"}, {`?? "a"`, "QQOUT"}, {"?", "QOUT"},
		{`SORT TO "a" ON X /D`, "__DBSORT"}, {`SORT TO \dados\arq ON A->X /D, Y`, "__DBSORT"},
		{`SORT ON X TO a FOR X > 1 NEXT 3`, "__DBSORT"}, {`TOTAL ON X TO "a"`, "__DBTOTAL"},
		{`TOTAL ON X FIELDS Q, R TO a WHILE .T.`, "__DBTOTAL"},
		{`UPDATE FROM "a" ON X REPLACE Y WITH 1`, "__DBUPDATE"}, {`UPDATE FROM B ON X REPLACE Y WITH B->Y, Z WITH 2 RANDOM`, "__DBUPDATE"},
		{`JOIN WITH B TO "c" FOR .T.`, "__DBJOIN"}, {`JOIN WITH B TO c FIELDS X, B->Y FOR X == B->X`, "__DBJOIN"},
		{`COPY STRUCTURE TO "a"`, "__DBCOPYSTRUCT"}, {`COPY STRU TO a FIELDS X, Y`, "__DBCOPYSTRUCT"},
		{`COPY STRUCTURE EXTENDED TO a`, "__DBCOPYXSTRUCT"}, {`CREATE "a" FROM "b"`, "__DBCREATE"},
		{`CREATE a FROM b ALIAS c NEW`, "__DBCREATE"}, {`CREATE &cArq`, "__DBCREATE"},
		{"DISPLAY", "__DBLIST"}, {"DISPLAY ALL", "__DBLIST"}, {"LIST", "__DBLIST"},
		{"LIST A, B", "__DBLIST"}, {"LIST A OFF TO FILE x FOR A > 1", "__DBLIST"}, {"DISP A TO PRINTER", "__DBLIST"},
		{"READ", "READ_GETS"},
		{"LABEL FORM x", "CMD_NAO_SUPORTADO"}, {"REPORT FORM x", "CMD_NAO_SUPORTADO"},
		// abreviaturas de 4 letras do Clipper nos comandos que já existiam
		{"REPL A WITH 1", "REPLACE_FIELDS"}, {"DELE", "DELETE_RECORD"}, {"DELE FOR A > 1", "DELETE_RECORD"},
		// alvo com mais de 12 tokens antes do WITH também é REPLACE
		{"Replace SX2->&(aStru[nY][1]) With SubStr(Y->&(aStru[nY][1]), 1, 3)", "REPLACE_FIELDS"},
		{"LOCA FOR A > 1", "LOCATE_RECORD"}, {"CONT", "CONTINUE_RECORD"}, {"RECA", "RECALL_RECORD"},
	}
	// a lista NomesComandosStd é exatamente o conjunto de nomes sintetizados
	vistos := map[string]bool{}
	for _, c := range casos {
		vistos[strings.TrimPrefix(c.nome, ":=")] = true
	}
	for _, n := range NomesComandosStd {
		if !vistos[n] {
			t.Errorf("%s consta em NomesComandosStd mas nenhum caso o gera", n)
		}
	}
	for _, c := range casos {
		corpo, avisos := parseStd(t, c.cmd)
		if len(corpo) != 1 {
			t.Errorf("%q gerou %d statements, quero 1", c.cmd, len(corpo))
			continue
		}
		if got := nomeChamada(corpo[0]); got != c.nome {
			t.Errorf("%q gerou %q, quero %q", c.cmd, got, c.nome)
		}
		for _, a := range avisos {
			if strings.Contains(a.Message, "não reconhecido") {
				t.Errorf("%q: %s", c.cmd, a.Message)
			}
		}
	}
}

func textoSolto(st ast.Statement) bool {
	es, ok := st.(*ast.ExprStmt)
	if !ok {
		return false
	}
	switch es.Expr.(type) {
	case *ast.Ident, *ast.NumberLit, *ast.StringLit, *ast.BoolLit, *ast.NilLit:
		return true
	}
	return false
}

// Nenhum comando do std.ch reconhecido pelo parser vira texto solto (o que
// o parser lia como identificadores e números sem efeito): cada forma acima
// gera só chamadas, e as palavras de comando que o parser não entende em
// alguma forma viram aviso do check (nunca ignoradas em silêncio).
func TestNenhumComandoStdViraTextoSolto(t *testing.T) {
	formas := []string{
		"GO TOP", "GOTO BOTTOM", "GO 7", "SKIP", "SKIP 2 ALIAS X", `SEEK "A" SOFTSEEK LAST`, "FIND x",
		"SELECT 2", "SELECT Z", "APPEND BLANK", "PACK", "ZAP", "COMMIT", "UNLOCK ALL", "CLOSE DATABASES", "CLOSE Z",
		"REINDEX", `TCQUERY cQ ALIAS "T" NEW`, "SET RELATION TO A INTO B", "EJECT", "QUIT", "CLEAR ALL", "CLS",
		`WAIT "x" TO y`, `INPUT "x" TO y`, "DO P WITH 1", `RUN "x"`, `TYPE "x"`, `SAVE TO "x"`, `RESTORE FROM "x"`,
		"REPL A WITH 1", "DELE", "LOCA FOR .T.", "CONT", "RECA", "DISPLAY", "LIST", `SORT TO "a" ON X`, `COPY STRUCTURE TO "a"`,
	}
	for _, f := range formas {
		corpo, _ := parseStd(t, f)
		for _, st := range corpo {
			if textoSolto(st) {
				t.Errorf("%q deixou texto solto: %#v", f, st)
			}
		}
	}
	// o que não é comando continua sendo código comum
	for _, f := range []string{"go := 1", "skip := skip + 1", "Seek(cKey)", "x := Select(\"A\")", "select := 1", "commit++", "Close(x)", "oObj:Close()"} {
		corpo, avisos := parseStd(t, "Local go, skip, select, commit\n"+f)
		for _, st := range corpo {
			if n := nomeChamada(st); strings.HasPrefix(n, "DB") || n == "CMD_NAO_SUPORTADO" {
				t.Errorf("%q virou comando %s", f, n)
			}
		}
		for _, a := range avisos {
			if strings.Contains(a.Message, "não reconhecido") || strings.Contains(a.Message, "não é suportado") {
				t.Errorf("%q: %s", f, a.Message)
			}
		}
	}
	// palavra de comando sozinha, numa forma desconhecida: aviso, não silêncio
	_, avisos := parseStd(t, "Local x\nSORT")
	achou := false
	for _, a := range avisos {
		achou = achou || strings.Contains(a.Message, "SORT")
	}
	if !achou {
		t.Errorf("SORT solto devia gerar aviso, avisos: %v", avisos)
	}
}
