package vm

import "testing"

// Valores esperados medidos no Protheus real (empresa 99, filial 01).

const leva6Dic = `
Static Function Dic6()
    Local cUso := Space(112) + "xxx" + Space(5)
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_PICTURE TEXT, X3_VALID TEXT, X3_F3 TEXT, X3_USADO TEXT, X3_NIVEL INTEGER, X3_OBRIGAT TEXT, X3_RESERV TEXT, X3_RELACAO TEXT, X3_CBOX TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','01','A1_COD','C',6,0,'Codigo','Codigo do Cliente','@!','','" + cUso + "','     xx         ','','')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','02','A1_LC','N',14,2,'Limite','Limite de Credito','@E 999,999,999.99','','" + cUso + "','     x          ','0','')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','03','A1_ULTCOM','D',8,0,'Ult.Compra','Ultima Compra','','','" + cUso + "','    xx x        ','','')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','04','A1_EST','C',2,0,'Estado','Estado','@!','12','" + cUso + "','     x          ','','')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','05','A1_PESSOA','C',1,0,'Pessoa','Tipo de pessoa','','','" + cUso + "','','','F=Fisica;J=Juridica')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_F3,X3_USADO,X3_RESERV,X3_RELACAO,X3_CBOX) VALUES ('SA1','06','A1_NOME','C',10,0,'Nome','Nome','@!','','" + cUso + "','     xx         ','','')")
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_ARQUIVO TEXT, X2_NOME TEXT, X2_MODO TEXT, X2_UNICO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_ARQUIVO,X2_NOME,X2_MODO,X2_UNICO) VALUES ('SA1','SA1990','Clientes','C','A1_FILIAL+A1_COD+A1_LOJA')")
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX6 (X6_FIL,X6_VAR,X6_TIPO,X6_CONTEUD) VALUES ('  ','MV_CENT','N','2'), ('  ','MV_ESTADO','C','SP')")
    TCSqlExec("CREATE TABLE SXG (XG_GRUPO TEXT, XG_SIZE INTEGER, XG_PICTURE TEXT, XG_SIZEMIN INTEGER, XG_SIZEMAX INTEGER, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SXG (XG_GRUPO,XG_SIZE,XG_PICTURE,XG_SIZEMIN,XG_SIZEMAX) VALUES ('001',6,'@!',6,20), ('002',2,'@!',2,4), ('010',2,'@!',2,5), ('011',2,'@!',1,4)")
    TCSqlExec("CREATE TABLE SX7 (X7_CAMPO TEXT, X7_SEQUENC TEXT, X7_REGRA TEXT, X7_CDOMIN TEXT, X7_TIPO TEXT, X7_SEEK TEXT, X7_ALIAS TEXT, X7_ORDEM INTEGER, X7_CHAVE TEXT, X7_CONDIC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX7 (X7_CAMPO,X7_SEQUENC,X7_REGRA,X7_CDOMIN,X7_TIPO,X7_SEEK,X7_ALIAS,X7_ORDEM,X7_CHAVE,X7_CONDIC) VALUES ('A1_COD','001','''X''','A1_NOME','P','N','',0,'','')")
Return
`

