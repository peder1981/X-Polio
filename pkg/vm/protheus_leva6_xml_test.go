package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Valores esperados medidos no Protheus real (sondas XP6XML1..XP6XML9).

func TestLeva6XmlParserAtributosERepetidos(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local cE := "x"
    Local cA := ""
    Local oX := XmlParser('<raiz a="1" b="x&amp;y"><it id="1">A</it><out>Z</out><it id="2">B</it><vz/><nest><it>n</it></nest></raiz>', "_", @cE, @cA)
    Local nI := 0
    Local xF := Nil
    ConOut("[" + cE + "]")
    ConOut(oX:_RAIZ:_A:TEXT + " " + oX:_RAIZ:_A:TYPE + " " + oX:_RAIZ:_A:REALNAME)
    ConOut(oX:_RAIZ:_B:TEXT)
    ConOut(oX:_RAIZ:TYPE + " " + oX:_RAIZ:REALNAME)
    ConOut(ValType(oX:_RAIZ:_IT) + cValToChar(Len(oX:_RAIZ:_IT)) + ValType(oX:_RAIZ:_OUT) + ValType(oX:_RAIZ:_NEST:_IT))
    ConOut(oX:_RAIZ:_IT[2]:_ID:TEXT + oX:_RAIZ:_IT[1]:TEXT + oX:_RAIZ:_IT[2]:TEXT)
    ConOut(cValToChar(XmlChildCount(oX:_RAIZ)))
    For nI := 1 To XmlChildCount(oX:_RAIZ)
        xF := XmlGetChild(oX:_RAIZ, nI)
        If ValType(xF) == "A"
            ConOut(cValToChar(nI) + " A" + cValToChar(Len(xF)) + " " + xF[1]:REALNAME)
        Else
            ConOut(cValToChar(nI) + " " + xF:TYPE + " " + xF:REALNAME)
        EndIf
    Next
    ConOut(ValType(XmlChildEx(oX:_RAIZ, "_IT")) + ValType(XmlChildEx(oX:_RAIZ, "_A")) + ValType(XmlChildEx(oX:_RAIZ, "_it")))
Return
`, "[]", "1 ATT a", "x&#38;y", "NOD raiz", "A2OO", "2AB", "6",
		"1 ATT a", "2 ATT b", "3 A2 it", "4 NOD out", "5 NOD vz", "6 NOD nest", "AOU")
}

func TestLeva6XmlParserNomesETexto(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local cE := ""
    Local cA := ""
    Local oX := XmlParser('<?xml version="1.0"?><ns:r xmlns:ns="urn:x" ns:q="v"><ns:c>t&lt;1&gt; &quot;q&quot;</ns:c><c>  esp  </c></ns:r>', "_", @cE, @cA)
    ConOut(oX:_NS_R:_NS_C:REALNAME + "|" + oX:_NS_R:_NS_C:TEXT)
    ConOut("[" + oX:_NS_R:_C:TEXT + "]")
    ConOut(oX:_NS_R:_XMLNS_NS:TEXT + " " + oX:_NS_R:_NS_Q:TEXT + " " + oX:_NS_R:_NS_Q:REALNAME)
    oX := XmlParser('<r>a<x>1</x>b<x>2</x>c<d>p<!-- c -->q<![CDATA[ z ]]>w</d>' + Chr(10) + '  </r>', "_", @cE, @cA)
    ConOut("[" + StrTran(oX:_R:TEXT, Chr(10), "{LF}") + "] " + ValType(oX:_R:_X) + " [" + oX:_R:_D:TEXT + "]")
    oX := XmlParser('<r><a-b>1</a-b><c.d>2</c.d><e:f>3</e:f></r>', "X", @cE, @cA)
    ConOut(oX:_R:_A_B:TEXT + oX:_R:_C_D:TEXT + oX:_R:_E_F:TEXT)
    oX := XmlParser('<r a="1"><a>2</a></r>', "_", @cE, @cA)
    ConOut(ValType(oX:_R:_A) + cValToChar(Len(oX:_R:_A)) + oX:_R:_A[1]:TYPE + oX:_R:_A[2]:TYPE + cValToChar(XmlChildCount(oX:_R)))
    oX := XmlParser('<r><text>1</text></r>', "_", @cE, @cA)
    ConOut(oX:_R:_TEXT:TEXT + "[" + oX:_R:TEXT + "]")
    oX := XmlParser('<r a="1&#10;2&lt;3&amp;lt;&quot;">&amp;lt; &#38; &#x41;&#233;</r>', "_", @cE, @cA)
    ConOut(StrTran(oX:_R:_A:TEXT, Chr(10), "{LF}") + "|" + oX:_R:TEXT)
    oX := XmlParser('  <?xml version="1.0"?><!DOCTYPE r><!-- c --><r a=" v  w "/>', "_", @cE, @cA)
    ConOut(ValType(oX) + "[" + oX:_R:_A:TEXT + "]")
Return
`, "ns:c|t<1> \"q\"", "[  esp  ]", "urn:x v ns:q", "[abc{LF}  ] A [pq z w]", "123", "A2ATTNOD1",
		"1[]", "1{LF}2<3&#38;lt;\"|&lt; & A\u00e9", "O[ v  w ]")
}

