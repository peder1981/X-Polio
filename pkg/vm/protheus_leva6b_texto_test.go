package vm

import (
	"strings"
	"testing"
)

// Valores esperados medidos no Protheus real (sondas XP6T* da leva 6b).

func leva6bTextoConfere(t *testing.T, prog string, esperado []string) {
	t.Helper()
	out := rodaComBanco(t, prog)
	got := strings.Split(out, "\n")
	if strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva6bArray2StrStr2Array(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    Local cA := Array2Str({"a","bc"})
    Local aR
    ConOut(cValToChar(Len(cA)))
    ConOut(cValToChar(Asc(SubStr(cA, 2, 1))))
    ConOut(cValToChar(Asc(SubStr(cA, 7, 1))))
    ConOut(cValToChar(Len(Array2Str({}))))
    ConOut(Array2Str("abc"))
    ConOut(cValToChar(Len(Array2Str({1.5, 2}))))
    ConOut(cValToChar(Len(Array2Str({SToD("20260215"), CToD("")}))))
    ConOut(cValToChar(Len(Array2Str({.T., .F.}))))
    ConOut(cValToChar(Len(Array2Str({Nil, "x"}))))
    ConOut(cValToChar(Len(Array2Str({{}, {1}}))))
    aR := Str2Array(Array2Str({"a", 1.5, -3, .T., SToD("20260215"), CToD(""), Nil, {"x", 2}, ""}))
    ConOut(cValToChar(Len(aR)))
    ConOut(aR[1] + "|" + cValToChar(aR[2]) + "|" + cValToChar(aR[3]) + "|" + cValToChar(aR[4]) + "|" + DToS(aR[5]) + "|" + DToS(aR[6]) + "|" + ValType(aR[7]))
    ConOut(aR[8][1] + cValToChar(aR[8][2]) + "|" + cValToChar(Len(aR[9])))
    ConOut(cValToChar(Len(Str2Array(Array2Str({Replicate("x", 300)}))[1])))
    ConOut(cValToChar(Len(Str2Array(Array2Str(Array(260, "a"))))))
    ConOut(ValType(Str2Array("")) + ValType(Str2Array("abc")) + ValType(Str2Array("x")))
    ConOut(cValToChar(Len(Str2Array("A   C   abc"))))
    ConOut(cValToChar(Len(Str2Array("A   "))))
    ConOut(Str2Array("A" + Chr(1) + "   C" + Chr(1) + "   z")[1])
    ConOut(Str2Array("A" + Chr(2) + "   C" + Chr(1) + "   z")[1])
    ConOut(Str2Array("A" + Chr(1) + "   C" + Chr(5) + "   z")[1])
    ConOut(cValToChar(Len(Str2Array("A" + Chr(1) + "   X" + Chr(1) + "   z"))))
Return
`, []string{"18", "2", "1", "5", "U", "47", "31", "17", "12", "35", "9",
		"a|1.5|-3|.T.|20260215|        |U", "x2|0", "300", "260", "UUU", "0", "0", "z", "z", "z", "0"})
}

func TestLeva6bFmtLin(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    Local nL := 5
    ConOut("<" + FmtLin({"ab","cd"}, "|  ##  |  ####  |", , , @nL) + ">" + cValToChar(nL))
    ConOut("<" + FmtLin({"abcdef"}, "|##|", , , @nL) + ">")
    ConOut("<" + FmtLin({12.5}, "|######|", "@E 999.99", , @nL) + ">")
    ConOut("<" + FmtLin({"x","y","z"}, "#|#", , , @nL) + ">")
    ConOut("<" + FmtLin({Nil,1,SToD("20260215"),.T.}, "#|#|##########|#", , , @nL) + ">")
    ConOut("<" + FmtLin({"a"}, "abc", , , @nL) + ">")
    ConOut("<" + FmtLin({"a"}, "", , , @nL) + ">")
    ConOut("<" + FmtLin({123456789.5}, "#", , , @nL) + ">")
    ConOut("<" + FmtLin({-5}, "#", , , @nL) + ">")
    ConOut("<" + FmtLin({1234.5}, "####################", , , @nL) + ">")
    ConOut("<" + FmtLin({SToD("20260215")}, "#", , , @nL) + ">")
    ConOut("<" + FmtLin({"ab"}, "xx#yy", , , @nL) + ">")
    ConOut("<" + FmtLin({"ab"}, "#####", , , @nL) + ">")
    ConOut("<" + FmtLin({.T.}, "###", , , @nL) + ">")
    ConOut("<" + FmtLin({SToD("20260215")}, "#############", , , @nL) + ">")
    ConOut("<" + FmtLin({-1.5}, "#####################", , , @nL) + ">")
    ConOut("<" + FmtLin({12}, "##", , , @nL) + ">")
    ConOut(cValToChar(FmtLin({}, "##", , , @nL) == Chr(177) + Chr(177)))
    nL := 2
    ConOut(cValToChar(Len(FmtLin(, {"linha1","linha2"}, , , @nL))) + " " + cValToChar(nL))
Return
`, []string{"<|  AB  |  CD    |>6", "<|ABCDEF>", "<| 12,50|>", "<X|Y>",
		"< |          1,00>", "<abc>", "<>", "<123.456.789,50>", "<         -5,00>",
		"<            1.234,50>", "<15/02/26>", "<xxABy>", "<AB   >", "<.T.>",
		"<15/02/26     >", "<                -1,50>", "<         12,00>", ".T.", "2 4"})
}

