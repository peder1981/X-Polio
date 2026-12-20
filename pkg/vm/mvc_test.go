package vm

import "testing"

func TestFWFormStructFisicoESX3(t *testing.T) {
	out := rodaComBanco(t, `
User Function S()
    Local oSt, aF
    TCSqlExec("CREATE TABLE ZZ1 (ZZ1_FILIAL TEXT, ZZ1_COD TEXT, ZZ1_QTD NUMERIC, D_E_L_E_T_ TEXT, R_E_C_N_O_ INTEGER)")
    oSt := FWFormStruct(1, "ZZ1")
    aF := oSt:GetFields()
    ConOut(cValToChar(Len(aF)) + aF[3][1] + aF[3][2])
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ1','02','ZZ1_COD','C',6,0,'Codigo'), ('ZZ1','01','ZZ1_FILIAL','C',2,0,'Filial')")
    oSt := FWFormStruct(1, "ZZ1")
    aF := oSt:GetFields()
    ConOut(cValToChar(Len(aF)) + aF[1][1] + cValToChar(aF[2][3]) + aF[2][5])
    oSt:AddField("V", "V", "ZZ1_VIRT", "C", 5, 0)
    oSt:RemoveField("ZZ1_FILIAL")
    ConOut(cValToChar(oSt:HasField("zz1_virt")) + cValToChar(oSt:HasField("ZZ1_FILIAL")) + cValToChar(Len(oSt:GetFields())))
    oSt := FWFormStruct(2, "ZZ1", {|c| AllTrim(c) != "ZZ1_COD"})
    ConOut(cValToChar(Len(oSt:GetFields())))
Return
`)
	want := "3ZZ1_QTDN\n2ZZ1_FILIAL6Codigo\n.T..F.2\n1"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// mvcFixture cria ZZ1 (mestre) com SX3 e o ModelDef usado pelos testes MVC.
const mvcFixture = `
Static Function Prep()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ1','01','ZZ1_FILIAL','C',2,0,'Filial'), ('ZZ1','02','ZZ1_COD','C',6,0,'Codigo'), ('ZZ1','03','ZZ1_QTD','N',5,0,'Qtd'), ('ZZ1','04','ZZ1_DT','D',8,0,'Data')")
    TCSqlExec("CREATE TABLE ZZ1 (ZZ1_FILIAL TEXT DEFAULT '  ', ZZ1_COD TEXT, ZZ1_QTD NUMERIC, ZZ1_DT TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZ1 (ZZ1_COD, ZZ1_QTD, ZZ1_DT) VALUES ('000001', 5, '20261220')")
Return

Static Function ModelDef()
    Local oModel := MPFormModel():New("ZZ1M")
    oModel:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oModel:SetPrimaryKey({"ZZ1_FILIAL", "ZZ1_COD"})
    oModel:SetDescription("Teste")
Return oModel
`

func TestMVCCamposCicloDeVida(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local oM, oF
    Prep()
    oM := ModelDef()
    oM:SetOperation(3)
    ConOut(cValToChar(oM:Activate()) + "[" + oM:GetValue("ZZ1MASTER", "ZZ1_COD") + "]" + cValToChar(oM:GetValue("ZZ1MASTER", "ZZ1_QTD")))
    oF := oM:GetModel("ZZ1MASTER")
    ConOut(cValToChar(oF:IsFieldUpdated("ZZ1_COD")) + cValToChar(oF:SetValue("ZZ1_COD", "X")) + cValToChar(oF:IsFieldUpdated("ZZ1_COD")) + cValToChar(oF:SetValue("NAOHA", 1)))
    ConOut(oM:GetModel():GetId() + oF:GetModel():GetId() + oF:GetId() + oM:GetDescription())
    oM:DeActivate()

    DbSelectArea("ZZ1")
    DbGoTop()
    oM:SetOperation(4)
    ConOut(cValToChar(oM:Activate()) + cValToChar(oM:GetValue("ZZ1MASTER", "ZZ1_QTD") + 1) + DToS(oM:GetValue("ZZ1MASTER", "ZZ1_DT")) + cValToChar(oM:GetOperation()))
    oM:DeActivate()

    oM:SetOperation(1)
    oM:Activate()
    ConOut(cValToChar(oM:SetValue("ZZ1MASTER", "ZZ1_COD", "Y")) + oM:GetValue("ZZ1MASTER", "ZZ1_COD"))
    oM:DeActivate()

    DbSkip()
    oM:SetOperation(4)
    ConOut(cValToChar(oM:Activate()) + cValToChar("posicionado" $ oM:GetErrorMessage()[6]))
Return
`)
	want := ".T.[      ]0\n.F..T..T..F.\nZZ1MZZ1MZZ1MASTERTeste\n.T.6202612204\n.F.000001\n.F..T."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// mvcFixtureGrid: mestre ZZ1 + itens ZZ2 relacionados por ZZ2_NUM = ZZ1_COD.
const mvcFixtureGrid = `
Static Function PrepG()
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ2','01','ZZ2_FILIAL','C',2,0,'Filial'), ('ZZ2','02','ZZ2_NUM','C',6,0,'Num'), ('ZZ2','03','ZZ2_ITEM','C',2,0,'Item'), ('ZZ2','04','ZZ2_VAL','N',12,2,'Valor')")
    TCSqlExec("CREATE TABLE ZZ2 (ZZ2_FILIAL TEXT DEFAULT '  ', ZZ2_NUM TEXT, ZZ2_ITEM TEXT, ZZ2_VAL NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY, R_E_C_D_E_L_ INTEGER DEFAULT 0)")
    TCSqlExec("INSERT INTO ZZ2 (ZZ2_NUM, ZZ2_ITEM, ZZ2_VAL, D_E_L_E_T_) VALUES ('000001','02',20,' '), ('000001','01',10,' '), ('000001','03',30,'*'), ('000002','01',99,' ')")
Return

Static Function ModelG()
    Local oModel := MPFormModel():New("ZZ1G")
    oModel:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oModel:AddGrid("ZZ2DETAIL", "ZZ1MASTER", FWFormStruct(1, "ZZ2"))
    oModel:SetRelation("ZZ2DETAIL", {{"ZZ2_FILIAL", 'xFilial("ZZ2")'}, {"ZZ2_NUM", "ZZ1_COD"}}, "ZZ2_FILIAL+ZZ2_NUM+ZZ2_ITEM")
Return oModel
`

func TestMVCGridRelacao(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+`
User Function T()
    Local oM, oG
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelG()
    oM:SetOperation(4)
    oM:Activate()
    oG := oM:GetModel("ZZ2DETAIL")
    ConOut(cValToChar(oG:Length()) + oG:GetValue("ZZ2_ITEM") + cValToChar(oG:GetValue("ZZ2_VAL")))
    ConOut(cValToChar(oG:GoLine(2)) + oG:GetValue("ZZ2_ITEM") + cValToChar(oG:GoLine(9)) + cValToChar(oG:GetLine()))
    ConOut(cValToChar(oG:AddLine()) + cValToChar(oG:GetQtdLine()) + cValToChar(oG:IsInserted()) + "[" + oG:GetValue("ZZ2_ITEM") + "]")
    oG:GoLine(1)
    ConOut(cValToChar(oG:DeleteLine()) + cValToChar(oG:IsDeleted(1)) + cValToChar(oG:Length(.T.)) + cValToChar(oG:SetValue("ZZ2_VAL", 1)))
    ConOut(cValToChar(oG:UnDeleteLine()) + cValToChar(oG:IsDeleted()))
    oG:GoLine(2)
    ConOut(cValToChar(oG:SetValue("ZZ2_VAL", 21)) + cValToChar(oG:IsUpdated()) + cValToChar(oG:IsUpdated(1)))
    oG:SetNoInsertLine(.T.)
    oG:SetNoDeleteLine(.T.)
    ConOut(cValToChar(oG:AddLine()) + cValToChar(oG:DeleteLine()) + cValToChar(oG:CanUpdateLine()))
    oM:DeActivate()
    oM:SetOperation(3)
    oM:Activate()
    ConOut(cValToChar(oM:GetModel("ZZ2DETAIL"):Length()))
Return
`)
	want := "20110\n20222\n33.T.[  ]\n.T..T.2.F.\n.T..F.\n.T..T..F.\n0.F..T.\n1"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
