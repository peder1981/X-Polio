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
