package vm

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
	"github.com/advpl/compiler/pkg/parser"
)

// dialetoTeste: dialeto sem peculiaridades para rodar o RemoteSQLEngine sobre
// um SQLite em arquivo (database/sql de verdade), o motor "remoto" dos testes.
type dialetoTeste struct{}

func (dialetoTeste) Name() string               { return "TESTE" }
func (dialetoTeste) Placeholder(pos int) string { return "?" }

// rodaMotores executa o programa no SQLite local e no motor remoto
// (RemoteSQLEngine sobre database/sql) e exige a mesma saída nos dois.
func rodaMotores(t *testing.T, src, quero string) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) {
		if got := rodaComBanco(t, src); got != quero {
			t.Fatalf("obtido %q\nquero  %q", got, quero)
		}
	})
	t.Run("remoto", func(t *testing.T) {
		sqlDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "r.db"))
		if err != nil {
			t.Fatal(err)
		}
		sqlDB.SetMaxOpenConns(1)
		eng := db.NewRemoteSQLEngine(sqlDB, dialetoTeste{})
		defer eng.Close()
		v := NewVM(compilarPrg(t, src), false)
		v.SetDBEngine(eng)
		var out bytes.Buffer
		v.SetOutputWriter(&out)
		if _, err := v.Run(); err != nil {
			t.Fatalf("erro: %v (saida %q)", err, out.String())
		}
		if got := strings.TrimSpace(out.String()); got != quero {
			t.Fatalf("obtido %q\nquero  %q", got, quero)
		}
	})
}

// prepara: tabela ZZA com 4 registros (A..D) e a área aberta.
const l8aPrep = `
Static Function Prep()
    TCSqlExec("CREATE TABLE ZZA (ZA_COD TEXT, ZA_QTD REAL, ZA_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZA (ZA_COD, ZA_QTD, ZA_NOME) VALUES ('A', 1, 'um'), ('B', 2, 'dois'), ('C', 3, 'tres'), ('D', 4, 'quatro')")
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
Return
Static Function Lista()
    Local cS := ""
    ZZA->(DbGoTop())
    While !ZZA->(Eof())
        cS += Trim(ZZA->ZA_COD) + cValToChar(ZZA->ZA_QTD) + IIf(ZZA->(Deleted()), "*", "") + Trim(ZZA->ZA_NOME) + " "
        ZZA->(DbSkip())
    EndDo
Return Trim(cS)
`

func TestLeva8aReplaceEscopos(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbGoTop()
    REPLACE ZA_QTD WITH 9
    ConOut(Lista())
    DbGoTo(2)
    REPLACE ZA_QTD WITH 20, ZA_NOME WITH "x" NEXT 2
    ConOut(Lista())
    REPLACE ZA_NOME WITH "all" ALL FOR ZA_COD >= "C"
    ConOut(Lista())
    REPLACE ZA_NOME WITH "r1" RECORD 1
    ConOut(Lista())
    DbGoTo(2)
    REPLACE ZA_QTD WITH 0 WHILE ZA_COD < "D"
    ConOut(Lista())
    DbGoTo(3)
    REPLACE ZA_QTD WITH ZA_QTD + 100 REST
    ConOut(Lista())
    REPLACE ZZA->ZA_QTD WITH 5 FOR ZA_COD == "A"
    ConOut(Lista())
    DbCloseArea()
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
    ConOut(Lista())
Return
`+l8aPrep, "A9um B2dois C3tres D4quatro\n"+
		"A9um B20x C20x D4quatro\n"+
		"A9um B20x C20all D4all\n"+
		"A9r1 B20x C20all D4all\n"+
		"A9r1 B0x C0all D4all\n"+
		"A9r1 B0x C100all D104all\n"+
		"A5r1 B0x C100all D104all\n"+
		"A5r1 B0x C100all D104all")
}

// REPLACE respeita o RecLock do programa: o registro travado persiste só no
// MsUnlock; o valor do campo em outro alias também é gravado.
func TestLeva8aReplaceComTravaEOutroAlias(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbGoTo(2)
    RecLock("ZZA", .F.)
    REPLACE ZA_NOME WITH "travado"
    MsUnlock()
    ConOut(Lista())
    DbCloseArea()
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
    ConOut(Lista())
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZB", .F., .F.)
    DbSelectArea("ZZA")
    DbGoTo(1)
    REPLACE ZZB->ZA_NOME WITH "outro"
    ConOut(Lista())
Return
`+l8aPrep, "A1um B2travado C3tres D4quatro\nA1um B2travado C3tres D4quatro\nA1outro B2travado C3tres D4quatro")
}