func TestLeva6XmlParserErros(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local cE := ""
    Local cA := ""
    Local oX := Nil
    oX := XmlParser('<r><a>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "] [" + cA + "]")
    oX := XmlParser('abc', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "]")
    oX := XmlParser('', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + cE + "]")
    oX := XmlParser('<a/><b/>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "] " + ValType(oX:_A))
    oX := XmlParser('<a></b>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "]")
    oX := XmlParser('<a x="1" x="2"/>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "]")
    oX := XmlParser('<a>&foo;</a>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "]")
    oX := XmlParser('<r><1a>1</1a></r>', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + StrTran(cE, Chr(10), "|") + "]")
    oX := XmlParserFile('/nao/existe/xp6.xml', "_", @cE, @cA)
    ConOut(ValType(oX) + " [" + Left(cE, 18) + "]")
Return
`, "U [Premature end of data in tag a line 1|] []",
		"U [Start tag expected, '<' not found|]",
		"U []",
		"O [Extra content at the end of the document|] O",
		"U [Opening and ending tag mismatch: a line 0 and b|]",
		"U [Attribute x redefined|]",
		"U [Entity 'foo' not defined|]",
		"U [xmlParseStartTag: invalid element name|]",
		"U [File not found : /]")
}

func TestLeva6XmlNode2Arr(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local cE := ""
    Local cA := ""
    Local oX := XmlParser('<r a="1"><l>x</l><m>1</m><m>2</m></r>', "_", @cE, @cA)
    Local oN := Nil
    ConOut(cValToChar(XmlNode2Arr(oX:_R:_L, "_ZZ")) + ValType(oX:_R:_L))
    ConOut(cValToChar(XmlNode2Arr(oX:_R:_L, "_l")) + ValType(oX:_R:_L) + cValToChar(Len(oX:_R:_L)) + oX:_R:_L[1]:TEXT)
    ConOut(cValToChar(XmlNode2Arr(oX:_R:_L, "_L")) + cValToChar(XmlNode2Arr(oX:_R:_M, "_M")))
    ConOut(cValToChar(XmlNode2Arr(oX:_R:_A, "_A")) + ValType(oX:_R:_A) + cValToChar(XmlChildCount(oX:_R)))
    oX := XmlParser('<r><l>1</l></r>', "_", @cE, @cA)
    oN := oX:_R:_L
    ConOut(cValToChar(XmlNode2Arr(@oN, "_L")) + ValType(oN) + ValType(oX:_R:_L))
    ConOut(cValToChar(XmlNode2Arr("abc", "_L")) + cValToChar(XmlNode2Arr(Nil, "_L")))
Return
`, ".F.O", ".T.A1x", ".F..F.", ".T.A3", ".T.OA", ".F..F.")
}

func TestLeva6XmlSaveStr(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local cE := ""
    Local cA := ""
    Local oX := XmlParser('<r a="1"><it id="1">A &lt; B</it><vz/><c><![CDATA[<k>]]></c><n><m>t</m></n><it id="2">B</it></r>', "_", @cE, @cA)
    ConOut(XmlSaveStr(oX:_R, .F.))
    ConOut(XmlSaveStr(oX:_R))
    ConOut(XmlSaveStr(oX:_R:_N, .F.))
    ConOut("[" + XmlSaveStr(oX:_R:_N) + "]")
    ConOut(XmlSaveStr(oX:_R:_IT, .F.))
    ConOut(XmlSaveStr(oX:_R:_IT[2], .F.))
    ConOut(XmlSaveStr(oX:_R:_A, .F.))
    oX := XmlParser('<r><a>1</a></r>', "_", @cE, @cA)
    oX:_R:_A:TEXT := "novo <&> " + Chr(34) + "q" + Chr(34)
    ConOut(XmlSaveStr(oX:_R, .F.))
    oX := XmlParser('<r>x<a>1</a>y<b/>z</r>', "_", @cE, @cA)
    ConOut(XmlSaveStr(oX:_R, .F.))
    oX := XmlParser('<r><a>1</a><b>2</b><a>3</a></r>', "_", @cE, @cA)
    ConOut(XmlSaveStr(oX:_R, .F.))
    oX := XmlParser('<ns:r xmlns:ns="urn:x"><ns:c>1</ns:c></ns:r>', "_", @cE, @cA)
    ConOut(XmlSaveStr(oX:_NS_R, .F.))
    ConOut(XmlSaveStr(oX:_NS_R, .T.))
    oX := XmlParser('<r x="1">txt</r>', "_", @cE, @cA)
    ConOut("[" + XmlSaveStr(oX:_R) + "]")
Return
`, `<r a="1"><it id="1">A &lt; B</it><it id="2">B</it><vz></vz><c>&lt;k&gt;</c><n><m>t</m></n></r>`,
		` a="1"><it id="1">A &lt; B</it><it id="2">B</it><vz></vz><c>&lt;k&gt;</c><n><m>t</m></n>`,
		`<n><m>t</m></n>`, `[<m>t</m>]`,
		`<it id="1">A &lt; B</it><it id="2">B</it>`, `<it id="2">B</it>`, `<a>1</a>`,
		`<r><a>novo &lt;&amp;&gt; &quot;q&quot;</a></r>`,
		`<r><a>1</a><b></b>xyz</r>`, `<r><a>1</a><a>3</a><b>2</b></r>`,
		`<ns:r xmlns:ns="urn:x"><ns:c>1</ns:c></ns:r>`, ` xmlns:ns="urn:x"><ns:c>1</ns:c>`, `[ x="1"]`)
}

func TestLeva6XmlFInfo(t *testing.T) {
	l6sisSaida(t, leva6UsuarioBase+`
User Function T()
    Local aI := {"x"}
    Local lR := .F.
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Base6U()
    lR := FInfo(@aI, "01")
    ConOut(cValToChar(lR) + cValToChar(Len(aI)) + "[" + aI[1] + "][" + aI[2] + "]" + ValType(aI[15]) + cValToChar(Len(aI[3])) + cValToChar(Len(aI[6])) + cValToChar(Len(aI[8])) + cValToChar(Len(aI[13])))
    aI := {}
    lR := FInfo(@aI, "ZZ")
    ConOut(cValToChar(lR) + cValToChar(Len(aI)) + "[" + aI[1] + "]")
    aI := Nil
    lR := FInfo(@aI)
    ConOut(cValToChar(lR) + ValType(aI) + cValToChar(Len(aI)))
    aI := {}
    lR := FInfo(@aI, "")
    ConOut(cValToChar(lR) + cValToChar(Len(aI)))
Return
`, ".T.29[MATRIZ                                   ][TESTE                                   ]N6021435",
		".F.29["+strings.Repeat(" ", 41)+"]", ".T.A29", ".T.29")
}

func TestLeva6XmlPrivates(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Private cPv := "main"
    L6xA()
    ConOut("main " + Type("cOwn") + Type("cNam") + cPv + Type("cNam2"))
Return

Static Function L6xA()
    Private cPv := "sa"
    L6xB()
    ConOut("A " + Type("cOwn") + Type("cNam") + cPv + Type("cNam2") + Type("cNam4"))
Return

Static Function L6xB()
    Local xR := _SetOwnerPrvt("cOwn", 11)
    ConOut(ValType(xR) + Type("cOwn") + cValToChar(cOwn))
    _SetNamedPrvt("cNam", 22, "L6XA")
    _SetNamedPrvt("cNam2", 33, "U_T")
    _SetNamedPrvt("cNam4", {1, 2}, "l6xa")
    ConOut(Type("cNam") + Type("cNam2") + Type("cNam4"))
    _SetOwnerPrvt("cPv", "sb")
    ConOut(cPv)
    _SetNamedPrvt("cPv", "viaNamed", "L6XA")
    ConOut(cPv)
    ConOut(ValType(_SetOwnerPrvt("", 1)))
    _SetOwnerPrvt("cOwn", 99)
    ConOut(cValToChar(cOwn))
Return
`, "UN11", "NNA", "sb", "viaNamed", "U", "99",
		"A NNviaNamedNA", "main UUmainN")
}

func TestLeva6XmlSetNamedPrvtSemFuncao(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local bOld := ErrorBlock({|e| Break(e)})
    Local oErr := Nil
    Begin Sequence
        _SetNamedPrvt("cNam3", 44, "ZZZ")
    Recover Using oErr
        ConOut(oErr:Description)
    End Sequence
Return
`)
	want := "_SetNamedPrvt : owner private environment not found"
	if len(out) < len(want) || out[:len(want)] != want {
		t.Fatalf("obtido %q", out)
	}
}

func TestLeva6XmlParserFileCP1252(t *testing.T) {
	dir := t.TempDir()
	cam := filepath.Join(dir, "a.xml")
	if err := os.WriteFile(cam, []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><r a=\"\xe7\">\xe9</r>"), 0o644); err != nil {
		t.Fatal(err)
	}
	l6sisSaida(t, `
User Function T()
    Local cE := "x"
    Local cA := ""
    Local oX := XmlParserFile("`+filepath.ToSlash(cam)+`", "_", @cE, @cA)
    ConOut(oX:_R:TEXT + oX:_R:_A:TEXT + "[" + cE + "]")
Return
`, "\u00e9\u00e7[]")
}
