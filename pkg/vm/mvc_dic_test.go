package vm

import "testing"

// SX3 completo (VALID/VLDUSER/WHEN/RELACAO/OBRIGAT/CONTEXT/CBOX/PICTURE/
// F3/VISUAL/FOLDER), SX7, SetProperty/GetProperty, FWBuildFeature,
// FwStruTrigger/AddTrigger e as validações de dicionário mais comuns.
const mvcFixtureDic = `

Static Function Prep3()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_PICTURE TEXT, X3_VALID TEXT, X3_VLDUSER TEXT, X3_WHEN TEXT, X3_RELACAO TEXT, X3_OBRIGAT TEXT, X3_CONTEXT TEXT, X3_CBOX TEXT, X3_F3 TEXT, X3_VISUAL TEXT, X3_TRIGGER TEXT, X3_FOLDER TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','01','ZZ3_COD','C',6,0,'Codigo','Codigo do item','@!','NaoVazio()','','','','x','R','','SB1','A','S','1')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','02','ZZ3_DESC','C',20,0,'Descricao','Descricao','','','','','Iif(INCLUI,''NOVO'','''')','','R','','','A','','1')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','03','ZZ3_QTD','N',5,0,'Qtd','Quantidade','@E 99999','Positivo()','U_VQ()','','','','R','','','A','S','2')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','04','ZZ3_TOT','N',9,2,'Total','Total','@E 999,999.99','','','M->ZZ3_QTD > 0','','','R','','','A','','2')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','05','ZZ3_TIPO','C',1,0,'Tipo','Tipo','','Pertence(''12'')','','','''1''','','R','1=Um;2=Dois','','A','','2')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','06','ZZ3_VDESC','C',10,0,'Virtual','Virtual','','','','','''virt''','','V','','','V','','2')")
    TCSqlExec("CREATE TABLE SX7 (X7_CAMPO TEXT, X7_SEQUENC TEXT, X7_REGRA TEXT, X7_CDOMIN TEXT, X7_TIPO TEXT, X7_SEEK TEXT, X7_ALIAS TEXT, X7_ORDEM INTEGER, X7_CHAVE TEXT, X7_CONDIC TEXT)")
    TCSqlExec("INSERT INTO SX7 VALUES ('ZZ3_QTD','001','M->ZZ3_QTD * 2','ZZ3_TOT','P','N','',0,'','')")
    TCSqlExec("INSERT INTO SX7 VALUES ('ZZ3_COD','001','SB1->B1_DESC','ZZ3_DESC','P','S','SB1',1,'xFilial(''SB1'')+M->ZZ3_COD','!Empty(M->ZZ3_COD)')")
    TCSqlExec("CREATE TABLE SB1 (B1_FILIAL TEXT DEFAULT '  ', B1_COD TEXT, B1_DESC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SB1 (B1_COD, B1_DESC) VALUES ('A1    ', 'Produto A1')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('SB1', '1', 'B1_FILIAL+B1_COD')")
    TCSqlExec("CREATE TABLE ZZ3 (ZZ3_FILIAL TEXT DEFAULT '  ', ZZ3_COD TEXT, ZZ3_DESC TEXT, ZZ3_QTD NUMERIC, ZZ3_TOT NUMERIC, ZZ3_TIPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
Return

User Function VQ()
    If M->ZZ3_QTD >= 100
        Help(, , "HELP", , "qtd alta", 1, 0)
        Return .F.
    EndIf
Return .T.

Static Function Q(cSql)
Return TCSqlQuery(cSql)[1]:N
`

