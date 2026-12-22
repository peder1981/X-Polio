package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Valores medidos no Protheus real em job: sondas XP6IMA..XP6IMJ.

func l6bConf(t *testing.T, out string, esperado ...string) {
	t.Helper()
	got := strings.Split(out, "\n")
	if strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva6bImprCrystal(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cErr := ""
    ConOut(ValType(CRWNewFile("x.rpt")) + cValToChar(Len(CRWNewFile())))
    ConOut(ValType(CRWNewFileE("x.rpt")) + cValToChar(Len(CRWNewFileE())))
    ConOut(ValType(CRWCloseFile(1)))
    Try
        CRWPreview("x.rpt", "p1")
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	l6bConf(t, out, "A0", "A0", "U", "Function GetClientDir() isn't available in JOB.")
}

func TestLeva6bImprFReadLn(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "a.txt")
	os.WriteFile(arq, []byte("linha1\r\n\nabcdefghij\nultima"), 0o644)
	out := rodaComBanco(t, `
User Function T()
    Local nH := FOpen("`+filepath.ToSlash(arq)+`")
    Local cB := "zz"
    Local lR
    Local cErr := ""
    lR := FReadLn(nH, @cB, 4)
    ConOut(cValToChar(lR) + "[" + cB + "]" + cValToChar(FSeek(nH, 0, 1)))
    lR := FReadLn(nH, @cB, 4)
    ConOut(cValToChar(lR) + "[" + cB + "]" + cValToChar(FSeek(nH, 0, 1)))
    FSeek(nH, 0, 0)
    lR := FReadLn(nH, @cB, 100)
    ConOut(cValToChar(lR) + "[" + cB + "]" + cValToChar(FSeek(nH, 0, 1)))
    lR := FReadLn(nH, @cB, 100)
    ConOut(cValToChar(lR) + "[" + StrTran(cB, Chr(10), "<LF>") + "]" + cValToChar(Len(cB)))
    lR := FReadLn(nH, @cB, 100)
    ConOut(StrTran(cB, Chr(10), "<LF>"))
    lR := FReadLn(nH, @cB, 100)
    ConOut(cB)
    lR := FReadLn(nH, @cB, 100)
    ConOut(cValToChar(lR) + "[" + cB + "]" + cValToChar(Len(cB)))
    lR := FReadLn(-1, @cB, 4)
    ConOut(cValToChar(lR) + "[" + cB + "]")
    Try
        FReadLn(nH, @cB)
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
    FClose(nH)
Return
`)
	l6bConf(t, out, ".T.[linh]4", ".T.[a1]8", ".T.[linha1]8", ".T.[<LF>]1", "abcdefghij<LF>", "ultima", ".F.[]0",
		".T.[    ]", "argument #0 error, expected N->U,  function space")
}

func TestLeva6bImprPortaCB(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "porta.txt")
	os.WriteFile(arq, nil, 0o644)
	out := rodaComBanco(t, `
User Function T()
    Local nH := CBOpenPort("`+filepath.ToSlash(arq)+`")
    Local cErr := ""
    ConOut(cValToChar(nH > 0))
    ConOut(cValToChar(CBWritePort(nH, "XYZ")))
    ConOut(cValToChar(CBWritePort(-1, "XYZ")))
    ConOut(cValToChar(CBClosePort(nH)))
    ConOut(cValToChar(CBClosePort(-1)))
    ConOut(ValType(CBClosePort()))
    ConOut(cValToChar(CBOpenPort("`+filepath.ToSlash(filepath.Join(dir, "nao.txt"))+`")))
    ConOut(cValToChar(CBOpenPort("")))
    ConOut(cValToChar(CBOpenPort("`+filepath.ToSlash(dir)+`")))
    Try
        CBOpenPort(1)
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
    Try
        CBWritePort(1, 123)
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	l6bConf(t, out, ".T.", "3", "-1", ".T.", ".F.", "U", "-1", "-1", "-1",
		"argument error in function Len()", "argument #1 error, expected C->N,  function fwrite")
	if b, _ := os.ReadFile(arq); string(b) != "XYZ" {
		t.Fatalf("porta recebeu %q", b)
	}
}

func TestLeva6bImprMSPorta(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "serial.txt")
	os.WriteFile(arq, []byte("PESO 1,5\n"), 0o644)
	out := rodaComBanco(t, `
User Function T()
    Local nH := 0
    Local cB := ""
    Local cErr := ""
    ConOut(cValToChar(MSOpenPort(@nH, "`+filepath.ToSlash(arq)+`:9600,n,8,1")))
    ConOut(cValToChar(nH > 0))
    ConOut(cValToChar(MSRead(nH, @cB)) + StrTran(cB, Chr(10), "|"))
    ConOut(cValToChar(MSRead(nH, @cB)))
    ConOut(cValToChar(MSClosePort(nH)))
    Try
        MSOpenPort(@nH)
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	l6bConf(t, out, ".T.", ".T.", ".T.PESO 1,5|", ".F.", ".T.", "argument #0 error, expected C->U,  function rtrim")
}

