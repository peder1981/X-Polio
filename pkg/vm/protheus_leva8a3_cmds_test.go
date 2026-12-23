package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lista os registros de uma tabela aberta no alias informado.
const l8a3Lista = `
Static Function ListaT(cAlias, aCampos)
    Local cS := "", nI
    (cAlias)->(DbGoTop())
    While !(cAlias)->(Eof())
        For nI := 1 To Len(aCampos)
            cS += AllTrim(cValToChar((cAlias)->(FieldGet(FieldPos(aCampos[nI]))))) + IIf(nI < Len(aCampos), ",", "")
        Next
        cS += " "
        (cAlias)->(DbSkip())
    EndDo
Return AllTrim(cS)
`

func TestLeva8a3SortTo(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    SORT TO ZZS ON ZA_QTD /D
    DbUseArea(.T., "TOPCONN", "ZZS", "ZZS", .F., .F.)
    ConOut(ListaT("ZZS", {"ZA_COD", "ZA_QTD"}))
    DbCloseArea()
    DbSelectArea("ZZA")
    SORT TO ZZS2 ON ZA_NOME FOR ZA_QTD > 1
    DbUseArea(.T., "TOPCONN", "ZZS2", "ZZS2", .F., .F.)
    ConOut(ListaT("ZZS2", {"ZA_NOME"}))
    DbCloseArea()
    DbSelectArea("ZZA")
    DbGoTo(2)
    SORT TO ZZS3 ON ZZA->ZA_COD /D NEXT 2
    DbUseArea(.T., "TOPCONN", "ZZS3", "ZZS3", .F., .F.)
    ConOut(ListaT("ZZS3", {"ZA_COD"}))
Return
`+l8aPrep+l8a3Lista, "D,4 C,3 B,2 A,1\ndois quatro tres\nC B")
}

func TestLeva8a3Total(t *testing.T) {
	rodaMotores(t, `
User Function T()
    TCSqlExec("CREATE TABLE ZZT (ZT_GRP TEXT, ZT_QTD REAL, ZT_VAL REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZT (ZT_GRP, ZT_QTD, ZT_VAL) VALUES ('A', 1, 10), ('A', 2, 20), ('B', 5, 50), ('C', 1, 1), ('C', 3, 3)")
    DbUseArea(.T., "TOPCONN", "ZZT", "ZZT", .F., .F.)
    TOTAL ON ZT_GRP FIELDS ZT_QTD TO ZZU
    DbUseArea(.T., "TOPCONN", "ZZU", "ZZU", .F., .F.)
    ConOut(ListaT("ZZU", {"ZT_GRP", "ZT_QTD", "ZT_VAL"}))
    DbCloseArea()
    DbSelectArea("ZZT")
    TOTAL ON ZT_GRP FIELDS ZT_QTD, ZT_VAL TO ZZV FOR ZT_QTD > 1
    DbUseArea(.T., "TOPCONN", "ZZV", "ZZV", .F., .F.)
    ConOut(ListaT("ZZV", {"ZT_GRP", "ZT_QTD", "ZT_VAL"}))
Return
`+l8a3Lista, "A,3,10 B,5,50 C,4,1\nA,2,20 B,5,50 C,3,3")
}

func TestLeva8a3UpdateFrom(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    TCSqlExec("CREATE TABLE ZZM (ZA_COD TEXT, ZM_QTD REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZM (ZA_COD, ZM_QTD) VALUES ('B', 10), ('D', 30), ('E', 99)")
    DbUseArea(.T., "TOPCONN", "ZZM", "ZZM", .F., .F.)
    DbSelectArea("ZZA")
    UPDATE FROM ZZM ON ZA_COD REPLACE ZA_QTD WITH ZA_QTD + ZZM->ZM_QTD, ZA_NOME WITH "upd"
    ConOut(Lista())
    INDEX ON ZA_COD TO tmpidx
    UPDATE FROM ZZM ON ZA_COD REPLACE ZA_QTD WITH 0 RANDOM
    ConOut(Lista())
Return
`+l8aPrep, "A1um B12upd C3tres D34upd\nA1um B0upd C3tres D0upd")
}

