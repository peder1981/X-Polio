package vm

import (
	"strings"
	"testing"
)

// Valores medidos no Protheus real (ver leva5-medicoes.txt); d := SToD("20260215").

func TestLeva5DatasFuncoes(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local d := SToD("20260215")
    ConOut(MesExtenso(Month(d)))
    ConOut(MesExtenso(0))
    ConOut(MesAno(SToD("20260215")))
    ConOut(DToS(FirstDay(d)))
    ConOut(DToS(LastDate(d)))
    ConOut(DToS(DaySum(d, 20)))
    ConOut(DToS(DaySub(d, 20)))
    ConOut(DToS(MonthSum(SToD("20260131"), 1)))
    ConOut(DToS(MonthSub(SToD("20260331"), 1)))
    ConOut(DToS(YearSum(SToD("20240229"), 1)))
    ConOut(DToS(YearSub(SToD("20240229"), 1)))
    ConOut(cValToChar(DateDiffDay(SToD("20260101"), d)))
    ConOut(cValToChar(DateDiffDay(d, SToD("20260101"))))
    ConOut(cValToChar(DateDiffMonth(SToD("20260101"), d)))
    ConOut(cValToChar(DateDiffYear(SToD("20200101"), d)))
Return
`)
	esperado := []string{"Fevereiro", " ", "202602", "20260201", "20260228",
		"20260307", "20260126", "20260228", "20260228", "20250228", "20230228",
		"45", "45", "1", "6"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva5Extenso(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut("<" + Extenso(1234.56) + ">")
    ConOut("<" + Extenso(21, .T.) + ">")
    ConOut("<" + Extenso(1) + ">")
    ConOut("<" + Extenso(1000000) + ">")
    ConOut("<" + Extenso(0.5) + ">")
    ConOut("<" + Extenso(10, .F., 2) + ">")
Return
`)
	esperado := []string{
		"< UM MIL, DUZENTOS E TRINTA E QUATRO REAIS E CINQUENTA E SEIS CENTAVOS>",
		"< VINTE E UM>", "< UM REAL>", "< UM MILHAO DE REAIS>", "< CINQUENTA CENTAVOS>", "< DEZ DOLARES>"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva5Modulo11(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(Modulo11("123456789"))
    ConOut(Modulo11("0"))
    ConOut(Modulo11("00000000001"))
Return
`)
	esperado := []string{"7", "0", "9"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída %q, esperado %q", got, esperado)
	}
}

func TestLeva5Utilitarios(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(ValType(MsDate()))
    ConOut(cValToChar(AlwaysTrue()))
    ConOut(cValToChar(AlwaysFalse()))
    ConOut(Transf(12.5, "@E 999.99"))
    ConOut(Replic("ab", 3))
Return
`)
	esperado := []string{"D", ".T.", ".F.", " 12,50", "ababab"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída %q, esperado %q", got, esperado)
	}
}

// Valores da segunda medição no Protheus real (revisão da leva 5).
func TestLeva5DatasMedicao2(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut("x" + Extenso(1200) + "|" + Extenso(1001000) + "|" + Extenso(2500000) + "|" + Extenso(1100))
    ConOut(Extenso(100) + "|" + Extenso(101) + "|[" + Extenso(0) + "]|[" + Extenso(-5) + "]|" + Extenso(0.01))
    ConOut(Extenso(1000000000000000) + "|" + Extenso(1000000000) + "|" + Extenso(2000001) + "|" + Extenso(10, .F., 3) + "|" + Extenso(2.5, .T.))
    ConOut(Extenso(1234.56))
    ConOut(Modulo11("6") + Modulo11("123456789", 2, 7) + Modulo11("123456789", 2, 9) + cValToChar(Modulo11("12A4")))
    ConOut(MesExtenso(3) + MesExtenso("03") + MesExtenso(12))
    ConOut(cValToChar(DateDiffMonth(SToD("20260131"), SToD("20260228"))) + cValToChar(DateDiffYear(SToD("20240229"), SToD("20250228"))))
Return
`)
	want := "x UM MIL E DUZENTOS REAIS| UM MILHAO E UM MIL REAIS| DOIS MILHOES E QUINHENTOS MIL REAIS| UM MIL E CEM REAIS\n" +
		" CEM REAIS| CENTO E UM REAIS|[]|[]| UM CENTAVO\n" +
		"  REAIS| UM BILHAO DE REAIS| DOIS MILHOES E UM REAIS| DEZ REAIS| DOIS\n" +
		" UM MIL, DUZENTOS E TRINTA E QUATRO REAIS E CINQUENTA E SEIS CENTAVOS\n" +
		"027.F.\n" +
		"MarcoMarcoDezembro\n" +
		"10"
	if out != want {
		t.Fatalf("saida\n%q\nesperado\n%q", out, want)
	}
}