func TestLeva8aContagemSomaMedia(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local nC := 0, nS := 0, nA := 0, nS2 := 0, nQ := 0
    Prep()
    COUNT TO nC
    SUM ZA_QTD TO nS
    AVERAGE ZA_QTD TO nA
    ConOut(cValToChar(nC) + "|" + cValToChar(nS) + "|" + cValToChar(nA))
    COUNT TO nC FOR ZA_QTD > 1
    SUM ZA_QTD TO nS FOR ZA_QTD > 1 .And. ZA_QTD < 4
    ConOut(cValToChar(nC) + "|" + cValToChar(nS))
    DbGoTo(2)
    COUNT TO nC NEXT 2
    ConOut(cValToChar(nC) + cValToChar(RecNo()))
    DbGoTo(2)
    COUNT TO nC REST
    ConOut(cValToChar(nC))
    DbGoTo(2)
    COUNT TO nC WHILE ZA_QTD < 4
    ConOut(cValToChar(nC))
    SUM ZA_QTD, ZA_QTD * 2 TO nS, nS2 ALL
    ConOut(cValToChar(nS) + "|" + cValToChar(nS2))
    COUNT TO nQ RECORD 3
    ConOut(cValToChar(nQ))
    ConOut(cValToChar(Eof()))
Return
`+l8aPrep, "4|10|2.5\n3|5\n24\n3\n2\n10|20\n1\n.F.")
}

func TestLeva8aDeleteRecallSetDeleted(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local nC := 0
    Prep()
    DbGoTo(2)
    DELETE
    ConOut(Lista())
    DELETE FOR ZA_COD == "D"
    ConOut(Lista())
    SET DELETED ON
    COUNT TO nC
    ConOut(cValToChar(nC))
    SET DELETED OFF
    COUNT TO nC
    ConOut(cValToChar(nC))
    RECALL ALL
    ConOut(Lista())
    DELETE ALL FOR ZA_QTD > 2
    DELETE RECORD 1
    ConOut(Lista())
    DbGoTo(3)
    RECALL
    ConOut(Lista())
    DbCloseArea()
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
    ConOut(Lista())
Return
`+l8aPrep, "A1um B2*dois C3tres D4quatro\nA1um B2*dois C3tres D4*quatro\n2\n4\nA1um B2dois C3tres D4quatro\n"+
		"A1*um B2dois C3*tres D4*quatro\nA1*um B2dois C3tres D4*quatro\nA1*um B2dois C3tres D4*quatro")
}