func TestLeva8a3JoinWith(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    TCSqlExec("CREATE TABLE ZZM (ZA_COD TEXT, ZM_DESC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZM (ZA_COD, ZM_DESC) VALUES ('B', 'bb'), ('D', 'dd'), ('B', 'b2')")
    DbUseArea(.T., "TOPCONN", "ZZM", "ZZM", .F., .F.)
    DbSelectArea("ZZA")
    JOIN WITH ZZM TO ZZJ FIELDS ZA_COD, ZA_QTD, ZZM->ZM_DESC FOR ZA_COD == ZZM->ZA_COD
    DbUseArea(.T., "TOPCONN", "ZZJ", "ZZJ", .F., .F.)
    ConOut(ListaT("ZZJ", {"ZA_COD", "ZA_QTD", "ZM_DESC"}))
    DbCloseArea()
    DbSelectArea("ZZA")
    JOIN WITH ZZM TO ZZK FOR ZA_COD == ZZM->ZA_COD .And. ZA_QTD > 2
    DbUseArea(.T., "TOPCONN", "ZZK", "ZZK", .F., .F.)
    ConOut(cValToChar(FieldPos("ZM_DESC") > 0) + " " + ListaT("ZZK", {"ZA_COD", "ZA_NOME", "ZM_DESC"}))
Return
`+l8aPrep+l8a3Lista, "B,2,bb B,2,b2 D,4,dd\n.T. D,quatro,dd")
}

func TestLeva8a3CopyStructureCreateFrom(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    COPY STRUCTURE TO ZZC FIELDS ZA_COD, ZA_QTD
    DbUseArea(.T., "TOPCONN", "ZZC", "ZZC", .F., .F.)
    ConOut(cValToChar(RecCount()) + " " + cValToChar(FieldPos("ZA_COD") > 0) + cValToChar(FieldPos("ZA_QTD") > 0) + cValToChar(FieldPos("ZA_NOME")))
    DbCloseArea()
    DbSelectArea("ZZA")
    COPY STRUCTURE EXTENDED TO ZZX
    DbUseArea(.T., "TOPCONN", "ZZX", "ZZX", .F., .F.)
    ConOut(ListaT("ZZX", {"FIELD_NAME", "FIELD_TYPE"}))
    DbCloseArea()
    CREATE ZZN FROM ZZX ALIAS NOVA NEW
    ConOut(Alias() + " " + cValToChar(FieldPos("ZA_NOME") > 0) + " " + cValToChar(RecCount()))
    CREATE ZZE
    ConOut(Alias() + " " + cValToChar(FieldPos("FIELD_LEN") > 0))
Return
`+l8aPrep+l8a3Lista, "0 .T..T.0\nZA_COD,C ZA_QTD,N ZA_NOME,C\nNOVA .T. 0\nZZE .T.")
}

func TestLeva8a3ListDisplay(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "lista.txt")
	rodaMotores(t, `
User Function T()
    Prep()
    DbGoTo(2)
    DISPLAY ZA_COD, ZA_NOME
    LIST ZA_COD OFF FOR ZA_QTD > 2
    LIST ZA_COD TO FILE "`+arq+`" NEXT 1
    DbGoTop()
    LIST ZA_COD TO FILE "`+arq+`" NEXT 1
    ? "fim"
Return
`+l8aPrep, "2  B dois \n C \n D \n      1  A \nfim")
	b, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(b)); got != "1  A" {
		t.Fatalf("arquivo TO FILE: %q", got)
	}
}

// SET ALTERNATE TO / SET PRINTER TO gravam a saída de ?/QOut no arquivo
// enquanto ligados; SET CONSOLE OFF tira da tela.
func TestLeva8a3SetAlternatePrinter(t *testing.T) {
	dir := t.TempDir()
	alt, prn := filepath.Join(dir, "saida"), filepath.Join(dir, "rel.prn")
	saida := rodaComBanco(t, `
User Function T()
    Local cArq := "`+prn+`"
    SET ALTERNATE TO "`+alt+`"
    SET ALTERNATE ON
    ? "um"
    SET CONSOLE OFF
    ? "dois"
    SET CONSOLE ON
    SET ALTERNATE OFF
    ? "tres"
    SET ALTERNATE TO
    SET PRINTER TO &cArq
    SET PRINTER ON
    QOut("quatro")
    SET PRINTER OFF
    SET PRINTER TO
    SET PRINTER TO (cArq) ADDITIVE
    SET PRINT ON
    ?? "cinco"
    SET PRINTER TO
    ConOut(cValToChar(Set(_SET_PRINTER)) + Set(_SET_PRINTFILE) + "|")
Return
`)
	// "dois" (SET CONSOLE OFF) não vai para a tela; SET PRINT ON continua
	// ligado depois de SET PRINTER TO (que só fecha o arquivo)
	if saida != "um\ntres\nquatrocinco.T.|" {
		t.Fatalf("saída %q", saida)
	}
	b, err := os.ReadFile(alt + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != "\r\num\r\ndois" {
		t.Fatalf("alternate: %q", got)
	}
	b, err = os.ReadFile(prn)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != "\r\nquatrocinco" {
		t.Fatalf("printer: %q", got)
	}
}

// READ ativa os GETs feitos fora de um diálogo (@ ... GET) e grava de volta o
// que foi digitado; depois deles a lista fica vazia (READ sem GETs não faz nada).
func TestLeva8a3ReadAtivaGets(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "close", Data: dados(s, map[string]string{"cNome": "novo", "nQtd": "7"})}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local cNome := "velho", nQtd := 1
    @ 1, 1 SAY "Nome"
    @ 1, 10 GET cNome
    @ 2, 10 GET nQtd
    READ
    ConOut(AllTrim(cNome) + cValToChar(nQtd))
    READ
    ConOut("fim")
Return
`)
	if out != "novo7\nfim" {
		t.Fatalf("saída %q", out)
	}
	if len(ui.specs) != 1 {
		t.Fatalf("READ abriu %d telas, quero 1", len(ui.specs))
	}
}
