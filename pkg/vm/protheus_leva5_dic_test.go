package vm

import "testing"

// Valores esperados medidos no Protheus real (empresa 99, filial 01).

const leva5Dic = `
Static Function Dic5()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_PICTURE TEXT, X3_VALID TEXT, X3_F3 TEXT, X3_USADO TEXT, X3_NIVEL INTEGER, X3_OBRIGAT TEXT, X3_BROWSE TEXT, X3_CBOX TEXT, X3_WHEN TEXT, X3_FOLDER TEXT, X3_TRIGGER TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_PICTURE,X3_VALID,X3_F3,X3_USADO,X3_NIVEL,X3_OBRIGAT,X3_BROWSE,X3_CBOX,X3_WHEN,X3_FOLDER,X3_TRIGGER) VALUES ('SA1','02','A1_COD','C',6,0,'Codigo','Codigo do Cliente','@!','','','xxxxxx',1,'','S','','','Cadastrais','')")
    TCSqlExec("CREATE TABLE SX5 (X5_FILIAL TEXT, X5_TABELA TEXT, X5_CHAVE TEXT, X5_DESCRI TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI) VALUES ('  ','12','AC','ACRE'), ('  ','12','AL','ALAGOAS'), ('  ','12','SP','SAO PAULO')")
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX6 (X6_FIL,X6_VAR,X6_TIPO,X6_CONTEUD) VALUES ('  ','MV_CENT','N','3'), ('  ','MV_CENT2','N','4')")
    TCSqlExec("CREATE TABLE SM0 (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_NOME TEXT, M0_FILIAL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SM0 (M0_CODIGO,M0_CODFIL,M0_NOME,M0_FILIAL) VALUES ('99','01','TESTE','MATRIZ')")
Return
`

func TestLeva5Dic(t *testing.T) {
	out := rodaComBanco(t, leva5Dic+`
User Function T()
    Local a, aS
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Dic5()
    a := AvSX3("A1_COD")
    ConOut(cValToChar(Len(a)) + "|" + a[1] + a[2] + cValToChar(a[3]) + cValToChar(a[4]) + a[5] + a[6] + cValToChar(a[9]) + a[11] + a[15] + a[17] + cValToChar(ValType(a[7])))
    ConOut(cValToChar(AvSX3("A1_COD", 3)) + AvSX3("A1_COD", 5))
    a := AvSX3("XX_NAOHA")
    ConOut(cValToChar(Len(a)) + a[1] + a[2] + cValToChar(a[3]) + a[5] + cValToChar(ValType(a[7])) + cValToChar(ValType(a[13])))
    DbSelectArea("SX3")
    ConOut("[" + X3Titulo() + "][" + X3Descric() + "]" + cValToChar(X3Uso("xxxx")) + cValToChar(X3Uso("")))
    DbSelectArea("SX5")
    ConOut("[" + X5Descri() + "]")
    ConOut("[" + Tabela("12", "AL") + "][" + Tabela("12", "ZZ") + "]")
    ConOut(cValToChar(MsDecimais(1)) + cValToChar(MsDecimais(2)) + cValToChar(MsDecimais(3)))
    ConOut(cValToChar(FWCodEmp()) + FWCodEmp("SA1") + FWFilial() + "[" + FWFilial("SA1") + "]" + cValToChar(FWSizeFilial()))
    ConOut(FWFilialName("99", "01", 2) + "|" + FWFilialName("99", "01"))
    DbSelectArea("SX5")
    DbGoTop()
    ConOut(cValToChar(Contar("SX5", "X5_TABELA == '12' .And. X5_CHAVE <> 'AL'")) + cValToChar(Recno()))
    ConOut(SqlOrder("A1_FILIAL+A1_COD") + "|" + SqlOrder("A1_FILIAL+DTOS(A1_EMISSA)+STR(A1_LC,12,2)"))
    DbGoto(2)
    aS := SaveOrd({"SX5"})
    ConOut(aS[1][1] + cValToChar(aS[1][2]) + cValToChar(aS[1][3]))
    DbGoto(3)
    RestOrd(aS)
    ConOut(cValToChar(Recno()))
    MsGoto(1)
    ConOut(cValToChar(Recno()))
    DbSetFilter({|| X5_CHAVE == "SP"}, "X5_CHAVE == 'SP'")
    DbClearFil()
    DbGoTop()
    ConOut(X5_CHAVE)
Return
`)
	want := "17|02C60Codigo@!1SCadastraisSA1B\n6Codigo\n150C0#ErroBB\n[Codigo      ][Codigo do Cliente        ].T..F.\n[ACRE]\n[ALAGOAS][]\n342\n99" +
		"99" + "01[  ]2\nTESTE/MATRIZ|MATRIZ\n21\nA1_FILIAL,A1_COD|A1_FILIAL,A1_EMISSA,A1_LC\nSX502\n2\n1\nAC"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}
