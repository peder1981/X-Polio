package vm

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// Valores medidos no Protheus (AppServer 7.00.210324P, base P12 do Docker,
// 23/12/2026). Casos próprios e genéricos.

const l10eTr = `
Static Function Tr(bB)
    Local xR := Nil
    Local cE := ""
    Local bOld := ErrorBlock({|e| cE := e:Description, Break(e)})
    Begin Sequence
        xR := Eval(bB)
        cE := "ok:" + cValToChar(xR)
    Recover
        cE := "ERRO"
    End Sequence
    ErrorBlock(bOld)
Return cE
`

func l10eRoda(t *testing.T, corpo string) []string {
	t.Helper()
	return strings.Split(rodaComBanco(t, "User Function T()\n"+corpo+"\nReturn\n"+l10eTr), "\n")
}

func l10eConfere(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("linhas %d, quero %d: %q", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("linha %d: obtido %q, quero %q", i+1, got[i], want[i])
		}
	}
}

func TestLeva10eTextoMedido(t *testing.T) {
	got := l10eRoda(t, `
    ConOut(Replace("a.b.c", ".", "_") + "|" + Replace("abcabc", "bc") + "|" + Replace("aBc", "b", "x") + "|" + Replace("aaaa", "a", "b", 2) + "|" + Replace("abc", "", "x"))
    ConOut(SubString("abcdef", 2, 3) + "|" + SubString("abcdef", -2, 2) + "|" + SubString("abcdef", 5, 10) + "|" + SubString("abcdef", 2, 0) + "|")
    ConOut(Char(65) + "|" + cValToChar(Len(Char(300))) + "|" + cValToChar(Len(Char(-1))) + "|" + Char(65.7))
    ConOut(cValToChar(Length("  abc")) + "|" + cValToChar(Length("abc  ")) + "|" + cValToChar(Length("")))
    ConOut(Tr({|| Replace(12, "1", "b")}) + "|" + Tr({|| Replace("a", NIL, "b")}) + "|" + Tr({|| SubString("abcdef", 2)}) + "|" + Tr({|| SubString(123, 1, 1)}))
    ConOut(Tr({|| Char("65")}) + "|" + Tr({|| Length({1, 2})}) + "|" + Tr({|| Length(NIL)}) + "|" + Tr({|| Length(12)}))
`)
	l10eConfere(t, got,
		"a_b_c|aa|aBc|bbbb|abc",
		"bcd|ef|ef||",
		"A|0|0|A",
		"3|5|0",
		"ERRO|ERRO|ERRO|ERRO",
		"ERRO|ERRO|ERRO|ERRO")
}

func TestLeva10eEscapeMedido(t *testing.T) {
	got := l10eRoda(t, `
    ConOut(Escape("a b/c?=&<>'" + '"' + "%+#"))
    ConOut(Escape("@,:;$[]{}|\^`+"`"+`~!*'()-_."))
    ConOut(Escape("x" + Chr(9) + "y"))
    ConOut(Tr({|| Escape(12)}))
`)
	l10eConfere(t, got,
		"a%20b/c%3F%3D%26%3C%3E%27%22%%2B%23",
		"@%2C%3A%3B%24%5B%5D%7B%7D%7C%5C%5E%60%7E!*%27%28%29-_.",
		"x\ty",
		"ERRO")
}

