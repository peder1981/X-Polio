package vm

import (
	"strings"
	"testing"
)

// tlpp.ffunc(cFunction, [lAdvPLCompat]) -> lFound (TDN tlpp.ffunc()).
func TestLeva8cTlppFFunc(t *testing.T) {
	out, err := rodaFonte8c(t, `
namespace minha.lib

User Function Main()
  ConOut(tlpp.ffunc("minha.lib.funcao_com_nome_longo"))
  ConOut(tlpp.ffunc("minha.lib.funcao_com_nome_inexistente"))
  ConOut(tlpp.ffunc("minha.lib.U_Soma3"))
  ConOut(tlpp.ffunc("AllTrim"))
  ConOut(tlpp.ffunc("NaoExisteDeJeitoNenhum"))
  ConOut(tlpp.ffunc("U_SomaTresXYZ"))
  ConOut(tlpp.ffunc("U_SomaTresXYZ", .T.))
Return

User Function Soma3(a, b)
Return a + b

User Function SomaTresXX()
Return 0

Function funcao_com_nome_longo()
Return 1
`)
	if err != nil {
		t.Fatal(err)
	}
	if want := ".T.\n.F.\n.T.\n.T.\n.F.\n.F.\n.T."; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
}

// tlpp.call(cFunction, [xParms...]) (TDN tlpp.call()): nome com ou sem a
// chamada no texto; parâmetros passados vencem os do texto; @ chega por
// referência.
func TestLeva8cTlppCall(t *testing.T) {
	out, err := rodaFonte8c(t, `
namespace minha.lib

User Function Main()
  Local cRet := ""
  ConOut(tlpp.call("minha.lib.sua_funcao_com_nome_longo"))
  ConOut(tlpp.call("minha.lib.sua_funcao_com_nome_longo(7, 'ABC')"))
  ConOut(tlpp.call("minha.lib.sua_funcao_com_nome_longo(5, 'x')", 32, "Z"))
  ConOut(tlpp.call("minha.lib.U_Soma3", 2, 3))
  ConOut(tlpp.call("Upper", "abc"))
  tlpp.call("minha.lib.Devolve", @cRet)
  ConOut(cRet)
Return

User Function Soma3(a, b)
Return a + b

Function sua_funcao_com_nome_longo(n, c)
Return cValToChar(n) + "|" + cValToChar(c)

Function Devolve(cSaida)
  cSaida := "por referencia"
Return .T.
`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "|\n7|ABC\n32|Z\n5\nABC\npor referencia"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
	_, err = rodaFonte8c(t, `
User Function Main()
  tlpp.call("minha.lib.NaoHa", 1)
Return
`)
	if err == nil || !strings.Contains(err.Error(), "cannot find function MINHA.LIB.NAOHA in AppMap") {
		t.Fatalf("inexistente: erro = %v", err)
	}
}

// Classe tlpp.regex.Regex (TDN, exemplos da documentação).
func TestLeva8cRegex(t *testing.T) {
	out, err := rodaFonte8c(t, `
#include "tlpp-core.th"
using namespace tlpp.regex

User Function Main()
  Local o := Regex():New("^\d{3}\.?\d{3}\.?\d{3}\-?\d{2}$")
  Local cText := ""
  Local aSplit := {}
  Local r
  ConOut(o:fullMatch("111.222.333-44"))
  ConOut(o:fullMatch("111.222.333.444-55"))
  ConOut(o:getPattern())
  o := tlpp.regex.Regex():New("[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}")
  ConOut(o:partialMatch("TOTVS SA eh uma empresa 111.222.333-61 sediada em SP"))
  ConOut(o:fullMatch(123))
  ConOut(Empty(o:getError()))
  cText := "Meu 111.222.333-44"
  ConOut(o:insertAfter(@cText, " eh CPF."))
  ConOut(cText)
  cText := "Meu 111.222.333-44"
  o:insertBefore(@cText, "CPF eh ")
  ConOut(cText)
  cText := "O primeiro 111.222.333-44, o segundo 222.333.111-66 e o terceiro 444.333.111-77"
  o:insertAfter(@cText, " eh CPF", 2)
  ConOut(cText)
  ConOut(Regex():Matches("[A-Z]+", "ABCDEF"))
  ConOut(Regex():Matches("[A-Z]+", "A8CDEF"))
  ConOut(Regex():isCPF("333.222.111-00"))
  ConOut(Regex():isCPF("33W.222.111-00"))
  ConOut(Regex():isCNPJ("99.999.999/9999-99"))
  ConOut(Regex():isCNPJ("9W.999.999/9999-99"))
  ConOut(Regex():isEmail("teste@teste.com"))
  ConOut(Regex():isEmail("teste.com@"))
  ConOut(Regex():isPhone("(11) 99999-9999"))
  ConOut(Regex():isPhone("11) 99999-9999"))
  o := Regex():New("[A5]")
  cText := "123A a456 A789"
  o:ReplaceAll(@cText, "X")
  ConOut(cText)
  cText := "123A a456 A789"
  o:Remove(@cText, 2)
  ConOut(cText)
  cText := "123A a456 A789"
  o:Remove(@cText, 1, .T.)
  ConOut(cText)
  cText := "123A a456 A789"
  o:RemoveAll(@cText)
  ConOut(cText)
  cText := "1A2A3A"
  o:replace(@cText, "z", 2)
  ConOut(cText)
  o := Regex():New("\d+")
  ConOut(o:count("a123ab7@sgABDgdAbD1gf3ff"))
  o := Regex():New("[0-9]+")
  ConOut(o:IndexOf("abcde187xyz4789fafafsaf5"))
  ConOut(o:IndexOf("abcde187xyz4789fafafsaf5", 2))
  ConOut(o:IndexOf("abcde187xyz4789fafafsaf5", 3))
  ConOut(o:IndexOf("abcdexyz"))
  o := Regex():New("[A-Z]+")
  ConOut(o:beginsWith("Eram 8:00hs"))
  ConOut(o:endsWith("registro 11.222.333/4567-89"))
  ConOut(o:endsWith("final em MAIUSCULA"))
  o := tlpp.regex.Regex():New("[a-z]*mente")
  r := o:split("Esse texto sera corretamente dividido em duas partes ", @aSplit)
  ConOut(r)
  ConOut("'" + aSplit[1] + "'")
  ConOut("'" + aSplit[2] + "'")
  ConOut(o:getCaseSensitive())
  ConOut(o:getMultiline())
  ConOut(o:setPattern("b+"))
  ConOut(o:getPattern())
  ConOut(o:setPattern("(abc"))
  ConOut(Empty(o:getError()))
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		".T.", ".F.", `^\d{3}\.?\d{3}\.?\d{3}\-?\d{2}$`,
		".T.", ".F.", ".F.",
		".T.", "Meu 111.222.333-44 eh CPF.",
		"Meu CPF eh 111.222.333-44",
		"O primeiro 111.222.333-44 eh CPF, o segundo 222.333.111-66 eh CPF e o terceiro 444.333.111-77",
		".T.", ".F.", ".T.", ".F.", ".T.", ".F.", ".T.", ".F.", ".T.", ".F.",
		"123X a4X6 X789", "123 a46 A789", "123A a456 789", "123 a46 789", "1z2z3A",
		"4",
		"6", "12", "24", "0",
		".T.", ".F.", ".T.",
		".T.", "'Esse texto sera '", "' dividido em duas partes '",
		".T.", ".F.",
		".T.", "b+", ".F.", ".F.",
	}, "\n")
	if out != want {
		t.Fatalf("saída:\n%s\nquer:\n%s", out, want)
	}
}

// Asserts do ProBat (tlpp.probat, TDN "d - Asserts"): fora do PROBAT os
// valores só vão para o console; cada assert devolve .T. quando passa.
func TestLeva8cProbatAsserts(t *testing.T) {
	out, err := rodaFonte8c(t, `
#include "tlpp-core.th"
using namespace tlpp.probat

User Function Main()
  Local aR := {}
  Local o1 := JsonObject():New()
  Local o2 := JsonObject():New()
  o1:fromJson('{"key":"value"}')
  o2:fromJson('{"key":"value"}')
  AAdd(aR, assertEquals("str_test", "str_test", "iguais"))
  AAdd(aR, assertEquals(10, 11))
  AAdd(aR, assertNotEquals("a", "b"))
  AAdd(aR, assertTrue(.T.))
  AAdd(aR, assertTrue(1))
  AAdd(aR, assertFalse(.F.))
  AAdd(aR, assertGreater(100, 99))
  AAdd(aR, assertGreaterOrEqual(100, 100))
  AAdd(aR, assertLess(100, 101))
  AAdd(aR, assertLessOrEqual(100, 100))
  AAdd(aR, assertLess(100, 100))
  AAdd(aR, assertNil(, "nulo"))
  AAdd(aR, assertEmpty(""))
  AAdd(aR, assertEmpty(10))
  AAdd(aR, assertIsRegExFull("So tem letras", "[A-Za-z ]+"))
  AAdd(aR, assertIsRegExFull("123 letras", "[A-Za-z ]+"))
  AAdd(aR, assertIsRegExPartial("123 tem letras 456", "[A-Za-z ]+"))
  AAdd(aR, assertIsContained("str_test", "_"))
  AAdd(aR, assertVector({1, 2, 3, "4", Nil, 6}, {1, 2, 3, "4", Nil, 6}))
  AAdd(aR, assertVector({1, 2, "3", Nil}, {1, 2, "3", 4}))
  AAdd(aR, tlpp.probat.assertVector({}, {}, "vazios"))
  AAdd(aR, assertJson(o1, o2))
  AAdd(aR, assertJson(o1, '{"key":"value"}'))
  AAdd(aR, assertJson(o1, '{"key":"value_1"}'))
  AAdd(aR, assertOK("positivo"))
  AAdd(aR, assertError("negativo"))
  AAdd(aR, assertWarning("aviso"))
  AAdd(aR, assertHasErrorLog("U_ComErro()", "cannot find function NAOEXISTEXYZ"))
  AAdd(aR, assertHasErrorLog("U_SemErro()", "qualquer"))
  AAdd(aR, assertNoHasErrorLog("U_SemErro()", ""))
  AAdd(aR, assertNoHasErrorLog("U_ComErro()", ""))
  ConOut("R:" + ArrTokStr(aR))
Return

Static Function ArrTokStr(a)
  Local c := ""
  Local i
  For i := 1 To Len(a)
    c += If(a[i], "T", "F")
  Next
Return c

User Function ComErro()
  Local nI := 1
  nI := NaoExisteXYZ()
Return .T.

User Function SemErro()
Return .T.
`)
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(out, "\n")
	last := linhas[len(linhas)-1]
	if want := "R:TFTTFTTTTTFTTFTFTTTFTTTFTFTTFTF"; last != want {
		t.Fatalf("resultados = %q, quer %q\nconsole:\n%s", last, want, out)
	}
	if !strings.Contains(out, "iguais") || !strings.Contains(out, "aviso") {
		t.Fatalf("console sem as descrições:\n%s", out)
	}
}