func TestMVCDicionarioCompleto(t *testing.T) {
	out := rodaComBanco(t, "#include \"fwmvcdef.ch\"\n"+`
User Function T()
    Local oS, oV, aF, aV, oM, oF, bV, aT
    Prep3()
    oS := FWFormStruct(1, "ZZ3")
    aF := oS:GetFields()
    ConOut(cValToChar(Len(aF)) + aF[1][MODEL_FIELD_IDFIELD] + cValToChar(aF[1][MODEL_FIELD_TAMANHO]) + ValType(aF[1][MODEL_FIELD_VALID]) + cValToChar(aF[1][MODEL_FIELD_OBRIGAT]) + cValToChar(aF[6][MODEL_FIELD_VIRTUAL]) + cValToChar(Len(aF[5][MODEL_FIELD_VALUES])) + ValType(aF[2][MODEL_FIELD_INIT]) + cValToChar(aF[3][MODEL_FIELD_DECIMAL]) + aF[4][MODEL_FIELD_TITULO])

    oV := FWFormStruct(2, "ZZ3")
    aV := oV:GetFields()
    ConOut(aV[1][MVC_VIEW_IDFIELD] + aV[1][MVC_VIEW_ORDEM] + aV[1][MVC_VIEW_TITULO] + aV[1][MVC_VIEW_DESCR] + aV[1][MVC_VIEW_PICT] + aV[1][MVC_VIEW_LOOKUP] + cValToChar(aV[1][MVC_VIEW_CANCHANGE]) + aV[1][MVC_VIEW_FOLDER_NUMBER] + cValToChar(Len(aV[5][MVC_VIEW_COMBOBOX])) + cValToChar(aV[6][MVC_VIEW_CANCHANGE]) + cValToChar(aV[6][MVC_VIEW_VIRTUAL]))

    oS:SetProperty("ZZ3_DESC", MODEL_FIELD_NOUPD, .T.)
    oS:SetProperty("*", MODEL_FIELD_TOOLTIP, "tt")
    bV := FWBuildFeature(STRUCT_FEATURE_VALID, "M->ZZ3_TOT < 1000")
    oS:SetProperty("ZZ3_TOT", MODEL_FIELD_VALID, bV)
    oS:AddField("Extra", "Extra", "ZZ3_EXTRA", "C", 3, 0, , , , .F., FWBuildFeature(STRUCT_FEATURE_INIPAD, "'abc'"), , , .T.)
    aT := FwStruTrigger("ZZ3_TIPO", "ZZ3_EXTRA", "'t' + M->ZZ3_TIPO", .F., "", 0, "", Nil, "01")
    oS:AddTrigger(aT[1], aT[2], aT[3], aT[4])
    ConOut(cValToChar(oS:GetProperty("ZZ3_DESC", MODEL_FIELD_NOUPD)) + oS:GetProperty("ZZ3_QTD", MODEL_FIELD_TOOLTIP) + ValType(bV) + cValToChar(oS:HasField("ZZ3_EXTRA")) + cValToChar(Len(aT)))

    oM := MPFormModel():New("ZZ3M")
    oM:AddFields("ZZ3MASTER", , oS)
    oM:SetOperation(3)
    oM:Activate()
    oF := oM:GetModel("ZZ3MASTER")
    ConOut("[" + oF:GetValue("ZZ3_DESC") + "][" + oF:GetValue("ZZ3_VDESC") + "][" + oF:GetValue("ZZ3_EXTRA") + "]" + oF:GetValue("ZZ3_TIPO"))
    ConOut(cValToChar(oF:SetValue("ZZ3_COD", "")) + oM:GetErrorMessage()[6])
    ConOut(cValToChar(oF:SetValue("ZZ3_COD", "A1")) + "[" + oF:GetValue("ZZ3_DESC") + "]")
    ConOut(cValToChar(oF:CanSetValue("ZZ3_TOT")) + cValToChar(oF:SetValue("ZZ3_TOT", 5)))
    ConOut(cValToChar(oF:SetValue("ZZ3_QTD", -1)) + cValToChar(oF:SetValue("ZZ3_QTD", 150)) + oM:GetErrorMessage()[6] + cValToChar(oF:GetValue("ZZ3_QTD")))
    ConOut(cValToChar(oF:SetValue("ZZ3_QTD", 3)) + cValToChar(oF:GetValue("ZZ3_TOT")) + cValToChar(oF:CanSetValue("ZZ3_TOT")) + cValToChar(oF:SetValue("ZZ3_TOT", 2000)) + cValToChar(oF:SetValue("ZZ3_TOT", 7)))
    ConOut(cValToChar(oF:SetValue("ZZ3_TIPO", "3")) + cValToChar(oF:SetValue("ZZ3_TIPO", "2")) + "[" + oF:GetValue("ZZ3_EXTRA") + "]")
    ConOut(cValToChar(oM:VldData()) + cValToChar(oM:CommitData()))
    ConOut(Q("SELECT COUNT(*) AS N FROM ZZ3 WHERE TRIM(ZZ3_COD) = 'A1' AND ZZ3_TOT = 7 AND ZZ3_QTD = 3 AND ZZ3_TIPO = '2' AND TRIM(ZZ3_DESC) = 'Produto A1'"))
    oM:DeActivate()

    DbSelectArea("ZZ3")
    DbGoTop()
    oM:SetOperation(4)
    oM:Activate()
    ConOut(cValToChar(oM:SetValue("ZZ3MASTER", "ZZ3_DESC", "X")) + cValToChar(oM:SetValue("ZZ3MASTER", "ZZ3_QTD", 4)) + cValToChar(oM:GetValue("ZZ3MASTER", "ZZ3_TOT")) + "[" + oM:GetValue("ZZ3MASTER", "ZZ3_VDESC") + "]")
    oM:DeActivate()

    oM:SetOperation(3)
    oM:Activate()
    ConOut(cValToChar(oM:VldData()) + "|" + oM:GetErrorMessage()[4] + "|" + oM:GetErrorMessage()[6])
Return
`+mvcFixtureDic)
	want := "6ZZ3_COD6B.T..T.2B0Total\n" +
		"ZZ3_COD01CodigoCodigo do item@!SB1.T.12.F..T.\n" +
		".T.ttB.T.4\n" +
		"[NOVO                ][virt      ][abc]1\n" +
		".F.NVAZIO\n" +
		".T.[Produto A1          ]\n" +
		".F..F.\n" +
		".F..F.qtd alta0\n" +
		".T.6.T..F..T.\n" +
		".F..T.[t2 ]\n" +
		".T..T.\n" +
		"1\n" +
		".F..T.8[virt      ]\n" +
		".F.|ZZ3_COD|ZZ3MASTER: campo obrigatório ZZ3_COD (Codigo) não preenchido"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