func TestLeva10eHorasMedido(t *testing.T) {
	got := l10eRoda(t, `
    ConOut(NToH(1.5) + "|" + NToH(0.25) + "|" + NToH(-1.5) + "|" + NToH(10.99) + "|" + NToH(0) + "|" + NToH(255) + "|" + NToH(1.5, 2))
    ConOut(Tr({|| NToH("1")}))
    ConOut(cValToChar(HToN("10:30")) + "|" + cValToChar(HToN("255:00")) + "|" + cValToChar(HToN("5")) + "|" + cValToChar(HToN("-1:30")) + "|" + cValToChar(HToN(5)))
    ConOut(cValToChar(HToN("01:20") == 1.33) + cValToChar(HToN("01:20:30") == 1.33) + cValToChar(HToN("00:20") == 0.33) + cValToChar(HToN("01:20") == 1.3333333))
    ConOut(cValToChar(SubtHoras(SToD("20261223"), "10:00", SToD("20261224"), "08:30")) + "|" + cValToChar(SubtHoras(SToD("20261223"), "10:00:30", SToD("20261223"), "11:00:00")) + "|" + cValToChar(SubtHoras(SToD("20261223"), "10:00", SToD("20261223"), "09:00")) + "|" + cValToChar(SubtHoras(SToD("20261223"), "10:00", SToD("20261225"), "10:00")))
    ConOut(cValToChar(Round(SubtHoras(SToD("20261223"), "10:00", SToD("20261223"), "10:20"), 8) == 0.33333333) + cValToChar(Round(SubtHoras(SToD("20261223"), "10:00", SToD("20261223"), "10:05"), 8) == 0.08333333))
    ConOut(cValToChar(Round(SubtHoras(SToD("20261224"), "10:20", SToD("20261223"), "10:00"), 8)) + "|" + cValToChar(SubtHoras(SToD("20261223"), "10.20", SToD("20261223"), "11.50")))
`)
	l10eConfere(t, got,
		"01:30|00:15|-01:30|10:59|00:00|255:00|01:30",
		"ERRO",
		"10.5|255|5|-1.5|5",
		".T..T..T..F.",
		"22.5|1|-1|48",
		".T..T.",
		"-24.33333333|1.5")
}

func TestLeva10eDatasMedido(t *testing.T) {
	got := l10eRoda(t, `
    Local d := SToD("20261223")
    ConOut(FormDate(d) + "|" + FormDate(d, .T.) + "|" + FormDate(d, .F.) + "|" + FormDate(CToD("")) + "|" + FormDate(SToD("20260105"), .T.))
    ConOut(FormataData(d, 1) + "|" + FormataData(d, 3) + "|" + FormataData(d, 4) + "|" + FormataData(d, 5) + "|" + FormataData(d, 6) + "|" + FormataData(d, 0) + "|" + FormataData(d) + "|" + FormataData(CToD(""), 1) + "|")
    ConOut(ChangDate("231226", 1) + "|" + ChangDate("231226", 2) + "|" + ChangDate("231226", 3) + "|" + ChangDate("231226", 4) + "|" + ChangDate("231226", 5))
    ConOut(ChangDate("ABCDEFGH", 1) + "|" + ChangDate("ABCDEFGH", 2) + "|" + ChangDate("ABCDEFGH", 3) + "|" + ChangDate("23122026", 2) + "|" + ChangDate("", 2) + "|")
    ConOut(Tr({|| ChangDate("231226", "2")}) + "|" + Tr({|| ChangDate("231226")}) + "|" + Tr({|| FormDate("20261223")}))
    ConOut(RetSem(SToD("20261223")) + "|" + RetSem(SToD("20261231")) + "|" + RetSem(SToD("20260101")) + "|" + RetSem(SToD("20260104")) + "|" + RetSem(SToD("20260105")) + "|" + RetSem(SToD("20270101")) + "|" + RetSem(SToD("20241230")) + "|" + RetSem(SToD("20210103")) + "|" + RetSem(SToD("20260315")))
    ConOut(Tr({|| RetSem("20261223")}) + "|" + Tr({|| RetSem()}))
`)
	l10eConfere(t, got,
		"23/12/2026|23/12/2026|23122026|00/00/0000|05/01/2026",
		"231226|23/12/|23/12/2026|20261223|23/12/26|23/12/26|23/12/26|      |",
		"231226|122326|261223|231226|262312",
		"ABCDEF|CDABEF|EFCDAB|122320||",
		"ERRO|ERRO|ERRO",
		"52|53|1|1|2|53|1|53|11",
		"ERRO|ERRO")
}

