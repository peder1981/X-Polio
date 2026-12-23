package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GO, SKIP, SEEK, SELECT, APPEND BLANK, COMMIT, UNLOCK, CLOSE... chamam as
// funções do banco (antes viravam texto solto e não faziam nada).
func TestLeva8a2NavegacaoPorComando(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    GO TOP
    ConOut(ZZA->ZA_COD)
    GO BOTTOM
    ConOut(ZZA->ZA_COD)
    GOTO 2
    ConOut(ZZA->ZA_COD)
    GO 3
    ConOut(ZZA->ZA_COD)
    SKIP -1
    ConOut(ZZA->ZA_COD)
    SKIP 2
    ConOut(ZZA->ZA_COD)
    SKIP
    ConOut(cValToChar(Eof()))
    GO TOP
    SKIP 2 ALIAS ZZA
    ConOut(ZZA->ZA_COD)
    GO bott
    ConOut(ZZA->ZA_COD)
Return
`+l8aPrep, "A\nD\nB\nC\nB\nD\n.T.\nC\nD")
}

func TestLeva8a2SeekSelectCloseUnlock(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local cChave := "C"
    Local cArea := "ZZA"
    Prep()
    INDEX ON ZA_COD TO tmpidx
    SEEK "B"
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    SEEK cChave
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    SEEK "Z"
    ConOut(cValToChar(Found()) + cValToChar(Eof()))
    SEEK "BB" SOFTSEEK
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    SEEK "C" LAST
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    SELECT ZZA
    ConOut(Alias())
    SELECT 1
    ConOut(Alias())
    SELE (cArea)
    ConOut("sem erro")
    DbSelectArea("ZZA")
    UNLOCK
    UNLOCK ALL
    COMMIT
    CLOSE ZZA
    ConOut(cValToChar(Used()))
Return
`+l8aPrep, ".T.B\n.T.C\n.F..T.\n.F.C\n.T.C\nZZA\nZZA\nsem erro\n.F.")
}

func TestLeva8a2AppendBlankPackZap(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbCloseArea()
    USE ZZA ALIAS ZZA EXCLUSIVE NEW VIA "TOPCONN"
    ConOut(cValToChar(RecCount()))
    APPEND BLANK
    REPLACE ZA_COD WITH "E"
    COMMIT
    ConOut(cValToChar(RecCount()))
    GO 2
    DELETE
    PACK
    ConOut(cValToChar(RecCount()))
    ZAP
    ConOut(cValToChar(RecCount()))
    CLOSE DATABASES
    ConOut(cValToChar(Used()))
Return
`+l8aPrep, "4\n5\n4\n0\n.F.")
}

// ZZB: filha de ZZA pelo código (sem o C); ZZC: filha pelo recno.
const l8a2PrepRel = `
Static Function PrepRel()
    Prep()
    TCSqlExec("CREATE TABLE ZZB (ZB_COD TEXT, ZB_DESC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZB (ZB_COD, ZB_DESC) VALUES ('A', 'da'), ('B', 'db'), ('D', 'dd')")
    DbUseArea(.T., "TOPCONN", "ZZB", "ZZB", .F., .F.)
    INDEX ON ZB_COD TO idxb
    DbSelectArea("ZZA")
Return
Static Function Filho()
Return ZZB->(Trim(ZB_DESC) + IIf(Eof(), "(eof)", ""))
`

func TestLeva8a2SetRelation(t *testing.T) {
	rodaMotores(t, `
User Function T()
    PrepRel()
    SET RELATION TO ZA_COD INTO ZZB
    GO TOP
    ConOut(ZZA->ZA_COD + Filho())
    SKIP
    ConOut(ZZA->ZA_COD + Filho())
    SKIP
    ConOut(ZZA->ZA_COD + Filho())
    SKIP
    ConOut(ZZA->ZA_COD + Filho())
    SKIP
    ConOut(cValToChar(Eof()) + Filho())
    GO BOTTOM
    ConOut(ZZA->ZA_COD + Filho())
    SET RELATION TO
    GO TOP
    ConOut(ZZA->ZA_COD + Filho())
Return
`+l8aPrep+l8a2PrepRel, "Ada\nBdb\nC(eof)\nDdd\n.T.(eof)\nDdd\nAdd")
}

func TestLeva8a2DbSetRelationEFuncoes(t *testing.T) {
	rodaMotores(t, `
User Function T()
    PrepRel()
    DbSetRelation("ZZB", {|| ZA_COD}, "ZA_COD")
    ConOut(DbRelation(1) + "|" + DbRSelect(1) + "|" + DbRelation(2) + "|" + DbRSelect(2))
    DbGoTop()
    DbSkip()
    ConOut(Filho())
    DbClearRelation()
    ConOut(DbRelation() + "|" + DbRSelect())
    DbSkip()
    ConOut(ZZA->ZA_COD + Filho())
    ZZA->(DbSetRelation("ZZB", {|| ZA_COD}, "ZA_COD"))
    ZZA->(DbGoTo(4))
    ConOut(Filho())
    DbCloseArea()
    DbSelectArea("ZZB")
    ConOut(DbRelation() + "|")
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
    ConOut(DbRelation() + "|")
Return
`+l8aPrep+l8a2PrepRel, "ZA_COD|ZZB||\ndb\n|\nCdb\ndd\n|\n|")
}

func TestLeva8a2RelacaoNumericaEAditiva(t *testing.T) {
	rodaMotores(t, `
User Function T()
    PrepRel()
    TCSqlExec("CREATE TABLE ZZC (ZC_N REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZC (ZC_N) VALUES (10), (20)")
    DbUseArea(.T., "TOPCONN", "ZZC", "ZZC", .F., .F.)
    DbSelectArea("ZZA")
    SET RELATION TO RecNo() INTO ZZC
    SET RELATION TO ZA_COD INTO ZZB ADDITIVE
    GO TOP
    ConOut(cValToChar(ZZC->ZC_N) + Filho())
    SKIP
    ConOut(cValToChar(ZZC->ZC_N) + Filho())
    SKIP
    ConOut(cValToChar(ZZC->(Eof())) + Filho())
    GO 2
    SET RELATION TO ZA_COD INTO ZZB
    SKIP
    ConOut(cValToChar(ZZC->ZC_N) + "|" + DbRelation(2) + "|" + Filho())
Return
`+l8aPrep+l8a2PrepRel, "10da\n20db\n.T.(eof)\n20||(eof)")
}

// TCQUERY sem o TOPCONN.CH: abre a consulta como área, como o header faz.
func TestLeva8a2TcQuery(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local cQry := "SELECT ZA_COD, ZA_QTD FROM ZZA WHERE ZA_QTD > 2 ORDER BY ZA_COD"
    Prep()
    TCQUERY cQry ALIAS "TMPQ" NEW
    ConOut(Alias())
    While !Eof()
        ConOut(TMPQ->ZA_COD)
        DbSkip()
    EndDo
    DbCloseArea()
    TCQUERY "SELECT ZA_COD FROM ZZA WHERE ZA_COD = 'A'" ALIAS TMPR NEW
    ConOut(Alias() + TMPR->ZA_COD)
Return
`+l8aPrep, "TMPQ\nC\nD\nTMPRA")
}