func TestLeva6bDatasHoras(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    ConOut(cValToChar(Last_Day(SToD("20260215"))) + " " + cValToChar(Last_Day(SToD("20240215"))) + " " + cValToChar(Last_Day(SToD("20261231"))) + " " + cValToChar(Last_Day(SToD("19000228"))) + " " + cValToChar(Last_Day(SToD("21000215"))) + " " + cValToChar(Last_Day(SToD("20000215"))))
    ConOut(cValToChar(Ano(SToD("20260215"))) + " " + cValToChar(Ano(CToD(""))) + " " + cValToChar(Ano(SToD("19990101"))))
    ConOut(cValToChar(Hrs2Min("01:30")) + " " + cValToChar(Hrs2Min("00:00")) + " " + cValToChar(Hrs2Min("25:10")) + " " + cValToChar(Hrs2Min("")) + " " + cValToChar(Hrs2Min("01:30:45")) + " " + cValToChar(Hrs2Min("-01:30")) + " " + cValToChar(Hrs2Min("1:5")) + " " + cValToChar(Hrs2Min("100:00")) + " " + cValToChar(Hrs2Min("1.30")) + " " + cValToChar(Hrs2Min("01:75")) + " " + cValToChar(Hrs2Min("0130")))
    ConOut(cValToChar(Min2Hrs(90)) + " " + cValToChar(Min2Hrs(0)) + " " + cValToChar(Min2Hrs(-90)) + " " + cValToChar(Min2Hrs(1500)) + " " + cValToChar(Min2Hrs(90.5)) + " " + cValToChar(Min2Hrs(6000)) + " " + cValToChar(Min2Hrs(59)) + " " + cValToChar(Min2Hrs(61)) + " " + cValToChar(Min2Hrs(0.5)) + " " + cValToChar(Min2Hrs(1)))
    ConOut(DecTime("10:00:00", 1) + " " + DecTime("10:00:00", 1, 30) + " " + DecTime("10:00:00", 1, 30, 15) + " " + DecTime("00:30:00", 1) + " " + DecTime("10:00", 1) + " " + DecTime("", 1) + " " + DecTime("10:00:00") + " " + DecTime("10:00:00", -1) + " " + DecTime("10:00:00", 25) + " " + DecTime("10:00:00", 1.5) + " " + DecTime("23:59:59", 0, 0, 1) + " " + DecTime("10:00:00", 0, 90) + " " + DecTime("10:00:00", 0, 0, 3700) + " " + DecTime("10:00:00", 10) + " " + DecTime("10:00:00", 10, 0, 1) + " " + DecTime("abc", 1))
    ConOut(DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260102"), "10:30:00") + " " + DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260101"), "08:00:00") + " " + DifPeriodo(SToD("20260102"), "10:30:00", SToD("20260101"), "08:00:00") + " " + DifPeriodo(CToD(""), "08:00:00", SToD("20260101"), "09:15:00") + " " + DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260201"), "08:00:00") + " " + DifPeriodo(SToD("20260101"), "23:59:59", SToD("20260102"), "00:00:01") + " " + DifPeriodo(SToD("20260101"), "08:00:00", SToD("20270101"), "08:00:00") + " " + DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260101"), "") + " " + DifPeriodo(SToD("20260101"), "08:00:00"))
    ConOut(DiaExtenso(SToD("20260215")) + " " + DiaExtenso(SToD("20260216")) + " " + DiaExtenso(SToD("20260101")) + " <" + DiaExtenso(CToD("")) + ">")
    ConOut(DToS(GravaData(SToD("20260215"))) + " " + DToS(GravaData(SToD("20260215"), .T.)) + " " + GravaData(SToD("20260215"), .F.) + " " + GravaData(SToD("20260215"), .F., 4) + " " + GravaData(CToD(""), .F.))
    ConOut(GravaData(SToD("20260215"), .F., 0) + " " + GravaData(SToD("20260215"), .F., 2) + " " + GravaData(SToD("20260215"), .F., 3) + " " + GravaData(SToD("20260215"), .F., 5) + " " + GravaData(SToD("20260215"), .F., 6) + " " + GravaData(SToD("20260215"), .F., 7) + " " + GravaData(SToD("20260215"), .F., 8))
