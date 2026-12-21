package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func lerArq(t *testing.T, dir, glob string) string {
	t.Helper()
	f, _ := filepath.Glob(filepath.Join(dir, glob))
	if len(f) == 0 { // relatório: num subdiretório privado do spool
		f, _ = filepath.Glob(filepath.Join(dir, "xpolio-*", glob))
	}
	if len(f) != 1 {
		t.Fatalf("%s/%s: %v", dir, glob, f)
	}
	b, _ := os.ReadFile(f[0])
	return string(b)
}

const prepVendas = `
Static Function Prep()
    TCSqlExec("CREATE TABLE VENDAS (CLIENTE VARCHAR(10), PRODUTO VARCHAR(10), VALOR NUMERIC(10,2), R_E_C_N_O_ INTEGER, D_E_L_E_T_ VARCHAR(1) DEFAULT ' ')")
    TCSqlExec("INSERT INTO VENDAS VALUES ('ANA', 'P1', 10, 1, ' ')")
    TCSqlExec("INSERT INTO VENDAS VALUES ('ANA', 'P2', 5.5, 2, ' ')")
    TCSqlExec("INSERT INTO VENDAS VALUES ('BIA', 'P1', 20, 3, ' ')")
Return
`

// TReport com seção, células, quebra por cliente e total da seção, impresso
// pelo bloco de ação (Init/PrintLine/Finish) e em texto (nDevice 1).
func TestTReportQuebraETotal(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
    Local oReport, oSec, oCli
    Prep()
    oReport := TReport():New("RELVEN", "Vendas por cliente", , {|oRep| Imprime(oRep)}, "Teste")
    oSec := TRSection():New(oReport, "Vendas", {"VENDAS"})
    oCli := TRCell():New(oSec, "CLIENTE", "VENDAS", "Cliente", "@!", 8)
    TRCell():New(oSec, "PRODUTO", "VENDAS", "Produto", , 7)
    TRCell():New(oSec, "VALOR", "VENDAS", "Valor", "@E 999.99", 8)
    TRFunction():New(oSec:Cell("VALOR"), "TOT", "SUM", TRBreak():New(oSec, oCli, "Subtotal"), , "@E 999.99", , .T., .F.)
    oReport:nDevice := 1
    oReport:PrintDialog()
    ConOut(cValToChar(oReport:Cancel()))
Return

Static Function Imprime(oReport)
    Local oSec := oReport:Section(1)
    DbSelectArea("VENDAS")
    DbGoTop()
    oSec:Init()
    While !Eof()
        oSec:PrintLine()
        DbSkip()
    EndDo
    oSec:Finish()
Return
`+prepVendas)
	if !strings.HasPrefix(out, "Arquivo gerado: "+dir) || !strings.HasSuffix(out, ".F.") {
		t.Fatalf("saida %q", out)
	}
	txt := lerArq(t, dir, "RELVEN.txt")
	for _, w := range []string{"Vendas por cliente", "Cliente  Produto    Valor", "ANA      P1         10,00", "BIA      P1         20,00", "Subtotal", "   15,50", "   20,00"} {
		if !strings.Contains(txt, w) {
			t.Errorf("relatório sem %q:\n%s", w, txt)
		}
	}
	if strings.Index(txt, "15,50") > strings.Index(txt, "BIA") {
		t.Errorf("subtotal de ANA deveria sair antes da linha de BIA:\n%s", txt)
	}
}

// Section:Print percorre a query do BEGIN REPORT QUERY; saída em PDF.
func TestTReportReportQueryPDF(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	rodaComDlg(t, nil, `
User Function T()
    Local oReport, oSec
    Prep()
    oReport := TReport():New("RELQ", "Por query", , {|oRep| Imprime(oRep)})
    oSec := TRSection():New(oReport, "Vendas")
    TRCell():New(oSec, "CLIENTE", "", "Cliente", , 8)
    TRCell():New(oSec, "TOTAL", "", "Total", "@E 9,999.99", 10)
    oReport:PrintDialog()
Return

Static Function Imprime(oReport)
    Local oSec := oReport:Section(1)
    BEGIN REPORT QUERY oSec
    BeginSql Alias "QRY"
        SELECT CLIENTE, SUM(VALOR) TOTAL FROM VENDAS GROUP BY CLIENTE ORDER BY CLIENTE
    EndSql
    END REPORT QUERY oSec
    oSec:Print()
Return
`+prepVendas)
	pdf := lerArq(t, dir, "RELQ.pdf")
	for _, w := range []string{"%PDF-1.4", "(Por query) Tj", "15,50", "20,00", "/BaseFont /Courier", "%%EOF"} {
		if !strings.Contains(pdf, w) {
			t.Errorf("pdf sem %q", w)
		}
	}
}

// Impressão antiga: SetPrint, Cabec, @ PSAY, OurSpool e MS_FLUSH.
func TestImpressaoAntiga(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
    Private aReturn := {"Zebrado", 1, "Administracao", 2, 2, 1, "", 1}
    Private nLastKey := 0, m_pag := 1
    Local wnrel, nLin
    wnrel := SetPrint("SA1", "RELANT", "", "Clientes", "Lista", "", "", .F., {}, .F., "P")
    SetDefault(aReturn, "SA1")
    nLin := Cabec("Clientes", "Codigo Nome", "", "RELANT", "P", 18)
    @ nLin, 0 PSAY "000001"
    @ nLin, 7 PSAY "Ana" PICTURE "@!"
    @ nLin + 1, 0 PSAY 12.5 PICTURE "@E 999.99"
    SET DEVICE TO SCREEN
    If aReturn[5] == 1
        SET PRINTER TO
        OurSpool(wnrel)
    EndIf
    MS_FLUSH()
    ConOut(cValToChar(nLastKey) + "|" + cValToChar(m_pag) + "|" + cValToChar(nLin))
Return
`)
	if !strings.HasPrefix(out, "Arquivo gerado:") || !strings.HasSuffix(out, "0|2|8") {
		t.Fatalf("saida %q", out)
	}
	pdf := lerArq(t, dir, "RELANT.pdf")
	for _, w := range []string{"(000001 ANA) Tj", "Clientes", " 12,50) Tj", "Folha: 1"} {
		if !strings.Contains(pdf, w) {
			t.Errorf("pdf sem %q:\n%s", w, pdf)
		}
	}
}

// FWMsPrinter desenha texto, linha e caixa num PDF em cPathPDF.
func TestFWMsPrinterPDF(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	rodaComDlg(t, nil, strings.ReplaceAll(`
User Function T()
    Local oPrn := FWMsPrinter():New("etiqueta", 6, .T., "DIR", .T.)
    Local oFont := TFont():New("Arial", , 12, , .T.)
    oPrn:SetPortrait()
    oPrn:StartPage()
    oPrn:Say(100, 100, "Ola (mundo)", oFont)
    oPrn:Line(200, 100, 200, 2000)
    oPrn:Box(300, 100, 600, 2000)
    oPrn:EndPage()
    oPrn:Preview()
Return
`, "DIR", dir))
	pdf := lerArq(t, dir, "etiqueta.pdf")
	for _, w := range []string{`(Ola \(mundo\)) Tj`, "/F4 12.00 Tf", " l S", " re S", "/MediaBox [0 0 595.00 842.00]"} {
		if !strings.Contains(pdf, w) {
			t.Errorf("pdf sem %q:\n%s", w, pdf)
		}
	}
}