func TestLeva8aFiltroLocateContinue(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local cF := "ZA_QTD > 2"
    Local nC := 0
    Prep()
    SET FILTER TO ZA_QTD > 2
    DbGoTop()
    COUNT TO nC
    ConOut(cValToChar(nC) + ZZA->ZA_COD)
    SET FILTER TO
    COUNT TO nC
    ConOut(cValToChar(nC))
    SET FILTER TO &cF
    COUNT TO nC
    ConOut(cValToChar(nC))
    SET FILTER TO
    LOCATE FOR ZA_QTD > 1
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    CONTINUE
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
    CONTINUE
    CONTINUE
    ConOut(cValToChar(Found()) + cValToChar(Eof()))
    LOCATE FOR ZA_COD == "Z"
    ConOut(cValToChar(Found()) + cValToChar(Eof()))
    DbGoTo(3)
    LOCATE REST FOR ZA_QTD > 1 WHILE ZA_COD < "D"
    ConOut(cValToChar(Found()) + ZZA->ZA_COD)
Return
`+l8aPrep, "2"+strings.Repeat(" ", 20)+"\n4\n2\n.T.B\n.T.C\n.F..T.\n.F..T.\n.T.C") // no EOF o campo vale brancos (medido); TEXT sem tamanho = 20
}

func TestLeva8aIndiceOrdemUseStore(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local a := 0, b := 0, c := 0
    Prep()
    TCSqlExec("INSERT INTO ZZA (ZA_COD, ZA_QTD, ZA_NOME) VALUES ('E', 0, 'cinco')")
    DbCloseArea()
    USE ZZA ALIAS ZZA SHARED NEW VIA "TOPCONN"
    ConOut(Alias())
    INDEX ON ZA_NOME TO tmpidx
    DbGoTop()
    ConOut(ZZA->ZA_NOME)
    SET ORDER TO 1
    STORE 7 TO a, b
    STORE "x" TO c
    ConOut(cValToChar(a) + cValToChar(b) + c)
    USE
    ConOut(cValToChar(Used()))
Return
`+l8aPrep, "ZZA\ncinco\n77x\n.F.")
}

func TestLeva8aVariaveisEAmbiente(t *testing.T) {
	out := rodaComBanco(t, `
Static Function Tipos(cNome, nVal)
    PARAMTYPE 1 VAR cNome AS Character
    PARAMTYPE 2 VAR nVal AS Numeric OPTIONAL DEFAULT 5
Return cNome + cValToChar(nVal)
User Function T()
    Local oErr := Nil
    Private nVar1 := 1
    Private cVar2 := "dois"
    Local o1 := "obj"
    Local cNomeVar := "dyn"
    Local nI := 2
    ConOut(Tipos("a"))
    ConOut(Tipos("a", 9))
    Begin Sequence
        Tipos(1, 2)
        ConOut("sem erro")
    Recover Using oErr
        ConOut("erro tipo")
    End Sequence
    Private &(cNomeVar + "1") := "criada"
    ConOut(dyn1)
    RELEASE nVar1, cVar2
    ConOut(cValToChar(Type("nVar1")) + cValToChar(Type("cVar2")))
    RELEASE OBJECT o1
    ConOut(cValToChar(o1))
    PREPARE ENVIRONMENT EMPRESA "99" FILIAL "01"
    RESET ENVIRONMENT
    ConOut("ok" + cValToChar(nI))
Return
`)
	if out != "a5\na9\nerro tipo\ncriada\nUU\n\nok2" {
		t.Fatalf("obtido %q", out)
	}
}