func TestLeva10eStripTagsMedido(t *testing.T) {
	got := l10eRoda(t, `
    ConOut("[" + StripTags("<b>oi</b> <a href='x'>l</a>", .T.) + "]")
    ConOut("[" + StripTags("a < b > c", .T.) + "]")
    ConOut("[" + StripTags("a < b", .T.) + "]")
    ConOut("[" + StripTags("<script>x</script>y<style>z</style>w", .T.) + "]")
    ConOut("[" + StripTags("a<br>b", .T.) + "]")
    ConOut("[" + StripTags("a  <i> b </i>  c", .T.) + "]")
    ConOut("[" + StripTags("<p>x</p>" + Chr(13) + Chr(10) + "<br/>y", .T.) + "]")
    ConOut("[" + StripTags("&nbsp;a&amp;b", .T.) + "]")
    ConOut("[" + StripTags("texto simples", .T.) + "]")
    ConOut(Tr({|| StripTags("<b>x</b>")}) + "|" + Tr({|| StripTags(NIL, .T.)}))
`)
	l10eConfere(t, got,
		"[ ]", "[a  c]", "[]", "[yw]", "[ab]", "[a    c]", "[\r", "y]", "[&nbsp;a&amp;b]", "[texto simples]", "ERRO|ERRO")
}

func TestLeva10eAmbienteMedido(t *testing.T) {
	got := l10eRoda(t, `
    Local cA := FWUUID("A")
    Local cB := FWUUID("A")
    Local c1 := FWUUIDV1()
    ConOut(cValToChar(Len(cA)) + "|" + cValToChar(cA == cB) + "|" + cValToChar(Substr(cA, 9, 1) + Substr(cA, 14, 1) + Substr(cA, 19, 1) + Substr(cA, 24, 1)))
    ConOut(cValToChar(Len(c1)) + "|" + cValToChar(Len(FWUUID(""))) + "|" + cValToChar(c1 == FWUUIDV1()))
    ConOut(GetSrvVersion() + "|" + cValToChar(IsSrv64()))
`)
	l10eConfere(t, got, "36|.F.|----", "20|36|.F.", "20.3.2.14|.T.")
}

func TestLeva10eSoma1ENaoAlfanumerico(t *testing.T) {
	got := l10eRoda(t, `ConOut(Soma1("A-9") + "|" + Soma1("A99") + "|" + Soma1("Az9") + "|" + Soma1("9z") + "|" + Soma1("ZZ") + "|" + Soma1(" 9"))`)
	l10eConfere(t, got, "A0A|A9A|AzA|A0|000000|10")
}

func TestLeva10eSubscritoVazio(t *testing.T) {
	got := l10eRoda(t, `
    Local aV := {{1, 2}, {3, 4}}
    Local bE := Nil
    Begin Sequence
        ConOut(cValToChar(aV[][2]))
    Recover Using bE
        ConOut(bE:Description + "/" + cValToChar(bE:GenCode))
    End Sequence
`)
	l10eConfere(t, got, "type mismatch in array subscriptor - expected N->U/33")
}

func TestLeva10eAtribuicaoEncadeada(t *testing.T) {
	got := l10eRoda(t, `
    Local a := 1
    Local b := 2
    Local c := 3
    Local d := 4
    a += b += c
    ConOut(cValToChar(a) + cValToChar(b) + cValToChar(c))
    a := 10; b := 3; c := 2
    a -= b -= c
    ConOut(cValToChar(a) + cValToChar(b) + cValToChar(c))
    a := 2; b := 3; c := 4
    a *= b += c
    ConOut(cValToChar(a) + "," + cValToChar(b) + "," + cValToChar(c))
    a := 1; b := 2; c := 3; d := 4
    a += b += c += d
    ConOut(cValToChar(a) + "," + cValToChar(b) + "," + cValToChar(c) + "," + cValToChar(d))
`)
	l10eConfere(t, got, "653", "912", "14,7,4", "10,9,7,4")
}

