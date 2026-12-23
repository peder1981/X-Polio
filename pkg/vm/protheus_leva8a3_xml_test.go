package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CREATE ... XMLSTRING/XMLFILE, SAVE ... XMLSTRING/XMLFILE e DELETENODE
// chamam as funções do xmlxfun.ch (antes o parser descartava tudo).
func TestLeva8a3DslXml(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "a.xml")
	if err := os.WriteFile(arq, []byte(`<doc><it n="1">um</it></doc>`), 0o644); err != nil {
		t.Fatal(err)
	}
	saida := filepath.Join(dir, "s.xml")
	out := rodaComBanco(t, "#include \"xmlxfun.ch\"\n"+`
User Function T()
    Local oXml, cTxt := "", cX := "<lista><item>a</item><vazio/></lista>"
    CREATE oXml XMLSTRING cX SETASARRAY _LISTA:_ITEM
    ConOut(ValType(oXml:_LISTA:_ITEM) + cValToChar(Len(oXml:_LISTA:_ITEM)) + oXml:_LISTA:_ITEM[1]:TEXT + cValToChar(XMLError()))
    SAVE oXml:_LISTA XMLSTRING cTxt
    ConOut(cTxt)
    DELETENODE "_LISTA:_VAZIO" ON oXml
    ConOut(cValToChar(Type("oXml:_LISTA:_VAZIO") == "U") + cValToChar(XmlChildCount(oXml:_LISTA)))
    CREATE oXml XMLSTRING "<a><b>" 
    ConOut(ValType(oXml) + cValToChar(XMLError()))
    CREATE oXml XMLFILE "`+arq+`"
    ConOut(oXml:_DOC:_IT:_N:TEXT + oXml:_DOC:_IT:TEXT)
    SAVE oXml:_DOC XMLFILE "`+saida+`"
    CREATE oXml XMLFILE "`+filepath.Join(dir, "nao.xml")+`"
    ConOut(ValType(oXml) + cValToChar(XMLError()))
Return
`)
	want := "A1a0\n<item>a</item><vazio></vazio>\n.T.1\nU3\n1um\nU1"
	if out != want {
		t.Fatalf("saída %q\nquero %q", out, want)
	}
	b, err := os.ReadFile(saida)
	if err != nil || !strings.Contains(string(b), `n="1"`) {
		t.Fatalf("XMLFILE gravado: %q %v", b, err)
	}
}

// WEB EXTENDED INIT/END é um If APWExInit(@cHtml, cStart) ... EndIf: a
// função de início que devolve uma página substitui o bloco.
func TestLeva8a3WebExtended(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(U_Pag(.T.))
    ConOut(U_Pag(.F.))
Return

User Function Pag(lLogado)
    Local cHtml
    Private lOk := lLogado
    WEB EXTENDED INIT cHtml START "U_Ini"
        cHtml := "conteudo"
    WEB EXTENDED END
Return cHtml

User Function Ini()
Return IIf(lOk, "", "login")
`)
	if out != "conteudo\nlogin" {
		t.Fatalf("saída %q", out)
	}
}

// ADDITEM/ADDNODE (semântica não documentada): erro explícito, não silêncio.
func TestLeva8a3AddNodeErroExplicito(t *testing.T) {
	_, err := rodaComBancoErr(t, "#include \"xmlxfun.ch\"\n"+`
User Function T()
    Local oXml
    CREATE oXml XMLSTRING "<a><b>1</b></a>"
    ADDNODE oXml:_A NODE "_C" ON oXml
Return
`)
	if err == nil || !strings.Contains(err.Error(), "ADDNODE") {
		t.Fatalf("esperava erro do ADDNODE, veio %v", err)
	}
}
