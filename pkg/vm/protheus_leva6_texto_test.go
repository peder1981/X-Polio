package vm

import "testing"

// Valores esperados medidos no Protheus real (sondas XP6TXA..XP6TXD).

func TestLeva6TextoRetAsc(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut("[" + RetAsc("5",3,.T.) + "]")
    ConOut("[" + RetAsc("12",5,.T.) + "]")
    ConOut("[" + RetAsc("ABC",6,.T.) + "]")
    ConOut("[" + RetAsc(5,3,.T.) + "]")
    ConOut("[" + RetAsc("",3,.T.) + "]")
    ConOut("[" + RetAsc("ABC",6,.F.) + "]")
    ConOut("[" + RetAsc("1234",2,.F.) + "]")
    ConOut("[" + RetAsc("1234",6,.F.) + "]")
    ConOut("[" + RetAsc("5",5,.F.) + "]")
    ConOut("[" + RetAsc(12.5,6,.T.) + "]")
Return
`)
	want := "[005]\n[00012]\n[000ABC]\n[005]\n[000]\n[101112]\n[12]\n[001234]\n[00005]\n[0012.5]"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoArrTokStr(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(ARRTOKSTR({"a","b","c"}, ","))
    ConOut(ARRTOKSTR({"a","b"}))
    ConOut("[" + ARRTOKSTR({}, ",") + "]")
    ConOut(ARRTOKSTR({1,2}, ";"))
    ConOut(ARRTOKSTR({"a","b"}, ""))
Return
`)
	if want := "a,b,c\na|b\n[]\n1;2\nab"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoStrToArray(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aA := STRTOARRAY("a,,b", ",")
    Local aB := STRTOARRAY("a,b,", ",")
    Local aC := STRTOARRAY("", ",")
    ConOut(cValToChar(Len(aA)) + aA[1] + aA[2])
    ConOut(cValToChar(Len(aB)) + aB[1] + aB[2])
    ConOut(cValToChar(Len(aC)) + "[" + aC[1] + "]")
Return
`)
	if want := "2ab\n2ab\n1[]"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoIsNumericInscSpace(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(ISNUMERIC("123")) + cValToChar(ISNUMERIC("12a")) + cValToChar(ISNUMERIC("")) + cValToChar(ISNUMERIC(" 1 ")))
    ConOut(cValToChar(ISNUMERIC("-1.5")) + cValToChar(ISNUMERIC("1,5")) + cValToChar(ISNUMERIC("1 2")) + cValToChar(ISNUMERIC(5)))
    ConOut("[" + INCSPACE("ab",5) + "]")
    ConOut("[" + INCSPACE("abcdefgh",3) + "]")
    ConOut("[" + INCSPACE("",2) + "]")
Return
`)
	if want := ".T..F..T..T.\n.F..F..F..T.\n[   ab]\n[abc]\n[  ]"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoHorasNumericas(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(HTOM("10:30")) + " " + cValToChar(HTOM("1:05")) + " " + cValToChar(HTOM("")))
    ConOut(cValToChar(SubHoras("10:00","02:30")) + " " + cValToChar(SubHoras("02:30","10:00")) + " " + cValToChar(SubHoras("10:00","")))
    ConOut(cValToChar(HoraToInt("10:30")) + " " + cValToChar(HoraToInt("10:15")) + " " + cValToChar(HoraToInt("")))
    ConOut(__TimeSum("10:30","01:45") + " " + __TimeSum("23:30","01:00"))
    ConOut(IncTime("10:30", 1.75))
    ConOut(cValToChar(FConvHr(10.5)) + " " + cValToChar(FConvHr(10.25)) + " " + cValToChar(FConvHr(10.999)) + " " + cValToChar(FConvHr(-1.5)))
Return
`)
	want := "630 65 0\n7.3 -7.3 10\n10.5 10.25 0\n12:15 24:30\n12:15:00\n10.3 10.15 10.6 0"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoDatas(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(Year2Str(SToD("20261221")) + " " + Year2Str(SToD("")) + " " + Year2Str(SToD("19991231")))
    ConOut(Month2Str(SToD("20260301")) + " " + Month2Str(SToD("")) + " " + Day2Str(SToD("20260301")) + " " + Day2Str(SToD("")))
    ConOut("[" + AnoMes(SToD("20261221")) + "][" + AnoMes(SToD("")) + "]")
    ConOut(DToS(UltimoDia(SToD("20260215"))) + " " + DToS(UltimoDia(SToD("20240215"))))
    ConOut(DToS(FirstYDate(SToD("20261221"))) + " " + DToS(FirstYDate(SToD(""))))
    ConOut(NOME_MES(12) + " " + NOME_MES(1))
    ConOut(DiaSemana(SToD("20261221")) + " " + DiaSemana(SToD("20260301")) + " [" + DiaSemana(SToD("")) + "]")
Return
`)
	want := "2026 0000 1999\n03 00 01 00\n[202612][      ]\n20260228 20240229\n20260101 20000101\nDezembro Janeiro\nSegunda Domingo [       ]"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva6TextoUtilidades(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cU := FWUUIDV4()
    ConOut(cValToChar(Len(cU)) + " " + cValToChar(Left(cU, 1) == Upper(Left(cU, 1))))
    ConOut("[" + StrTransf("abc", "@!") + "]")
    ConOut("[" + CleanSpecChar("a-b_c.d 1 @x" + Chr(9) + "'") + "]")
    ConOut("[" + CleanSpecChar("a" + Chr(1) + "b" + Chr(13) + "c") + "]")
    ConOut(ValType(Array2Str("abc")))
    ConOut("[" + Array2Str({"a"}) + "]")
    ConOut("[" + Array2Str({"ab","c"}) + "]")
    ConOut("[" + Array2Str({1.5}) + "]")
    ConOut("[" + Array2Str({}) + "]")
Return
`)
	want := "32 .T.\n[abc]\n[a-b_c.d 1 @x\t]\n[abc]\nC\n[A\x01\x00\x00\x00C\x01\x00\x00\x00a]\n[A\x02\x00\x00\x00C\x02\x00\x00\x00abC\x01\x00\x00\x00c]\n[A\x01\x00\x00\x00N\x11\x00\x00\x00              1.5]\n[A\x00\x00\x00\x00]"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}