func TestLeva10eDicionarioMedido(t *testing.T) {
	got := l10eRoda(t, `
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_NOME TEXT, X2_PATH TEXT, X2_MODO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE, X2_NOME, X2_PATH, X2_MODO) VALUES ('SA1', 'Clientes', '\DATA\', 'C'), ('SB1', 'Produtos', '\DATA\', 'E'), ('ZA1', 'Tabela Z', '\DATA\', 'C')")
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_CBOX TEXT, X3_USADO TEXT, X3_RESERV TEXT, X3_OBRIGAT TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO, X3_CAMPO, X3_TITULO, X3_DESCRIC, X3_CBOX, X3_USADO, X3_RESERV, X3_OBRIGAT) VALUES ('SA1', 'A1_TIPO', 'Tipo', 'Tipo do Cliente', 'F=Cons.Final;L=Produtor Rural;R=Revendedor', 'x', '', ''), ('SA1', 'A1_COD', 'Codigo', 'Codigo do Cliente', '', 'x', '', 'x'), ('SA1', 'A1_END', 'End', 'Endereco', '', '', '', '')")
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_DESCRIC TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX6 (X6_FIL, X6_VAR, X6_DESCRIC, X6_CONTEUD) VALUES ('  ', 'MV_ESTADO', 'Estado padrao', 'SP')")
    ConOut(cValToChar(TableIndic("SA1")) + cValToChar(TableIndic("ZZZ")) + cValToChar(TableIndic("sa1")) + cValToChar(TableIndic("SA1 ")) + cValToChar(TableIndic("S")) + cValToChar(TableIndic("SB")) + cValToChar(TableIndic("ZZ")) + cValToChar(TableIndic("")))
    ConOut("[" + FWX2Nome("SA1") + "]" + cValToChar(Len(FWX2Nome("SA1"))) + "[" + FWX2Nome("ZZZ") + "][" + FWX2Nome("sa1") + "]")
    ConOut(cValToChar(Len(X2Path("SA1"))) + "|" + RTrim(X2Path("SA1")) + "|" + cValToChar(Len(X2Path("ZZZ"))))
    ConOut(SX2Modo("SA1") + SX2Modo("SB1") + "|" + Tr({|| SX2Modo("ZZZ")}))
    ConOut(X3Combo("A1_TIPO", "F") + "|" + X3Combo("A1_TIPO", "F ") + "|" + X3Combo("A1_TIPO", "R") + "|[" + X3Combo("A1_TIPO", "Z") + "][" + X3Combo("A1_TIPO", "f") + "][" + X3Combo("A1_COD", "1") + "][" + X3Combo("ZZ_XXXX", "1") + "][" + X3CboxDesc("A1_TIPO", "L") + "]")
    ConOut("[" + RetTitSX3("A1_COD") + "]" + cValToChar(Len(RetTitSX3("ZZ_XXXX"))) + "|" + cValToChar(Len(TitSX3("ZZ_XXXX"))) + "|" + cValToChar(Len(TitSX3("A1_COD"))) + "[" + TitSX3("A1_COD")[1] + "][" + TitSX3("A1_COD")[2] + "]")
    ConOut(AliasCpo("A1_COD") + "|[" + AliasCpo("ZZ_XXXX") + "]|" + cValToChar(CpoUsado("A1_COD")) + cValToChar(CpoUsado("A1_END")) + cValToChar(CpoUsado("ZZ_XXXX")) + "|" + cValToChar(CpoObrigat("A1_COD")) + cValToChar(CpoObrigat("A1_END")) + cValToChar(CpoObrigat("ZZ_XXXX")))
    ConOut(RTrim(X6Descric("MV_ESTADO")) + "|" + cValToChar(Len(X6Descric("MV_ESTADO"))))
    ConOut(RetSqlCond("SA1") + "#" + RetSqlCond("sb1") + "#" + RetSqlCond("ZA1") + "#")
    ConOut(cValToChar(ExistesX2("SA1")) + cValToChar(ExistesX2("ZZZ")))
`)
	l10eConfere(t, got,
		".T..F..F..F..T..T..F..T.",
		"[Clientes                      ]30[][]",
		"50|\\DATA\\|0",
		"CE|ERRO",
		"Cons.Final|Cons.Final|Revendedor|[][][][][Produtor Rural]",
		"[Codigo      ]12|0|2[Codigo      ][Codigo do Cliente        ]",
		"SA1|[]|.T..F..F.|.T..F..F.",
		"Estado padrao|50",
		" A1_FILIAL = '  ' AND  SA1.D_E_L_E_T_ = ' ' # B1_FILIAL = '  ' AND  SB1.D_E_L_E_T_ = ' ' # ZA1_FILIAL = '  ' AND  ZA1.D_E_L_E_T_ = ' ' #",
		".T..F.")
}

