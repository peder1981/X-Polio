package vm

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/db"
)

// rodaComPrazo falha (em vez de travar a suíte) se o programa não termina.
func rodaComPrazo(t *testing.T, src string) string {
	t.Helper()
	done := make(chan string, 1)
	go func() { done <- rodaComDlg(t, nil, src) }()
	select {
	case s := <-done:
		return s
	case <-time.After(20 * time.Second):
		t.Fatal("programa não terminou (loop infinito?)")
		return ""
	}
}

// Filtro que esconde o 1º registro: DbSkip(-1) no topo e DbGoBottom sem
// registro visível não podem travar.
func TestFiltroSemLoopInfinito(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    Local cS := ""
    TCSqlExec("CREATE TABLE ZZF (ZZ_COD VARCHAR(3), D_E_L_E_T_ VARCHAR(1) DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO ZZF VALUES ('001',' ',1)")
    TCSqlExec("INSERT INTO ZZF VALUES ('002',' ',2)")
    TCSqlExec("INSERT INTO ZZF VALUES ('003',' ',3)")
    DbSelectArea("ZZF")
    DbSetFilter({|| ZZF->ZZ_COD <> "001"}, 'ZZ_COD <> "001"')
    DbGoTop()
    cS += ZZF->ZZ_COD + "|"
    DbSkip(-1)
    cS += ZZF->ZZ_COD + "|"
    DbSetFilter({|| .F.}, ".F.")
    DbGoBottom()
    cS += cValToChar(Eof())
    ConOut(cS)
Return
`)
	if out != "002|002|.T." {
		t.Fatalf("saida %q", out)
	}
}

// Loop/Exit que saem do Begin Transaction fecham a transação.
func TestTransacaoFechaEmLoopExit(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    Local i, cS := ""
    For i := 1 To 3
        Begin Transaction
            If i == 2
                Loop
            EndIf
            If i == 3
                Exit
            EndIf
        End Transaction
        cS += cValToChar(InTransact())
    Next
    cS += cValToChar(InTransact())
    ConOut(cS)
Return
`)
	if out != ".F..F." {
		t.Fatalf("saida %q", out)
	}
}

// engine cujo COMMIT falha (constraint deferida, serialização).
type commitFalha struct{ semPragma }

func (commitFalha) CommitTx() error { return fmt.Errorf("serialization failure") }

// Return dentro de Begin Transaction com COMMIT falhando: o erro sobe.
func TestTransacaoCommitFalhaNoReturn(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, `
User Function T()
    Local cS := "sem erro"
    Try
        Grava()
    Catch oErr
        cS := oErr:Description
    EndTry
    ConOut(cS)
Return

Static Function Grava()
    Begin Transaction
        Return .T.
    End Transaction
Return .F.
`), false)
	v.SetDBEngine(commitFalha{semPragma{eng}})
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v", err)
	}
	if !strings.Contains(out.String(), "serialization failure") {
		t.Fatalf("saida %q", out.String())
	}
}

// DisarmTransaction no ponto de entrada do commit MVC desfaz a gravação, e
// InTransact() é .T. dentro do commit.
func TestMVCDisarmTransaction(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local oM
    Private cLog := ""
    Prep()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelDef()
    oM:SetOperation(4)
    oM:Activate()
    oM:SetValue("ZZ1MASTER", "ZZ1_QTD", 9)
    ConOut(cValToChar(oM:CommitData()) + cLog + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1")[1]:Q))
Return

User Function ZZ1M()
    If PARAMIXB[2] == "MODELCOMMITTTS"
        cLog += cValToChar(InTransact())
        DisarmTransaction()
    EndIf
Return .T.
`)
	if out != ".F..T.5" {
		t.Fatalf("saida %q", out)
	}
}

// COLUMN AS DATE aceita AAAAMMDD e AAAA-MM-DD; texto inválido é erro, não
// data vazia.
func TestTCSetFieldConversao(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    Local cS := ""
    TCSqlExec("CREATE TABLE ZZD (DT VARCHAR(10), VL VARCHAR(10))")
    TCSqlExec("INSERT INTO ZZD VALUES ('2024-01-15', '12.5')")
    TCSqlExec("INSERT INTO ZZD VALUES ('lixo', 'abc')")
    BeginSql Alias "QD"
        COLUMN DT AS DATE
        COLUMN VL AS NUMERIC(10,2)
        SELECT DT, VL FROM ZZD
    EndSql
    cS += DToS(QD->DT) + "|" + cValToChar(QD->VL) + "|"
    QD->(DbSkip())
    Try
        cS += DToS(QD->DT)
    Catch oErr
        cS += "ERRO:" + oErr:Description
    EndTry
    ConOut(cS)
Return
`)
	if !strings.HasPrefix(out, "20240115|12.5|ERRO:") || !strings.Contains(out, "lixo") {
		t.Fatalf("saida %q", out)
	}
}