Return
`, []string{
		"28 29 31 28 28 29",
		"2026 0 1999",
		"90 0 1510 0 90 -90 110 6000 90 135 7800",
		"1.3 0 -1.3 25 1.305 100 0.59 1.01 0.005 0.01",
		"09:00:00 08:30:00 08:29:45 00:**:00 09:00:00 -1:00:00 10:00:00 11:00:00 -15:00:00 08:30:00 23:59:58 08:30:00 08:58:20 00:00:00 00:00:-1 -1:00:00",
		"26:30:00 0:00:00 -26:**:00 1104553:15:00 744:00:00 0:00:02 8760:00:00 -8:00:00 00:00:00",
		"Domingo Segunda Quinta <>",
		"20260215 20260215 150226 260215 000000",
		"20260215 021526 261502 15022026 02152026 20261502 20260215",
	})
}

func TestLeva6bPessoa(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    ConOut(PicPes("F") + " " + PicPes("J") + " " + PicPes("f") + " " + PicPes("") + " " + PicPes("F", .T.) + " " + PicPes("J", .T.))
    ConOut(RetPessoa("12345678901") + RetPessoa("12345678000199") + RetPessoa("") + RetPessoa("12345") + RetPessoa("12345678901   ") + RetPessoa("12345678000199  ") + RetPessoa("123456789012") + RetPessoa("1234567890123") + RetPessoa("123.456.789-01") + RetPessoa("12.345.678/0001-99") + "<" + RetPessoa("  12345678901") + ">" + RetPessoa(Replicate("1", 20)))
Return
`, []string{
		"@R 999.999.999-99%C @R 99.999.999/9999-99%C @R 99.999.999/9999-99%C @R 99.999.999/9999-99%C @R 999.999.999-99%C @R 99.999.999/9999-99%C",
		"FJFFFJFFJJ< >J",
	})
}