func TestLeva8a2ComandosDeAmbiente(t *testing.T) {
	dir := t.TempDir()
	arq, mem := filepath.Join(dir, "a.txt"), filepath.Join(dir, "m.mem")
	if err := os.WriteFile(arq, []byte("linha1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodaComBanco(t, `
Static Function Dobra(n)
    ConOut("dobra" + cValToChar(n * 2))
Return n * 2
Static Function Soma(a, b)
    ConOut("soma" + cValToChar(a + b))
Return a + b
User Function T()
    Private cV1 := "x", nV2 := 5, cOutra := "y"
    ? "um", "dois"
    ?? "tres"
    ConOut("")
    DO Dobra WITH 4
    DO Soma WITH 1, 2
    TYPE "`+arq+`"
    SAVE TO "`+mem+`" ALL LIKE c*
    cV1 := "mudou"
    CLEAR MEMORY
    ConOut(Type("cV1") + Type("nV2"))
    RESTORE FROM "`+mem+`"
    ConOut(cV1 + Type("nV2") + cOutra)
    CLS
    EJECT
    CLEAR SCREEN
    KEYBOARD "x"
    CLOSE FORMAT
Return
`)
	quero := "\num dois" + "tres\n" + "dobra8\nsoma3\nlinha1\n" + "UU\nxUy"
	// ? começa em linha nova: a saída tem "\num dois" antes do ConOut seguinte
	if !strings.Contains(out, "dobra8") || !strings.Contains(out, "soma3") || !strings.Contains(out, "linha1") ||
		!strings.Contains(out, "um doistres") || !strings.Contains(out, "UU\nxUy") {
		t.Fatalf("obtido %q\nquero (aprox.) %q", out, quero)
	}
}

// Comando que o X-Polio não executa falha com o nome, nunca passa calado.
func TestLeva8a2NaoSuportadoFalhaNaExecucao(t *testing.T) {
	_, _, err := rodaPrg(t, `
User Function T()
    SORT TO "x" ON ZA_COD
    ConOut("não deveria chegar")
Return
`)
	if err == nil || !strings.Contains(err.Error(), "SORT") {
		t.Fatalf("esperava erro de SORT, obtive %v", err)
	}
}
