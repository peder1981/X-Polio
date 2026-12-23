package vm

import (
	"bytes"
	"strings"
	"testing"
)

// Valores medidos no AppServer 20.3.2.14 (funções de framework).
func TestProtheusFrameworkMedidas(t *testing.T) {
	src := `
User Function F1()
Local h := 0
Local m := 0
Local s := 0
Local x := ""
ConOut("1=" + CapitalAce("JOAO DA SILVA"))
ConOut("2=" + CapitalAce("maria dos santos ltda"))
ConOut("3=" + CapitalAce("EMPRESA DE ALIMENTOS S/A"))
ConOut("4=" + CapitalAce("JOSE  E   MARIA"))
ConOut("5=" + CapitalAce("aBC dEF"))
ConOut("6=" + CapitalAce("x D"))
ConOut("7=" + CapitalAce("DE MARIA"))
ConOut("8=" + CapitalAce("x d'avila"))
ConOut("9=" + CapitalAce(" x "))
ConOut("10=" + CapitalAce("x S.A."))
ConOut("11=" + CapitalAce("a/b c"))
ConOut("12=" + StrDelChr("abc,def;ghi", {",", ";"}))
ConOut("13=" + StrDelChr("abc", {"ab"}))
ConOut("14=" + StrDelChr("a,b", {",", "b"}))
ExtractTime("12:34:56", @h, @m, @s)
ConOut("15=" + cValToChar(h) + "," + cValToChar(m) + "," + cValToChar(s))
ConOut("16=" + cValToChar(ExtractTime("100:20:30", @h)))
ConOut("17=" + DwElapTime(CToD("01/01/24"), "10:00:00", CToD("01/01/24"), "12:30:15"))
ConOut("18=" + DwElapTime(CToD("01/01/24"), "10:00:00", CToD("01/03/24"), "09:00:00"))
ConOut("19=" + DwElapTime(CToD("01/03/24"), "10:00:00", CToD("01/01/24"), "09:00:00"))
ConOut("20=" + cValToChar(MsAscii("ABC")) + "," + cValToChar(MsAscii("")))
ConOut("21=" + cValToChar(__NoRound(2.999, 2)))
ConOut("22=" + ToXlsFormat(1234.5) + ToXlsFormat("a") + ToXlsFormat(.T.) + ToXlsFormat(Nil))
x := __SetPicture("AMERICAN")
ConOut("23=" + x + "," + __SetPicture())
Return
`
	vm := NewVM(compilarPrg(t, src), false)
	var out bytes.Buffer
	vm.SetOutputWriter(&out)
	if _, err := vm.Run(); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"1=Joao Da Silva", "2=Maria dos Santos Ltda", "3=Empresa de Alimentos S/A",
		"4=Jose  E   Maria", "5=Abc def", "6=X d", "7=De Maria", "8=X D'avila", "9=X",
		"10=X S.a.", "11=A/B C", "12=abcdefghi", "13=c", "14=a", "15=12,34,56", "16=100",
		"17=0000 02:30:15", "18=0059 23:00:00", "19=-061 23:00:00", "20=65,0", "21=2.99",
		`22="1234,5""a"".T."""`, "23=DEFAULT,AMERICAN",
	}
	got := strings.Split(strings.TrimSpace(out.String()), "\n")
	for i, w := range want {
		if i >= len(got) || strings.TrimSpace(got[i]) != w {
			g := ""
			if i < len(got) {
				g = got[i]
			}
			t.Errorf("linha %d: obtido %q, esperado %q", i+1, g, w)
		}
	}
}