func TestLeva6DicBasico(t *testing.T) {
	out := rodaComBanco(t, leva6Dic+`
User Function T()
    Local nI := 0
    Local nJ := 0
    Local a
    Dic6()
    a := RetSX3Box("F=Fisica;J=Juridica", @nI, @nJ, 1)
    ConOut(cValToChar(Len(a)) + "|" + a[1][1] + "|" + a[1][2] + "|" + a[1][3] + "|" + a[2][1] + a[2][2] + a[2][3] + "|[" + a[3][1] + "][" + a[3][2] + "][" + a[3][3] + "]" + cValToChar(nI) + "," + cValToChar(nJ))
    a := RetSX3Box("1=Um;2=Dois;3=Tres;4=Quatro;5=Cinco;6=Seis;7=Sete;8=Oito;9=Nove;10=Dez;A=La", @nI, @nJ, 2)
    ConOut("[" + a[1][2] + "][" + a[1][3] + "][" + a[10][2] + "][" + a[10][3] + "][" + a[12][1] + "][" + a[12][2] + "][" + a[12][3] + "]" + cValToChar(nI) + "," + cValToChar(nJ))
    a := RetSX3Box("10=Um;2=Dois", @nI, @nJ, 1)
    ConOut("[" + a[1][2] + "][" + a[2][2] + "]")
    a := RetSX3Box("S = Sim ; N = Nao", , , 1)
    ConOut("[" + a[1][1] + "][" + a[1][2] + "][" + a[1][3] + "]")
    ConOut(cValToChar(Len(FWTamSX3("A1_COD"))) + cValToChar(FWTamSX3("A1_COD")[1]) + FWTamSX3("A1_COD")[3] + cValToChar(FWTamSX3("a1_lc")[1]) + cValToChar(FWTamSX3("A1_LC")[2]) + cValToChar(Len(FWTamSX3("ZZ_NAO"))) + cValToChar(Len(FWTamSX3(""))) + cValToChar(Len(FWTamSX3(" A1_COD "))))
    a := TamSXG("001")
    ConOut(cValToChar(a[1]) + "," + cValToChar(a[3]) + "," + cValToChar(a[4]) + "|" + cValToChar(Len(a[2])) + SubStr(a[2], 1, 2))
    a := TamSXG("011")
    ConOut(cValToChar(a[1]) + cValToChar(a[3]) + cValToChar(a[4]))
    a := TamSXG("01")
    ConOut(cValToChar(a[1]) + cValToChar(a[4]))
    a := TamSXG("")
    ConOut(cValToChar(a[1]) + cValToChar(a[4]))
    ConOut(PrefixoCpo("SA1") + PrefixoCpo("CT1") + PrefixoCpo("SM0") + PrefixoCpo("sa1") + "[" + PrefixoCpo("") + "]" + PrefixoCpo("XXX"))
    ConOut(cValToChar(X3Obrigat("A1_COD")) + cValToChar(X3Obrigat("A1_LC")) + cValToChar(X3Obrigat("A1_ULTCOM")) + cValToChar(X3Obrigat("ZZ_NAO")) + cValToChar(X3Obrigat("a1_cod")) + cValToChar(X3Obrigat("")))
    ConOut(cValToChar(X3Usado("A1_COD")) + cValToChar(X3Usado("ZZ_NAO")) + cValToChar(X3Usado("a1_cod")) + cValToChar(X3Usado("")) + cValToChar(X3Usado()))
    a := SX3Desc({"A1_COD", "A1_LC", "ZZ_NAO"})
    ConOut(cValToChar(Len(a)) + "[" + a[1] + "][" + a[3] + "]" + cValToChar(Len(SX3Desc({}))))
    ConOut(cValToChar(ExisteSX6("MV_CENT")) + cValToChar(ExisteSX6("mv_cent")) + cValToChar(ExisteSX6("MV_NAO")) + cValToChar(ExisteSX6(" MV_CENT ")) + cValToChar(ExisteSX6("MV_CENT", "XX")) + cValToChar(ExisteSX6("")))
    ConOut(cValToChar(ExistTrigger("A1_COD")) + cValToChar(ExistTrigger("A1_NOME")) + cValToChar(ExistTrigger("a1_cod")) + cValToChar(ExistTrigger("")) + cValToChar(ExistTrigger("A1_COD", "SA1")))
    ConOut(cValToChar(GetSX8Len()))
    ConOut(cValToChar(EasyGParam("MV_CENT")) + EasyGParam("MV_ESTADO") + cValToChar(EasyGParam("MV_CENT", .T.)) + cValToChar(EasyGParam("MV_CENT", .T., 9)) + cValToChar(EasyGParam("MV_NAO", .F., "X")) + cValToChar(EasyGParam("MV_NAO")))
    ConOut("[" + CpoRetF3("A1_EST") + "][" + CpoRetF3("A1_EST", "XXX") + "][" + CpoRetF3("A1_COD", "XXX") + "][" + CpoRetF3("A1_COD") + "][" + CpoRetF3("a1_est") + "]")
    ConOut(ValType(InitPad("")) + InitPad("'ABC'") + cValToChar(InitPad("1+2")) + ValType(InitPad("@@@")) + InitPad("'X'", "A1_COD") + cValToChar(InitPad("5", "A1_LC")))
Return
`)
	want := "3|F=Fisica|F|Fisica  |J=JuridicaJJuridica|[          ][ ][        ]3,10\n" +
		"[1 ][Um    ][10][Dez   ][        ][  ][      ]12,8\n" +
		"[1][2]\n" +
		"[S = Sim][S][Sim]\n" +
		"36C142000\n" +
		"6,6,20|45@!\n" +
		"214\n" +
		"25\n" +
		"620\n" +
		"A1CT1M0sa1[]XXX\n" +
		".T..F..F..F..F..F.\n" +
		".T..F..F..F..F.\n" +
		"3[Codigo do Cliente        ][                         ]0\n" +
		".T..T..F..F..T..T.\n" +
		".T..F..F..F..T.\n" +
		"0\n" +
		"2SP.T.2.F..F.\n" +
		"[12    ][12    ][XXX][][]\n" +
		"UABC3UX5"
	if out != want {
		t.Fatalf("saida inesperada:\n%s\n--- esperado:\n%s", out, want)
	}
}