func TestLeva10eGetLastQuery(t *testing.T) {
	got := l10eRoda(t, `
    Local aQ := GetLastQuery()
    ConOut(cValToChar(Len(aQ)))
    TCSqlExec("CREATE TABLE ZLQ (A TEXT, D_E_L_E_T_ TEXT DEFAULT ' ')")
    BeginSql Alias "QLQ"
        SELECT A FROM ZLQ WHERE D_E_L_E_T_ = ' '
    EndSql
    aQ := GetLastQuery()
    ConOut(cValToChar(Len(aQ)) + "|" + aQ[1] + "|" + cValToChar("SELECT A FROM ZLQ" $ aQ[2]) + "|" + cValToChar(Len(aQ[3])) + "|" + cValToChar(aQ[4]) + "|" + ValType(aQ[5]))
    QLQ->(DbCloseArea())
`)
	l10eConfere(t, got, "5", "5|QLQ|.T.|0|.F.|N")
}

func TestLeva10eVTSemTerminal(t *testing.T) {
	// Fora do terminal de coletor o Protheus derruba o processo (medido:
	// sinal 11); aqui as chamadas ficam sem efeito e seguem.
	got := l10eRoda(t, `
    VTClear()
    VTRead()
    VTRestore(, , , , VTSave())
    ConOut("ok")
`)
	l10eConfere(t, got, "ok")
}

func TestLeva10eSubStrInicioNegativo(t *testing.T) {
	got := l10eRoda(t, `
    ConOut(SubStr("abcdef", -2, 2) + "|" + SubStr("abcdef", -2) + "|[" + SubStr("abcdef", -10, 2) + "]|" + SubStr("abcdef", -1, 5) + "|" + SubStr("abcdef", 0, 2) + "|" + SubStr("abcdef", 0))
`)
	l10eConfere(t, got, "ef|ef|[]|f|ab|abcdef")
}

func TestLeva10eX31UpdTableEFWTableAtt(t *testing.T) {
	got := l10eRoda(t, `
    Local oT := FWTableAtt():New()
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_ORDEM TEXT, X3_CONTEXT TEXT, X3_DESCRIC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE, X2_NOME) VALUES ('ZXA', 'Teste')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO, X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL, X3_ORDEM, X3_CONTEXT) VALUES ('ZXA', 'ZXA_COD', 'C', 6, 0, '01', 'R'), ('ZXA', 'ZXA_VAL', 'N', 10, 2, '02', 'R'), ('ZXA', 'ZXA_VIR', 'C', 5, 0, '03', 'V')")
    ConOut(ValType(X31UpdTable("ZZZ")) + "|" + ValType(X31UpdTable("ZXA")))
    TCSqlExec("INSERT INTO ZXA (ZXA_COD, ZXA_VAL) VALUES ('A', 1.5)")
    DbUseArea(.T., "TOPCONN", TCGenQry(, , "SELECT ZXA_COD, ZXA_VAL, D_E_L_E_T_, R_E_C_D_E_L_ FROM ZXA"), "QXA", .F., .T.)
    ConOut(QXA->ZXA_COD + "|" + cValToChar(QXA->ZXA_VAL) + "|[" + QXA->D_E_L_E_T_ + "]|" + cValToChar(QXA->R_E_C_D_E_L_))
    QXA->(DbCloseArea())
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO, X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL, X3_ORDEM, X3_CONTEXT) VALUES ('ZXA', 'ZXA_DT', 'D', 8, 0, '04', 'R')")
    X31UpdTable("ZXA")
    X31UpdTable("ZXA")
    DbUseArea(.T., "TOPCONN", TCGenQry(, , "SELECT ZXA_COD, ZXA_DT FROM ZXA"), "QXB", .F., .T.)
    ConOut(QXB->ZXA_COD + "|" + cValToChar(QXB->(RecCount())))
    QXB->(DbCloseArea())
    ConOut(ValType(X31UpdHlp("P.ZXA", {"a"}, {"b"}, {"c"}, .T.)))
    ConOut(ValType(oT) + "|" + oT:cAlias + "|" + cValToChar(Len(oT:aViews)) + "|" + cValToChar(Len(oT:aCharts)))
    oT:SetAlias("SA1")
    oT:AddView("v1")
    oT:AddView({"a", "b"})
    oT:AddChart("c1")
    ConOut(oT:cAlias + "|" + cValToChar(Len(oT:aViews)) + "|" + oT:aViews[1] + "|" + cValToChar(Len(oT:aCharts)))
`)
	l10eConfere(t, got, "U|U", "A|1.5|[ ]|0", "A|1", "U", "O||0|0", "SA1|2|v1|1")
}