// Identificador entre aspas duplas no BeginSql continua identificador.
func TestBeginSqlAspasDuplas(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    TCSqlExec("CREATE TABLE ZZA (A1_NOME VARCHAR(10))")
    TCSqlExec("INSERT INTO ZZA VALUES ('ANA')")
    BeginSql Alias "QA"
        SELECT "A1_NOME" AS NOME FROM ZZA
    EndSql
    ConOut(AllTrim(QA->NOME))
Return
`)
	if out != "ANA" {
		t.Fatalf("saida %q", out)
	}
}

// Consulta inválida no BeginSql: o erro traz a causa do banco.
func TestBeginSqlErroComCausa(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    Try
        BeginSql Alias "QE"
            SELECT X FROM TABELA_QUE_NAO_EXISTE
        EndSql
    Catch oErr
        ConOut(oErr:Description)
    EndTry
Return
`)
	if !strings.Contains(strings.ToLower(out), "tabela_que_nao_existe") {
		t.Fatalf("saida %q", out)
	}
}

// PutMV em parâmetro compartilhado quando RTRIM(X6_FIL) é NULL (Oracle).
func TestPutMVFilialNula(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX6 (X6_FIL VARCHAR(6), X6_VAR VARCHAR(10), X6_TIPO VARCHAR(1), X6_CONTEUD VARCHAR(250), D_E_L_E_T_ VARCHAR(1) DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX6 (X6_FIL, X6_VAR, X6_TIPO, X6_CONTEUD) VALUES (NULL, 'MV_TESTE', 'C', 'A')")
    ConOut(cValToChar(PutMV("MV_TESTE", "B")) + GetMV("MV_TESTE"))
Return
`)
	if out != ".T.B" {
		t.Fatalf("saida %q", out)
	}
}

// ChangeQuery traduz funções T-SQL para o banco conectado (aqui SQLite),
// sem mexer em literal de texto.
func TestChangeQueryTraduzDialeto(t *testing.T) {
	out := rodaComPrazo(t, `
User Function T()
    Local cQ, aR
    TCSqlExec("CREATE TABLE ZZQ (A VARCHAR(5))")
    TCSqlExec("INSERT INTO ZZQ VALUES (NULL)")
    cQ := ChangeQuery("SELECT ISNULL(A, 'x') AS V, SUBSTRING('abcd', 2, 2) AS S, LEN('abc') AS L, 'LEN(' AS T FROM ZZQ WITH (NOLOCK)")
    aR := TCSqlQuery(cQ)
    ConOut(aR[1]:V + aR[1]:S + cValToChar(aR[1]:L) + aR[1]:T)
Return
`)
	if out != "xbc3LEN(" {
		t.Fatalf("saida %q", out)
	}
}

func TestChangeQueryDialetos(t *testing.T) {
	q := "SELECT ISNULL(A,0), SUBSTRING(B,1,2), LEN(C), GETDATE() FROM T WITH (NOLOCK) WHERE D = 'ISNULL(x)'"
	for db, want := range map[string]string{
		"ORACLE":   "SELECT NVL(A,0), SUBSTR(B,1,2), LENGTH(C), SYSDATE FROM T WHERE D = 'ISNULL(x)'",
		"POSTGRES": "SELECT COALESCE(A,0), SUBSTRING(B,1,2), LENGTH(C), CURRENT_TIMESTAMP FROM T WHERE D = 'ISNULL(x)'",
		"MSSQL":    q,
	} {
		if got := changeQuery(q, db); got != want {
			t.Errorf("%s:\n%s\nquer\n%s", db, got, want)
		}
	}
}

// Dois relatórios de mesmo nome (duas sessões do advplc serve) não podem
// cair no mesmo arquivo do spool.
func TestSpoolArquivoUnico(t *testing.T) {
	t.Setenv("ADVPP_SPOOL_DIR", t.TempDir())
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v.SetOutputWriter(&bytes.Buffer{})
	o := &repOut{title: "X", pages: [][]repLine{{{text: "linha"}}}}
	a, err := v.writeReport("REL", o, "Texto")
	if err != nil {
		t.Fatal(err)
	}
	b, err := v.writeReport("REL", o, "Texto")
	if err != nil {
		t.Fatal(err)
	}
	if a == b || filepath.Base(a) != "REL.txt" {
		t.Fatalf("caminhos %q %q", a, b)
	}
}

// GetXMLFile("x.xlsx") grava xlsx de verdade (zip Office Open XML).
func TestFWMsExcelXlsxReal(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "rel.xlsx")
	rodaComPrazo(t, `
User Function T()
    Local o := FWMsExcelXlsx():New()
    o:AddWorkSheet("Vendas")
    o:AddTable("Vendas", "Total")
    o:AddColumn("Vendas", "Total", "Cliente", 1, 1)
    o:AddColumn("Vendas", "Total", "Valor", 3, 2, .T.)
    o:AddRow("Vendas", "Total", {"ANA <&>", 10.5})
    o:AddRow("Vendas", "Total", {"BIA", 2})
    o:Activate()
    o:GetXMLFile("`+f+`")
Return
`)
	z, err := zip.OpenReader(f)
	if err != nil {
		t.Fatalf("não é zip: %v", err)
	}
	defer z.Close()
	got := map[string]string{}
	for _, e := range z.File {
		r, _ := e.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		got[e.Name] = string(b)
	}
	for _, n := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml"} {
		if got[n] == "" {
			t.Errorf("falta %s", n)
		}
	}
	s := got["xl/worksheets/sheet1.xml"]
	for _, w := range []string{"ANA &lt;&amp;&gt;", "<v>10.5</v>", "<v>12.5</v>"} {
		if !strings.Contains(s, w) {
			t.Errorf("sheet1 sem %q:\n%s", w, s)
		}
	}
	if !strings.Contains(got["xl/workbook.xml"], `name="Vendas"`) {
		t.Error("workbook sem a planilha Vendas")
	}
}

// Dois processos no mesmo banco não recebem o mesmo GetSXENum: a reserva
// fica no banco, não só na memória do processo.
func TestGetSXENumEntreProcessos(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.db")
	nova := func() *VM {
		eng, err := db.NewSQLiteEngine(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { eng.Close() })
		v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
		v.SetDBEngine(eng)
		return v
	}
	v1 := nova()
	if err := v1.dbEngine.(SQLEngine).Exec("CREATE TABLE ZZS (ZZS_COD VARCHAR(6))"); err != nil {
		t.Fatal(err)
	}
	if err := v1.dbEngine.(SQLEngine).Exec("INSERT INTO ZZS VALUES ('000001')"); err != nil {
		t.Fatal(err)
	}
	a, err := v1.getSXENum("ZZS", "ZZS_COD")
	if err != nil {
		t.Fatal(err)
	}
	sx8Mu.Lock() // outro processo: memória própria, vazia
	sx8Reserved, sx8Confirmed = map[string]map[string]bool{}, map[string]string{}
	sx8Mu.Unlock()
	b, err := nova().getSXENum("ZZS", "ZZS_COD")
	if err != nil {
		t.Fatal(err)
	}
	if a != "000002" || b != "000003" {
		t.Fatalf("a=%q b=%q", a, b)
	}
	if err := v1.endSX8(false); err != nil { // RollbackSX8 libera o número no banco
		t.Fatal(err)
	}
	c, err := v1.getSXENum("ZZS", "ZZS_COD")
	if err != nil {
		t.Fatal(err)
	}
	if c != "000004" && c != "000002" {
		t.Fatalf("c=%q", c)
	}
}
