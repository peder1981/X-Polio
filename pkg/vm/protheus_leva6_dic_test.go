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