func TestLeva10eQRCodeNaImpressora(t *testing.T) {
	got := l10eRoda(t, `
    Local oP := FWMsPrinter():New("xpqr", 6, .F., , .T.)
    oP:StartPage()
    oP:QRCode(100, 100, "https://exemplo.com/a", 200)
    oP:EndPage()
    ConOut(ValType(FWQRCode()) + "|" + ValType(FWQRCode():New({25, 25, 200, 200}, Nil, "abc")))
`)
	l10eConfere(t, got, "O|O")
}

// Code128C com 4 argumentos: o 4º é a altura em pixels (TDN e fontes reais).
func TestLeva10eCode128CAlturaEmPixels(t *testing.T) {
	pdf := rodaImpr(t, `    oPrn:Code128C(100, 100, "12345678", 50)`)
	ms := reRetCheio.FindAllStringSubmatch(pdf, -1)
	if len(ms) == 0 {
		t.Fatal("nenhuma barra desenhada")
	}
	h, _ := strconv.ParseFloat(ms[0][4], 64)
	if want := 50.0 * 72 / 300; math.Abs(h-want) > 0.01 {
		t.Errorf("altura %.2f pt, quero %.2f", h, want)
	}
	w, _ := strconv.ParseFloat(ms[0][3], 64)
	if want := 0.025 * 72 / 2.54 * 2; math.Abs(w-want) > 0.05 { // 1ª barra do Code128C tem 2 módulos
		t.Errorf("largura da 1ª barra %.3f pt, quero %.3f", w, want)
	}
}

func TestLeva10eUtilitariosMedidos(t *testing.T) {
	got := l10eRoda(t, `
    Local aS := Str2Arr("a;b;;c", ";")
    ConOut(ExtractPath("\a\b\c.txt") + "|" + ChgFileExt("a.txt", ".bak") + "|" + DToS(LastYDate(SToD("20261223"))))
    ConOut(cValToChar(FWIsNumeric("12")) + cValToChar(FWIsNumeric("1a")) + cValToChar(FWIsNumeric("a")) + cValToChar(LetterOrNum("a")) + cValToChar(LetterOrNum("1")) + cValToChar(LetterOrNum("-")))
    ConOut(cValToChar(ArrayCompare({1, 2}, {1, 2})) + cValToChar(ArrayCompare({1, 2}, {1, 3})) + cValToChar(ArrayCompare({1, {2}}, {1, {2}})))
    ConOut(cValToChar(Len(aS)) + "|" + aS[3] + "|" + aS[4] + "|" + cValToChar(Len(Str2Arr("a b"))) + "|" + cValToChar(HelpLog()))
    TCSqlExec("CREATE TABLE SM0 (M0_CODIGO TEXT, M0_CODFIL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SM0 (M0_CODIGO, M0_CODFIL) VALUES ('99','01'), ('99','02'), ('98','01')")
    aS := FWAllGrpCompany()
    ConOut(cValToChar(Len(aS)) + "|" + aS[1] + "|" + aS[2])
`)
	l10eConfere(t, got, "\\a\\b\\|a.bak|20261231", ".T..F..F..T..T..F.", ".T..F..T.", "4||c|2|.T.", "2|98|99")
}

// FWUUIDV1 em sequência rápida nunca repete (o relógio do Windows tem
// resolução grossa; antes duas chamadas no mesmo tique davam o mesmo valor).
func TestLeva10eUUIDV1NaoRepete(t *testing.T) {
	got := l10eRoda(t, `
    Local oVistos := JsonObject():New(), nI, nRep := 0, c
    For nI := 1 To 1000
        c := FWUUIDV1()
        If oVistos[c] != Nil
            nRep++
        EndIf
        oVistos[c] := .T.
    Next
    ConOut("rep=" + cValToChar(nRep))
`)
	l10eConfere(t, got, "rep=0")
}

func TestLeva10eUUIDV1MesmoTique(t *testing.T) {
	a, b := l10eTempoV1(1000), l10eTempoV1(1000)
	if a == b {
		t.Fatalf("mesmo tique deu o mesmo tempo: %d", a)
	}
	if c := l10eTempoV1(5); c <= b {
		t.Fatalf("relógio voltando não pode repetir nem diminuir: %d <= %d", c, b)
	}
}