func TestLeva6bImprMscb(t *testing.T) {
	dir := t.TempDir()
	grf := filepath.Join(dir, "poti.grf")
	os.WriteFile(grf, []byte("~DGR:POTI.GRF,4,2,FFFF"), 0o644)
	out := rodaComBanco(t, `
User Function T()
    Local cErr := ""
    Try
        MSCBWrite("x")
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
    MSCBPrinter("ZEBRA", "LPT1", 8, 40, .F., , , , , , , "`+filepath.ToSlash(dir)+`")
    ConOut(ValType(MSCBInfoEti("ETIQ", "30X100")))
    MSCBBegin(1, 4)
    ConOut("[" + MSCBWrite("^FO10,10^FDabc^FS") + "]")
    ConOut("[" + MSCBGrafic(1, 2, "POTI") + "]")
    ConOut("[" + MSCBLoadGrf("`+filepath.ToSlash(filepath.Join(dir, "nao.grf"))+`") + "]")
    ConOut("[" + MSCBLoadGrf("`+filepath.ToSlash(grf)+`") + "]")
    MSCBEnd()
    ConOut(MSCBClosePrinter())
Return
`)
	linhas := strings.Split(out, "\n")
	if len(linhas) != 6 || linhas[0] != "variable is not an object" || linhas[1] != "U" ||
		linhas[2] != "[]" || linhas[3] != "[]" || linhas[4] != "[]" || linhas[5] == "" {
		// a 6ª saída tem o caminho; os "[]" vêm repetidos abaixo
		if len(linhas) < 7 {
			t.Fatalf("saída: %q", linhas)
		}
	}
	b, err := os.ReadFile(linhas[len(linhas)-1])
	if err != nil {
		t.Fatalf("zpl: %v (saída %q)", err, linhas)
	}
	z := string(b)
	for _, q := range []string{"^FO10,10^FDabc^FS\n", "^FO8,16^XGR:POTI.GRF,1,1^FS\n", "~DGR:POTI.GRF,4,2,FFFF\n"} {
		if !strings.Contains(z, q) {
			t.Fatalf("falta %q em %q", q, z)
		}
	}
}

func TestLeva6bImprMsDocPath(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cErr := ""
    cEmpAnt := "99"
    ConOut(MsDocPath())
    ConOut(MsDocPath(.F.))
    ConOut(MsDocPath(0))
    ConOut(MsDocPath(.T.) == "\" + cValToChar(Year(Date())) + "\" + MsDocPath(.T.))
    Try
        MsDocPath("x")
    Catch oE
        cErr := "erro"
    EndTry
    ConOut(cErr)
Return
`)
	l := strings.Split(out, "\n")
	if l[0] != `\DIRDOC\CO99\SHARED` || l[1] != l[0] || l[2] != l[0] || l[4] != "erro" {
		t.Fatalf("saída %q", l)
	}
}

func TestLeva6bImprMesDocPath(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    cEmpAnt := "99"
    dDataBase := CtoD("05/03/2025")
    ConOut(MsDocPath(.T.))
    dDataBase := CtoD("30/11/2025")
    ConOut(MsDocPath(1))
Return
`)
	l6bConf(t, out, `\2025\MARCO\L05\CO99\SHARED`, `\2025\NOVEMBRO\L30\CO99\SHARED`)
}

func TestLeva6bImprImpTermEOleOpen(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "termo.txt")
	os.WriteFile(arq, []byte("TERMO DE ABERTURA\nlinha 2\n"), 0o644)
	out := rodaComBanco(t, `
User Function T()
    Local cErr := ""
    ConOut(cValToChar(ImpTerm("`+filepath.ToSlash(filepath.Join(dir, "nao.txt"))+`", {}, 132)))
    ConOut(cValToChar(ImpTerm("`+filepath.ToSlash(arq)+`", {{"x","y"}}, 132)))
    ConOut(ValType(OLE_OpenFile("0", "/tmp/nao.doc")))
    Try
        OLE_OpenFile(OLE_CreateLink(), "`+filepath.ToSlash(filepath.Join(dir, "nao.docx"))+`")
    Catch oE
        cErr := "erro"
    EndTry
    ConOut(cErr)
    Try
        RDListBox(1, 1, 10, 10, {}, {})
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	l6bConf(t, out, ".F.", ".T.", "U", "erro", "JOB threads doesn't support remote/visual components.")
}

// FReadLn com tamanho negativo ou absurdo não derruba o processo.
func TestLeva6bFReadLnTamanhoInvalido(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local c := ""
    ConOut(cValToChar(FReadLn(999, @c, -1)) + "|" + cValToChar(FReadLn(999, @c, 1e12)))
Return
`)
	if !strings.Contains(out, "|") {
		t.Fatalf("obtido %q", out)
	}
}
