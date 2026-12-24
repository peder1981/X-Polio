package vm

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// rodaLeva5Impr roda o fonte e devolve a saída e a VM (para inspecionar o
// estado de impressão antiga).
func rodaLeva5Impr(t *testing.T, src string) (string, *VM) {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { eng.Close() })
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String()), v
}

func TestLeva5ImprRelatorioAntigo(t *testing.T) {
	out, v := rodaLeva5Impr(t, `
User Function T()
    Local a
    Impr("linha um")
    Impr("linha dois", "C")
    ConOut(cValToChar(PRow()))
    ConOut(__PrtThinLine())
    ConOut("[" + AvalImp(132) + "]")
    a := ReadDriver()
    ConOut(cValToChar(ValType(a)) + cValToChar(Len(a) > 0) + "[" + a[1] + "]")
    Impr("fim", "F")
Return
`)
	l := strings.Split(out, "\n")
	if l[0] != "1" {
		t.Fatalf("PRow = %q", l[0])
	}
	if l[1] != strings.Repeat("-", 132) {
		t.Fatalf("linha fina = %q", l[1])
	}
	if l[2] != "[]" || l[3] != "A.T.[]" {
		t.Fatalf("saida %q", out)
	}
	if v.legacyPrn == nil || len(v.legacyPrn.page) != 0 {
		t.Fatalf("Impr F deveria fechar a página")
	}
}

func TestLeva5ImprPagina(t *testing.T) {
	_, v := rodaLeva5Impr(t, `
User Function T()
    Impr("a")
    Impr("b")
Return
`)
	p := v.legacyPrn.page
	if len(p) != 2 || p[0] != "a" || p[1] != "b" {
		t.Fatalf("pagina = %q", p)
	}
}

func docxMinimo(t *testing.T, path, ct string) {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	add := func(n, c string) {
		w, _ := zw.Create(n)
		w.Write([]byte(c))
	}
	add("[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Override PartName="/word/document.xml" ContentType="`+ct+`"/></Types>`)
	add("_rels/.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="x" Target="word/document.xml"/></Relationships>`)
	add("word/document.xml", `<?xml version="1.0"?><w:document xmlns:w="w"><w:body>`+
		`<w:p><w:fldSimple w:instr=" DOCVARIABLE cNome \* MERGEFORMAT "><w:r><w:t>X</w:t></w:r></w:fldSimple></w:p>`+
		`<w:p><w:r><w:rPr><w:b/></w:rPr><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve"> DOCVARIABLE </w:instrText></w:r><w:r><w:instrText>cCidade</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>Y</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`+
		`<w:p><w:fldSimple w:instr=" DOCVARIABLE cNaoSetada "><w:r><w:t>Z</w:t></w:r></w:fldSimple></w:p>`+
		`</w:body></w:document>`)
	zw.Close()
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lerZip(t *testing.T, path, nome string) string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == nome {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			r.Close()
			return string(b)
		}
	}
	t.Fatalf("sem %s", nome)
	return ""
}

func TestLeva5OLEWord(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "modelo.dotx")
	sai := filepath.Join(dir, "saida.docx")
	docxMinimo(t, mod, "application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml")
	rodaLeva5Impr(t, `
User Function T()
    Local h := OLE_CreateLink()
    OLE_SetPropertie(h, 1, .T.)
    OLE_NewFile(h, "`+mod+`")
    OLE_SetDocumentVar(h, "cNome", "Ana & <Cia>")
    OLE_SetDocumentVar(h, "cCidade", "Sao Paulo")
    OLE_UpdateFields(h)
    OLE_SaveAsFile(h, "`+sai+`")
    OLE_CloseFile(h)
    OLE_CloseLink(h)
Return
`)
	d := lerZip(t, sai, "word/document.xml")
	if !strings.Contains(d, "Ana &amp; &lt;Cia&gt;") || !strings.Contains(d, "Sao Paulo") {
		t.Fatalf("variaveis nao substituidas: %s", d)
	}
	if strings.Contains(d, "cNome") || strings.Contains(d, "cCidade") || strings.Contains(d, ">X<") || strings.Contains(d, ">Y<") {
		t.Fatalf("campo sobrou: %s", d)
	}
	if !strings.Contains(d, "cNaoSetada") {
		t.Fatalf("campo sem valor deveria ficar: %s", d)
	}
	if !strings.Contains(d, "<w:b/>") {
		t.Fatalf("formatacao do campo perdida: %s", d)
	}
	ct := lerZip(t, sai, "[Content_Types].xml")
	if !strings.Contains(ct, "wordprocessingml.document.main+xml") || strings.Contains(ct, "template.main") {
		t.Fatalf("content-types = %s", ct)
	}
}

func TestLeva5OLEErros(t *testing.T) {
	dir := t.TempDir()
	dot := filepath.Join(dir, "velho.dot")
	os.WriteFile(dot, []byte{0xD0, 0xCF, 0x11, 0xE0, 0, 0, 0, 0}, 0o644)
	out, _ := rodaLeva5Impr(t, `
User Function T()
    Local h := OLE_CreateLink()
    Local oE
    Try
        OLE_NewFile(h, "`+dot+`")
    Catch oE
        ConOut("dot")
    EndTry
    Try
        OLE_ExecuteMacro(h, "M")
    Catch oE
        ConOut("macro")
    EndTry
    Try
        OLE_NewFile(h, "`+filepath.Join(dir, "naoexiste.docx")+`")
    Catch oE
        ConOut("falta")
    EndTry
Return
`)
	if out != "dot\nmacro\nfalta" {
		t.Fatalf("saida %q", out)
	}
}

// OLE_SaveFile grava sobre o arquivo aberto (OLE_OpenFile) ou o último
// OLE_SaveAsFile; documento novo de modelo, sem nome, dá erro (gravar sobre
// o modelo o destruiria). OLE_Initialize não faz nada sem o Word.
func TestOLESaveFileEInitialize(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "carta.docx")
	mod := filepath.Join(dir, "modelo.dotx")
	docxMinimo(t, doc, "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml")
	docxMinimo(t, mod, "application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml")
	antes, _ := os.ReadFile(mod)
	out, _ := rodaLeva5Impr(t, `
User Function T()
    Local h := OLE_CreateLink(), oE
    OLE_Initialize(h)
    OLE_OpenFile(h, "`+doc+`")
    OLE_SetDocumentVar(h, "cNome", "Bia")
    OLE_UpdateFields(h)
    OLE_SaveFile(h)
    OLE_CloseFile(h)
    OLE_NewFile(h, "`+mod+`")
    Begin Sequence
        OLE_SaveFile(h)
    Recover Using oE
        ConOut("E " + oE:Description)
    End Sequence
    OLE_CloseLink(h)
Return
`)
	if !strings.Contains(lerZip(t, doc, "word/document.xml"), "Bia") {
		t.Fatal("OLE_SaveFile não gravou sobre o arquivo aberto")
	}
	if depois, _ := os.ReadFile(mod); !bytes.Equal(antes, depois) {
		t.Fatal("o modelo foi alterado")
	}
	if !strings.Contains(out, "E OLE_SaveFile: documento novo sem nome") {
		t.Fatalf("saída %q", out)
	}
}