func TestLeva6bHorasExtras(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    ConOut(cValToChar(Hrs2Min("1:5:7")) + " " + cValToChar(Hrs2Min(" 01:30")) + " " + cValToChar(Hrs2Min("01:3")) + " " + cValToChar(Hrs2Min("1.5")) + " " + cValToChar(Hrs2Min("01:30 ")))
    ConOut(DecTime("10:00:00", 0, 0, 0.5) + " " + DecTime("10:30:00", 0.25) + " " + DecTime("100:00:00", 1) + " " + DecTime("10:00:00", 0, 0, 59) + " " + DecTime("10:00:00", 0, -30))
    ConOut(DiaExtenso(SToD("20260221")) + " " + DiaExtenso(SToD("20260217")) + " " + DiaExtenso(SToD("20260218")) + " " + DiaExtenso(SToD("20260220")))
    ConOut(DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260101"), "100:00:00") + " " + DifPeriodo(SToD("20260101"), "08:00:00", SToD("20260101"), "08:00:30"))
Return
`, []string{"110 90 90 110 90", "09:59:59 10:15:00 99:00:00 09:59:01 10:30:00", "Sabado Terca Quarta Sexta", "92:00:00 0:00:30"})
}

func TestLeva6bTira1(t *testing.T) {
	casos := [][2]string{
		{"000123", "000122"}, {"12345", "12344"}, {"", "0000000000"}, {"1", "0"}, {"  12  ", "  1199"},
		{"a1b1c1", "A1B1C0"}, {"1,5", "1,4"}, {"000100", "000099"}, {"000", "000"}, {"A", "9"},
		{"AB", "AA"}, {"a", "9"}, {"Z0", "Y9"}, {"1A", "19"}, {"0", "0"}, {"B", "A"}, {"10", "09"},
		{" ", "9"}, {"00", "00"}, {"9A", "99"}, {"AA", "A9"}, {"A0", "99"}, {"abc", "ABB"},
		{"1-5", "1-4"}, {"X-001", "X-000"}, {"0001", "0000"}, {"  1", "  0"}, {"1  ", "099"},
		{"ZZZ", "ZZY"}, {"a9", "A8"}, {"12345678901234567890", "12345678901234567168"},
	}
	var prog, esp []string
	prog = append(prog, "User Function T()")
	for _, c := range casos {
		prog = append(prog, `    ConOut("<" + Tira1("`+c[0]+`") + ">")`)
		esp = append(esp, "<"+c[1]+">")
	}
	prog = append(prog, "Return", "")
	leva6bTextoConfere(t, strings.Join(prog, "\n"), esp)
}

func TestLeva6bSepExt(t *testing.T) {
	leva6bTextoConfere(t, `
Static Function Q(cT, n1, n2)
    Local c1 := ""
    Local c2 := ""
    SepExt(cT, n1, n2, @c1, @c2)
    ConOut("<" + c1 + "><" + c2 + ">")
Return
User Function T()
    Local cT := "UM MIL E QUINHENTOS REAIS E DEZ CENTAVOS"
    Q(cT, 10, 10)
    Q(cT, 20, 20)
    Q(cT, 30, 30)
    Q(cT, 10, 30)
    Q("UM REAL", 10, 10)
    Q("", 10, 10)
    Q(cT, 5, 5)
    Q(cT, 40, 40)
    Q("DOZE MILHOES DE REAIS E CINQUENTA CENTAVOS", 15, 15)
    Q(cT, 0, 0)
    Q("UM MIL E QUINHENTOS", 10, 10)
Return
`, []string{"<*UM MIL E ><QUINHENTOS>", "<UM MIL E QUINHENTOS >< REAIS E DEZ CENTAVO>",
		"<**UM MIL E QUINHENTOS REAIS E ><DEZ CENTAVOS>", "<*UM MIL E ><QUINHENTOS REAIS E DEZ CENTAVO>",
		"<UM REAL><>", "<><>", "<**UM ><MIL E>", "<UM MIL E QUINHENTOS REAIS E DEZ CENTAVOS><>",
		"<**DOZE MILHOES ><DE REAIS E CINQ>", "<><>", "<*UM MIL E ><QUINHENTOS>"})
}

func TestLeva6bFWTimeUF(t *testing.T) {
	leva6bTextoConfere(t, `
Static Function Seg(c)
Return Val(Left(c, 2)) * 3600 + Val(SubStr(c, 4, 2)) * 60 + Val(SubStr(c, 7, 2))
Static Function Dif(a, b)
    Local nD := Seg(a[2]) - Seg(b[2])
    If nD < 0
        nD += 86400
    EndIf
Return If(nD >= 3598 .And. nD <= 3602 .Or. nD >= 7198 .And. nD <= 7202, "ok", "erro " + cValToChar(nD))
User Function T()
    Local aSP := FWTimeUF("SP")
    Local aAM := FWTimeUF("AM")
    Local aAC := FWTimeUF("AC")
    ConOut(cValToChar(Len(aSP)) + " " + ValType(aSP[1]) + ValType(aSP[2]) + " " + cValToChar(Len(aSP[1])) + " " + cValToChar(Len(aSP[2])))
    ConOut(Dif(aSP, aAM) + " " + Dif(aSP, aAC) + " " + Dif(FWTimeUF("sp"), FWTimeUF("MT")) + " " + Dif(FWTimeUF("RJ"), FWTimeUF("RO")))
Return
`, []string{"2 CC 8 8", "ok ok ok ok"})
}

func TestLeva6bDiasUteis(t *testing.T) {
	leva6bTextoConfere(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX5 (X5_FILIAL TEXT, X5_TABELA TEXT, X5_CHAVE TEXT, X5_DESCRI TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI) VALUES ('  ','63','001','01/01       Confraternizacao Universal'), ('  ','63','002','14/04/95    Paixao (Data Movel)'), ('  ','63','003','21/04       Tiradentes'), ('  ','63','009','25/12       Natal'), ('  ','63','011','*USO RESERVADO LOCALIZACAO*')")
    ConOut(cValToChar(DateWorkDay(SToD("20260216"), SToD("20260227"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260216"), SToD("20260216"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260227"), SToD("20260216"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260101"), SToD("20260131"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260413"), SToD("20260424"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260216"), SToD("20260222"))))
    ConOut(cValToChar(DateWorkDay(SToD("20251222"), SToD("20260102"))))
    ConOut(cValToChar(DateWorkDay(SToD("20260410"), SToD("20260416"))))
    ConOut(cValToChar(DateNoWorkDay(SToD("20260216"), SToD("20260227"))))
    ConOut(cValToChar(DateNoWorkDay(SToD("20260216"), SToD("20260222"))))
    ConOut(cValToChar(DateNoWorkDay(SToD("20260101"), SToD("20260131"))))
    ConOut(cValToChar(DateNoWorkDay(SToD("20260413"), SToD("20260424"))))
    ConOut(cValToChar(DateNoWorkDay(SToD("20251222"), SToD("20260102"))))
Return
`, []string{"10", "1", "0", "21", "9", "5", "8", "5", "2", "2", "10", "3", "4"})
}