func TestLeva8aArquivos(t *testing.T) {
	dir := t.TempDir()
	a, b, c := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt"), filepath.Join(dir, "c.txt")
	if err := os.WriteFile(a, []byte("conteudo"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodaComBanco(t, `
User Function T()
    COPY FILE "`+a+`" TO "`+b+`"
    ConOut(cValToChar(File("`+b+`")))
    DELETE FILE "`+b+`"
    ConOut(cValToChar(File("`+b+`")))
    COPY FILE "`+a+`" TO "`+b+`"
    ERASE "`+b+`"
    ConOut(cValToChar(File("`+b+`")))
    COPY FILE "`+a+`" TO "`+b+`"
    RENAME "`+b+`" TO "`+c+`"
    ConOut(cValToChar(File("`+b+`")) + cValToChar(File("`+c+`")))
Return
`)
	if out != ".T.\n.F.\n.F.\n.F..T." {
		t.Fatalf("obtido %q", out)
	}
}

func TestLeva8aCopyToAppendFrom(t *testing.T) {
	// SDF: campo C de 20, N de 15 e C de 20 posições (estrutura da área)
	var sdfEsperado string
	for _, r := range [][3]string{{"B", "2", "dois"}, {"C", "3", "tres"}, {"D", "4", "quatro"}} {
		sdfEsperado += fmt.Sprintf("%-20s%15s%-20s\r\n", r[0], r[1], r[2])
	}
	dir := t.TempDir()
	sdf, del := filepath.Join(dir, "d.sdf"), filepath.Join(dir, "d.csv")
	rodaMotores(t, `
User Function T()
    Local nC := 0
    Prep()
    COPY TO "`+sdf+`" SDF FOR ZA_QTD > 1
    COPY TO "`+del+`" DELIMITED FIELDS ZA_COD, ZA_QTD
    ConOut(MemoRead("`+sdf+`"))
    ConOut(MemoRead("`+del+`"))
    ZAP_()
    APPEND FROM "`+sdf+`" SDF
    ConOut(Lista())
    ZAP_()
    APPEND FROM "`+del+`" DELIMITED
    ConOut(Lista())
    COPY TO "ZZCOPIA"
    DbCloseArea()
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
    ZAP_()
    APPEND FROM "ZZCOPIA" FOR ZA_QTD >= 3
    ConOut(Lista())
    ZAP_()
    APPEND FROM "ZZCOPIA"
    COUNT TO nC
    ConOut(cValToChar(nC))
Return
Static Function ZAP_()
    TCSqlExec("DELETE FROM ZZA")
    DbCloseArea()
    DbUseArea(.T., "TOPCONN", "ZZA", "ZZA", .F., .F.)
Return
`+l8aPrep, sdfEsperado+"\n"+"\"A\",1\r\n\"B\",2\r\n\"C\",3\r\n\"D\",4\r\n"+"\n"+"B2dois C3tres D4quatro\nA1 B2 C3 D4\nC3 D4\n4")
}

func TestLeva8aCopyToMemory(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbGoTo(3)
    COPY "ZZA" TO MEMORY
    ConOut(M->ZA_COD + cValToChar(M->ZA_QTD))
    COPY "ZZA" TO MEMORY BLANK
    ConOut(cValToChar(Len(M->ZA_COD)) + "|" + cValToChar(M->ZA_QTD) + "|" + Trim(M->ZA_COD))
Return
`+l8aPrep, "C3\n20|0|")
}

// Todo nome que o parser sintetiza para banco e ambiente tem implementação na VM.
func TestLeva8aTodosOsNomesTemImplementacao(t *testing.T) {
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	todos := append(append([]string{}, parser.NomesComandosBanco...), parser.NomesSetBanco...)
	for _, nome := range append(todos, parser.NomesComandosStd...) {
		if _, ok := v.natives[nome]; !ok {
			t.Errorf("o parser gera %s, mas a VM não tem a função", nome)
		}
	}
}

func TestLeva8aSetsEReleaseAll(t *testing.T) {
	out := rodaComBanco(t, `
Static Function Priv()
    Private cAbc1 := "a", cAbc2 := "b", cXyz := "c"
    RELEASE ALL LIKE cAbc*
    Return Type("cAbc1") + Type("cAbc2") + Type("cXyz")
User Function T()
    SET EXACT ON
    SET BELL OFF
    SET CONFIRM ON
    SET DEFAULT TO "/tmp"
    SET DELETED OFF
    ConOut(cValToChar(Set(1)) + cValToChar(Set(11)))
    SET DELETED ON
    ConOut(cValToChar(Set(11)))
    ConOut(Priv())
    CREATE SCOPE sc1 FOR .T.
    ConOut("fim")
Return
`)
	if out != ".T..F.\n.T.\nUUC\nfim" {
		t.Fatalf("obtido %q", out)
	}
}
