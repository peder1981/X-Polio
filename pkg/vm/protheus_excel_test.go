package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func lerSpool(t *testing.T, dir string) string {
	t.Helper()
	f, _ := filepath.Glob(filepath.Join(dir, "xpolio-*", "*.xml"))
	if len(f) != 1 {
		t.Fatalf("spool %s: %v", dir, f)
	}
	b, _ := os.ReadFile(f[0])
	os.Remove(f[0])
	return string(b)
}

// Sem interface, a planilha fica no spool e o caminho vai para o console.
func TestDlgToExcelSemTela(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
    Local aHeader := {{"Codigo", "B1_COD", "@!", 6, 0}, {"Valor", "B1_PRV1", "@E 999.99", 6, 2}}
    Local aCols := {{"A1", 10.5, .F.}, {"A2", 3, .T.}, {"A3<&>", 7, .F.}}
    DlgToExcel({{"GETDADOS", "Produtos", aHeader, aCols}, {"ARRAY", "Lista", {"X", "Dt"}, {{1, SToD("20261221")}}}})
Return
`)
	if !strings.Contains(out, dir) {
		t.Fatalf("saida %q sem o caminho do spool", out)
	}
	x := lerSpool(t, dir)
	for _, w := range []string{`ss:Name="Produtos"`, `<Data ss:Type="String">Codigo</Data>`, `<Data ss:Type="Number">10.5</Data>`, `A3&lt;&amp;&gt;`, `ss:Name="Lista"`, `21/12/2026`} {
		if !strings.Contains(x, w) {
			t.Errorf("xml sem %q:\n%s", w, x)
		}
	}
	if strings.Contains(x, ">A2<") {
		t.Error("linha apagada do aCols foi exportada")
	}
}

func TestFWMsExcel(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	arq := filepath.Join(dir, "rel.xml")
	out := rodaComDlg(t, nil, strings.ReplaceAll(`
User Function T()
    Local oExcel := FWMsExcelEx():New()
    Local oApp
    oExcel:AddWorkSheet("Plan")
    oExcel:AddTable("Plan", "Vendas")
    oExcel:AddColumn("Plan", "Vendas", "Cliente", 1, 1)
    oExcel:AddColumn("Plan", "Vendas", "Total", 3, 2, .T.)
    oExcel:AddRow("Plan", "Vendas", {"Ana", 100})
    oExcel:AddRow("Plan", "Vendas", {"Bia", 50.25})
    oExcel:SetTitleBold(.T.)
    oExcel:Activate()
    oExcel:GetXMLFile("ARQ")
    oExcel:DeActivate()
    ConOut(cValToChar(File("ARQ")) + cValToChar(ApOleClient("MsExcel")))
    oApp := MsExcel():New()
    oApp:WorkBooks:Open("ARQ")
    oApp:SetVisible(.T.)
    oApp:Destroy()
Return
`, "ARQ", arq))
	if !strings.HasPrefix(out, ".T..T.") || !strings.Contains(out, arq) {
		t.Fatalf("saida %q", out)
	}
	b, _ := os.ReadFile(arq)
	x := string(b)
	for _, w := range []string{`ss:Name="Plan"`, `>Vendas<`, `>Cliente<`, `<Data ss:Type="Number">50.25</Data>`, `<Data ss:Type="Number">150.25</Data>`} {
		if !strings.Contains(x, w) {
			t.Errorf("xml sem %q:\n%s", w, x)
		}
	}
}