func TestLeva6DicCalcFieldSize(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(CalcFieldSize("C", 1, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", 10, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", 35, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", 100, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", 255, 0, "", "")))
    ConOut(cValToChar(CalcFieldSize("N", 5, 0, "", "")) + "," + cValToChar(CalcFieldSize("N", 12, 2, "@E 999,999,999.99", "")) + "," + cValToChar(CalcFieldSize("N", 14, 2, "@E 99,999,999,999.99", "")) + "," + cValToChar(CalcFieldSize("N", 18, 4, "", "")))
    ConOut(cValToChar(CalcFieldSize("D", 8, 0, "", "")) + "," + cValToChar(CalcFieldSize("L", 1, 0, "", "")) + "," + cValToChar(CalcFieldSize("M", 10, 0, "", "")) + "," + cValToChar(CalcFieldSize("X", 8, 0, "", "")) + "," + cValToChar(CalcFieldSize()))
    ConOut(cValToChar(CalcFieldSize("C", 10, 0, "", "Nome")) + "," + cValToChar(CalcFieldSize("C", 3, 0, "", "Titulo com vinte ch")) + "," + cValToChar(CalcFieldSize("C", 30, 0, "@R 99.999.999/9999-99", "CNPJ")) + "," + cValToChar(CalcFieldSize("C", 10, 0, "@!", "")))
    ConOut(cValToChar(CalcFieldSize("C", 0, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", -1, 0, "", "")) + "," + cValToChar(CalcFieldSize("C", 10.5, 0, "", "")) + "," + cValToChar(CalcFieldSize("D", 8, 0, "", "Data de emissao longa")))
Return
`)
	want := "4,36,119,340,867\n22,50,59,66\n39,16,16,16,16\n36,66,63,36\n0,0,36,75"
	if out != want {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}

func TestLeva6DicClassesEHelp(t *testing.T) {
	t.Setenv("ADVPP_PROFILE_DIR", t.TempDir())
	out := rodaComBanco(t, leva6Dic+`
User Function T()
    Local oU
    Local a
    Local cErr := ""
    Local oE
    Dic6()
    TCSqlExec("CREATE TABLE SX1 (X1_GRUPO TEXT, X1_ORDEM TEXT, X1_PERGUNT TEXT, X1_VAR01 TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX1 (X1_GRUPO,X1_ORDEM,X1_PERGUNT,X1_VAR01) VALUES ('MTA010','01','Item 001','MV_CH1'), ('MTA010','02','Item 002','MV_CH2')")
    ConOut(FWSX2Util():GetFile("SA1") + "|" + FWSX2Util():GetFile("sa1") + "|[" + FWSX2Util():GetFile("ZZZ") + "][" + FWSX2Util():GetFile("") + "]" + FWSX2Util():GetX2Name("SA1") + "[" + FWSX2Util():GetX2Name("ZZZ", .T.) + "]")
    ConOut(cValToChar(FWSX2Util():SeekX2File("SA1")) + cValToChar(FWSX2Util():SeekX2File("ZZZ")) + cValToChar(FWSX2Util():SeekX2File("SA1990")) + cValToChar(FWSX2Util():SeekX2File("SA1010")) + cValToChar(FWSX2Util():SeekX2File("")) + cValToChar(FWSX2Util():SeekX2File("SA199")))
    a := FWSX2Util():GetSX2data("SA1", {"X2_NOME", "x2_modo"})
    ConOut(cValToChar(Len(a)) + a[1][1] + "=" + a[1][2] + "|" + a[2][1] + "=" + a[2][2] + "|" + cValToChar(Len(FWSX2Util():GetSX2data("ZZZ", {"X2_NOME"}))) + cValToChar(Len(FWSX2Util():GetSX2data("SA1"))))
    Try
        FWSX2Util():GetSX2data("SA1", {"X2_XXX"})
    Catch oE
        cErr := "ERRO"
    EndTry
    ConOut(cErr)
    ConOut(cValToChar(FWSX6Util():ExistsParam("MV_CENT")) + cValToChar(FWSX6Util():ExistsParam("MV_NAOEXI")) + cValToChar(FWSX6Util():ExistsParam("")) + cValToChar(FWSX6Util():ExistsParam("mv_cent")) + cValToChar(FWSX6Util():ExistsParam(" MV_CENT")) + cValToChar(FWSX6Util():ExistsParam("MV_CENT", "01")))
    oU := FWSX1Util():New()
    oU:AddGroup("MTA010")
    oU:SearchGroup()
    a := oU:GetGroup("MTA010")
    ConOut(a[1] + cValToChar(Len(a[2])) + a[2][1]:cX1_VAR01 + a[2][2]:cX1_PERGUNT + cValToChar(Len(oU:GetGroup("ZZZZZZ"))) + cValToChar(Len(oU:GetGroup(""))) + cValToChar(Len(oU:GetGroup("mta010"))) + cValToChar(Len(oU:GetGroup("MTA010    "))))
    PutHelp("PA6_CODMUN ", {"Linha1", "Linha2"}, {}, {}, .T.)
    PutHelp("SA6_CODMUN ", {"Solucao"}, {}, {}, .T.)
    a := GetHlpSoluc("A6_CODMUN")
    ConOut(StrTran(StrTran(a[1], Chr(13), "\r"), Chr(10), "\n") + "|" + StrTran(StrTran(a[2], Chr(13), "\r"), Chr(10), "\n") + "|")
    PutHelp("PA6_CODMUN ", {"Novo"}, {}, {}, .F.)
    ConOut(cValToChar(Len(GetHlpSoluc("A6_CODMUN")[1])))
    PutHelp("PA6_CODMUN ", {"Novo"}, {}, {}, .T.)
    ConOut(cValToChar(Len(GetHlpSoluc("A6_CODMUN")[1])) + cValToChar(Len(GetHlpSoluc("a6_codmun")[1])) + cValToChar(Len(GetHlpSoluc("")[1])) + cValToChar(Len(GetHlpSoluc("ZZZ")[2])) + cValToChar(Len(GetHlpSoluc())))
    ConOut(cValToChar(SetMVValue("MTA010", "MV_PAR03", "XX")) + MV_PAR03 + cValToChar(SetMVValue("ZZZ", "MV_PAR01", 5)) + cValToChar(MV_PAR01))
    ConOut(cValToChar(ParamLoad("XP6NAOEX", {{1, "x", Space(5), "@!", "", "", "", 5, .F.}}, 1, "DEF")) + cValToChar(ParamLoad("XP6NAOEX", {}, 3, 5)) + ValType(ParamLoad("XP6NAOEX", {}, 1)))
    ParamSave("XP6ARQ", {{1, "x", "ABC", "@!"}, {1, "y", 7, ""}}, "1")
    ConOut(ParamLoad("XP6ARQ", {}, 1, "DEF") + cValToChar(ParamLoad("XP6ARQ", {}, 2, 0)) + cValToChar(ParamLoad("XP6ARQ", {}, 3, "PAD")))
    ConOut(cValToChar(Obrigatorio({}, {})) + cValToChar(Obrigatorio({}, Nil)))
    cErr := ""
    Try
        FWAlertHelp()
    Catch oE
        cErr := "ERRO"
    EndTry
    FWAlertHelp("Problema", "Solucao")
    HelpAutoma()
    ConOut(cErr + ValType(ShowHelpCpo("A1_COD", {"texto"}, 5)) + ValType(ShowHelpDlg("T", {"p"}, 1, {"s"}, 1)) + cValToChar(GetTabExtra(, "01", "001", .F., .F.)))
Return
`)
	want := "SA1990|SA1990|[][]Clientes[]\n" +
		".T..F..T..F..T..T.\n" +
		"2X2_NOME=Clientes|x2_modo=C|05\n" +
		"ERRO\n" +
		".T..F..F..T..F..T.\n" +
		"MTA0102MV_CH1Item 0020000\n" +
		"Linha1\\r\\nLinha2\\r\\n|Solucao\\r\\n|\n" +
		"16\n" +
		"60002\n" +
		".T.XX.T.5\n" +
		"DEF5U\n" +
		"ABC7PAD\n" +
		".T..T.\n" +
		"ERROUU.F."
	// as linhas "[HELP] ..." do FWAlertHelp/ShowHelp saem direto no stdout
	if out != want {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}

// aHeader/aCols: 17 posições por campo e as colunas WT no fim (medido no SA1).
func TestLeva6DicGdMonta(t *testing.T) {
	out := rodaComBanco(t, leva6Dic+`
User Function T()
    Local nU := 0
    Local aV := {}
    Local aVi := {}
    Local aR := {}
    Local aH
    Local aC
    Dic6()
    aH := GdMontaHeader(@nU, @aV, @aVi, "SA1", {"A1_COD", "A1_LC", "A1_ULTCOM", "ZZ_NAO"}, .F., .F., .F., .T., .F.)
    ConOut(cValToChar(Len(aH)) + cValToChar(nU) + cValToChar(Len(aV)) + cValToChar(Len(aVi)) + cValToChar(Len(aH[1])))
    ConOut(aH[1][1] + "|" + aH[1][2] + "|" + aH[1][3] + "|" + cValToChar(aH[1][4]) + "|" + cValToChar(aH[1][5]) + "|" + aH[1][8] + "|" + cValToChar(aH[1][17]) + "|" + cValToChar(aH[2][17]) + "|" + cValToChar(aH[2][5]))
    ConOut(aH[4][1] + "|" + aH[4][2] + "|" + cValToChar(aH[4][4]) + "|" + aH[4][8] + "|" + aH[4][9] + "|" + aH[4][10] + "|" + aH[5][2] + "|" + cValToChar(aH[5][4]) + "|" + aH[5][8] + "|" + cValToChar(aV[1]) + cValToChar(aVi[2]))
    aH := GdMontaHeader(@nU, @aV, @aVi, "SA1", {"A1_COD"}, .F., .T., .F., .T., .F.)
    ConOut(cValToChar(Len(aH)) + cValToChar(nU) + cValToChar(Len(aV)))
    aH := GdMontaHeader(@nU, @aV, @aVi, "ZZZ", {}, .F., .F., .F., NIL, .T.)
    ConOut(cValToChar(Len(aH)) + cValToChar(nU))
    aH := GdMontaHeader(@nU, @aV, @aVi, "SA1", {"A1_COD", "A1_LC", "A1_ULTCOM"}, .F., .F., .F., .T., .F.)
    aC := GdMontaCols(@aH, @nU, @aV, @aVi, "SA1", NIL, @aR, NIL, NIL, NIL, NIL, .F., .F., .T.)
    ConOut(cValToChar(Len(aC)) + cValToChar(Len(aR)) + cValToChar(Len(aC[1])) + "[" + aC[1][1] + "]" + cValToChar(aC[1][2]) + DtoS(aC[1][3]) + "|" + aC[1][4] + cValToChar(aC[1][5]) + cValToChar(aC[1][6]))
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('SA1','1','A1_FILIAL+A1_COD')")
    TCSqlExec("CREATE TABLE SA1 (A1_FILIAL TEXT, A1_COD TEXT, A1_LC REAL, A1_ULTCOM TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_FILIAL,A1_COD,A1_LC,A1_ULTCOM) VALUES ('01','000001',10.5,'20260101'), ('01','000002',20,'20260102'), ('01','000003',30,'20260103'), ('02','000009',1,'')")
    aC := GdMontaCols(@aH, @nU, @aV, @aVi, "SA1", NIL, @aR, "SA1", "01NAOEXISTE", NIL, NIL, .T., .F., .F.)
    ConOut(cValToChar(Len(aC)) + cValToChar(Len(aR)))
    DbSelectArea("SA1")
    DbSetOrder(1)
    ConOut(cValToChar(DbSeek("01")) + cValToChar(DbSeek("01000002")) + cValToChar(Eof()))
    aC := GdMontaCols(@aH, @nU, @aV, @aVi, "SA1", NIL, @aR, "SA1", "01", NIL, NIL, .T., .F., .F.)
    ConOut(cValToChar(Len(aC)) + cValToChar(Len(aR)) + "|" + aC[1][1] + cValToChar(aC[1][2]) + "|" + aC[3][1] + cValToChar(aC[3][2]) + "|" + aC[2][4] + cValToChar(aC[2][5]) + cValToChar(aC[2][6]) + cValToChar(aR[1]) + cValToChar(aR[3]))
Return
`)
	want := "552217\n" +
		"Codigo|A1_COD|@!|6|0|C|.T.|.F.|2\n" +
		"Alias WT|A1_ALI_WT|3|C|SA1|V|A1_REC_WT|10|N|A1_ALI_WTA1_REC_WT\n" +
		"110\n" +
		"00\n" +
		"106[      ]0        |SA10.F.\n" +
		"10\n" +
		".T..T..F.\n" +
		"33|00000110.5|00000330|SA12.F.13"
	if out != want {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}

func TestLeva6DicRunTrigger(t *testing.T) {
	out := rodaComBanco(t, leva6Dic+`
User Function T()
    Private aHeader := {{"x", "A1_COD", "", 6, 0}, {"y", "A1_NOME", "", 10, 0}}
    Private aCols := {{"AB", "ZZ", .F.}}
    Private N := 1
    Dic6()
    TCSqlExec("INSERT INTO SX7 (X7_CAMPO,X7_SEQUENC,X7_REGRA,X7_CDOMIN,X7_TIPO,X7_SEEK,X7_ALIAS,X7_ORDEM,X7_CHAVE,X7_CONDIC) VALUES ('A1_LC','001','M->A1_LC * 2','A1_ULTCOM','P','N','',0,'',''), ('A1_LC','002','''nao''','A1_EST','P','N','',0,'','.F.')")
    Private M->A1_COD := "123"
    Private M->A1_NOME := "ZZZ"
    Private M->A1_LC := 5
    Private M->A1_ULTCOM := 0
    Private M->A1_EST := "SP"
    RunTrigger(1, NIL, NIL, NIL, "A1_COD")
    ConOut("[" + M->A1_NOME + "]" + cValToChar(Len(M->A1_NOME)))
    M->A1_NOME := "ZZZ"
    RunTrigger(1, NIL, NIL, "A1_COD")
    RunTrigger(0, NIL, NIL, NIL, "A1_COD")
    RunTrigger(1, NIL, NIL, NIL, "A1_NAOEX")
    ConOut(M->A1_NOME)
    RunTrigger(1, NIL, NIL, NIL, "A1_LC")
    ConOut(cValToChar(M->A1_ULTCOM) + M->A1_EST)
    RunTrigger(2, 1, NIL, NIL, "A1_COD")
    ConOut("[" + aCols[1][2] + "]" + cValToChar(Len(aCols[1][2])))
    ConOut(ValType(EvalTrigger()))
Return
`)
	want := "[X         ]10\nZZZ\n10SP\n[X         ]10\nU"
	if out != want {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}

func TestLeva6DicSX2SX3Correntes(t *testing.T) {
	out := rodaComBanco(t, leva6Dic+`
User Function T()
    Dic6()
    DbSelectArea("SX2")
    ConOut("[" + X2Nome() + "]" + cValToChar(Len(X2Nome())))
    DbSelectArea("SX3")
    ConOut("[" + X3CBox() + "]")
    DbGoTo(5)
    ConOut(AllTrim(X3CBox()) + "|" + cValToChar(X3Usado()))
    ConOut(cValToChar(SetMV("MV_CENT", 4)) + cValToChar(GetMV("MV_CENT")))
Return
`)
	want := "[Clientes                      ]30\n[]\nF=Fisica;J=Juridica|.T.\n.T.4"
	if out != want {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}
