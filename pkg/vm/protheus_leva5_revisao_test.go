package vm

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Regressões da revisão da leva 5.

const leva5Syp = `
Static Function Syp()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SYP','YP_CHAVE','C',6,0)")
    TCSqlExec("CREATE TABLE SYP (YP_FILIAL TEXT, YP_CHAVE TEXT, YP_SEQ TEXT, YP_TEXTO TEXT, YP_CAMPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
Return
`

// Espaço na emenda dos pedaços do SYP não pode sumir; e o SYP sem
// R_E_C_D_E_L_ (dicionário antigo) também grava.
func TestLeva5MSMMEmendaSemRecDel(t *testing.T) {
	out := rodaComBanco(t, leva5Syp+`
User Function T()
    Local c
    Syp()
    c := MSMM(, 10, , "abcdefghi jklmnopqrs tuv", 1)
    ConOut(MSMM(c))
Return
`)
	if out != "abcdefghi jklmnopqrs tuv" {
		t.Fatalf("saida %q", out)
	}
}

// O memo de outra filial (SYP exclusivo) não é lido nem apagado.
func TestLeva5MSMMFilial(t *testing.T) {
	out := rodaComBanco(t, leva5Syp+`
User Function T()
    Syp()
    TCSqlExec("INSERT INTO SYP (YP_FILIAL, YP_CHAVE, YP_SEQ, YP_TEXTO, YP_CAMPO) VALUES ('02', '000001', '001', 'da filial 02', ' ')")
    TCSqlExec("INSERT INTO SYP (YP_FILIAL, YP_CHAVE, YP_SEQ, YP_TEXTO, YP_CAMPO) VALUES ('  ', '000001', '001', 'compartilhado', ' ')")
    ConOut(MSMM("000001"))
    MSMM("000001", , , , 2)
    ConOut(cValToChar(Len(TCSqlQuery("SELECT YP_TEXTO FROM SYP WHERE D_E_L_E_T_ = ' '"))))
Return
`)
	if out != "compartilhado\n1" {
		t.Fatalf("saida %q", out)
	}
}

// Letra de unidade sai fora do Windows, como nas outras funções de arquivo.
func TestLeva5CaminhoComUnidade(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	nome := "C:" + strings.ReplaceAll(f, "/", `\`)
	if runtime.GOOS == "windows" {
		nome = f // o caminho já tem a letra de unidade
	}
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(FWFilExist("`+nome+`")))
Return
`)
	if out != ".T." {
		t.Fatalf("saida %q", out)
	}
}

// Code39 com o dígito verificador no 2º campo; ^CI28 para UTF-8.
func TestLeva5ZPLCode39EAcentos(t *testing.T) {
	dir := t.TempDir()
	rodaLeva5Impr(t, `
User Function T()
    MSCBPrinter("ZEBRA", "LPT1", 8, 40, .F., , , , , , , "`+dir+`")
    MSCBBegin(1)
    MSCBSay(1, 1, "AÇÚCAR", "N", "0", "02,02")
    MSCBSayBar(1, 5, "123", "N", "MB02", 10, .F., .T.)
    MSCBEnd()
    MSCBClosePrinter()
Return
`)
	z := lerSpoolZPL(t, dir)
	if !strings.Contains(z, "^XA\n^CI28") || !strings.Contains(z, "^B3N,N,80,Y,N") {
		t.Fatalf("zpl:\n%s", z)
	}
}

// Handle do OLE é caractere (os fontes testam oWord < "0"); campo
// DOCVARIABLE autofechado não engole o parágrafo seguinte.
func TestLeva5OLEHandleEAutofechado(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "m.docx")
	sai := filepath.Join(dir, "s.docx")
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	add := func(n, c string) { w, _ := zw.Create(n); w.Write([]byte(c)) }
	add("[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="t"><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`)
	add("word/document.xml", `<w:document xmlns:w="w"><w:body><w:p><w:fldSimple w:instr=" DOCVARIABLE cA "/></w:p><w:p><w:r><w:t>MEIO</w:t></w:r></w:p><w:p><w:fldSimple w:instr=" DOCVARIABLE cB "><w:r><w:t>B</w:t></w:r></w:fldSimple></w:p></w:body></w:document>`)
	zw.Close()
	if err := os.WriteFile(mod, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ := rodaLeva5Impr(t, `
User Function T()
    Local oWord := OLE_CreateLink()
    ConOut(ValType(oWord) + cValToChar(oWord < "0"))
    OLE_NewFile(oWord, "`+mod+`")
    OLE_SetDocumentVar(oWord, "cA", "AAA")
    OLE_SetDocumentVar(oWord, "cB", "BBB")
    OLE_SaveAsFile(oWord, "`+sai+`")
    OLE_CloseLink(oWord)
Return
`)
	if out != "C.F." {
		t.Fatalf("saida %q", out)
	}
	d := lerZip(t, sai, "word/document.xml")
	if !strings.Contains(d, "AAA") || !strings.Contains(d, "MEIO") || !strings.Contains(d, "BBB") {
		t.Fatalf("documento: %s", d)
	}
}

// FWJsonSerialize de Date() é a meia-noite UTC do dia (medido).
func TestLeva5JsonDataSemHora(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(FWJsonSerialize({Date()}) == FWJsonSerialize({SToD(DToS(Date()))}))
Return
`)
	if out != ".T." {
		t.Fatalf("saida %q", out)
	}
}

// X3Uso pela regra medida do X3_USADO de 120 posições.
func TestLeva5X3UsoMedido(t *testing.T) {
	grupo := "x       "
	naoUsado := strings.Repeat(grupo, 15)
	usado := strings.Repeat(grupo, 14) + "x xx    "
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(X3Uso("`+usado+`")) + cValToChar(X3Uso("`+naoUsado+`")) + cValToChar(X3Uso("")))
Return
`)
	if out != ".T..F..F." {
		t.Fatalf("saida %q", out)
	}
}

// X3_VALID inválido é erro capturável, não validação que aceita tudo.
func TestLeva5AvSX3ValidInvalido(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_PICTURE TEXT, X3_VALID TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1','01','A1_COD','C',6,0,'Codigo','@!','Vazio( .And.')")
    Try
        AvSX3("A1_COD")
        ConOut("sem erro")
    Catch oErr
        ConOut("capturado")
    EndTry
Return
`)
	if out != "capturado" {
		t.Fatalf("saida %q", out)
	}
}
