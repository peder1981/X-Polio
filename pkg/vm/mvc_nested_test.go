package vm

import "testing"

// ZZ3: complemento 1:1 do ZZ1 (submodelo de campos com relação).
// ZZ4: filhos de cada item do ZZ2 (grid dentro de grid).
const mvcFixtureNested = `
Static Function PrepN()
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ3','01','ZZ3_FILIAL','C',2,0,'Filial'), ('ZZ3','02','ZZ3_NUM','C',6,0,'Num'), ('ZZ3','03','ZZ3_OBS','C',10,0,'Obs')")
    TCSqlExec("CREATE TABLE ZZ3 (ZZ3_FILIAL TEXT DEFAULT '  ', ZZ3_NUM TEXT, ZZ3_OBS TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY, R_E_C_D_E_L_ INTEGER DEFAULT 0)")
    TCSqlExec("INSERT INTO ZZ3 (ZZ3_FILIAL, ZZ3_NUM, ZZ3_OBS) VALUES ('  ', '000001', 'ORIGINAL')")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ4','01','ZZ4_FILIAL','C',2,0,'Filial'), ('ZZ4','02','ZZ4_NUM','C',6,0,'Num'), ('ZZ4','03','ZZ4_ITEM','C',2,0,'Item'), ('ZZ4','04','ZZ4_SEQ','C',2,0,'Seq')")
    TCSqlExec("CREATE TABLE ZZ4 (ZZ4_FILIAL TEXT DEFAULT '  ', ZZ4_NUM TEXT, ZZ4_ITEM TEXT, ZZ4_SEQ TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY, R_E_C_D_E_L_ INTEGER DEFAULT 0)")
    TCSqlExec("INSERT INTO ZZ4 (ZZ4_FILIAL, ZZ4_NUM, ZZ4_ITEM, ZZ4_SEQ) VALUES ('  ','000001','01','A1'), ('  ','000001','02','B1'), ('  ','000001','02','B2')")
Return

Static Function ModelN()
    Local oModel := ModelG()
    oModel:AddFields("ZZ3DETAIL", "ZZ1MASTER", FWFormStruct(1, "ZZ3"))
    oModel:SetRelation("ZZ3DETAIL", {{"ZZ3_FILIAL", 'xFilial("ZZ3")'}, {"ZZ3_NUM", "ZZ1_COD"}})
    oModel:AddGrid("ZZ4DETAIL", "ZZ2DETAIL", FWFormStruct(1, "ZZ4"))
    oModel:SetRelation("ZZ4DETAIL", {{"ZZ4_FILIAL", 'xFilial("ZZ4")'}, {"ZZ4_NUM", "ZZ1_COD"}, {"ZZ4_ITEM", "ZZ2_ITEM"}}, "ZZ4_FILIAL+ZZ4_SEQ")
Return oModel

Static Function Q(cSql)
Return cValToChar(TCSqlQuery(cSql)[1]:N)
`

// C3: o submodelo de campos secundário é carregado pela relação e gravado.
func TestMVCFieldsSecundario(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+mvcFixtureNested+`
User Function T()
    Local oM
    Prep()
    PrepG()
    PrepN()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelN()
    oM:SetOperation(4)
    oM:Activate()
    ConOut(oM:GetValue("ZZ3DETAIL", "ZZ3_OBS"))
    oM:SetValue("ZZ3DETAIL", "ZZ3_OBS", "NOVO")
    ConOut(cValToChar(oM:VldData()) + cValToChar(oM:CommitData()) + Q("SELECT COUNT(*) AS N FROM ZZ3 WHERE RTRIM(ZZ3_OBS) = 'NOVO'") + Q("SELECT COUNT(*) AS N FROM ZZ3"))
    oM:DeActivate()
    // inclusão: o complemento nasce com a chave do pai
    oM:SetOperation(3)
    oM:Activate()
    oM:SetValue("ZZ1MASTER", "ZZ1_COD", "000007")
    oM:SetValue("ZZ3DETAIL", "ZZ3_OBS", "NOVA")
    oM:GetModel("ZZ2DETAIL"):SetValue("ZZ2_ITEM", "01")
    ConOut(cValToChar(oM:VldData() .And. oM:CommitData()) + Q("SELECT COUNT(*) AS N FROM ZZ3 WHERE ZZ3_NUM = '000007' AND RTRIM(ZZ3_OBS) = 'NOVA'"))
Return
`)
	want := "ORIGINAL  \n.T..T.11\n.T.1" // C completado até o tamanho, como no Protheus
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// I1: grid dentro de grid — cada linha do pai tem os próprios filhos.
func TestMVCGridDentroDeGrid(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+mvcFixtureNested+`
User Function T()
    Local oM, oI, oF
    Prep()
    PrepG()
    PrepN()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelN()
    oM:SetOperation(4)
    oM:Activate()
    oI := oM:GetModel("ZZ2DETAIL")
    oF := oM:GetModel("ZZ4DETAIL")
    // ordem do ZZ2: item 01, item 02
    ConOut(oI:GetValue("ZZ2_ITEM") + ":" + cValToChar(oF:Length()) + oF:GetValue("ZZ4_SEQ"))
    oI:GoLine(2)
    ConOut(oI:GetValue("ZZ2_ITEM") + ":" + cValToChar(oF:Length()) + oF:GetValue("ZZ4_SEQ"))
    oF:AddLine()
    oF:SetValue("ZZ4_SEQ", "B3")
    oI:GoLine(1)
    oF:SetValue("ZZ4_SEQ", "A9")
    oI:GoLine(2)
    ConOut(cValToChar(oF:Length()) + oF:GetValue("ZZ4_SEQ", 3))
    // item novo: começa sem filhos gravados; o filho herda ZZ4_ITEM do item
    oI:AddLine()
    oI:SetValue("ZZ2_ITEM", "05")
    ConOut(cValToChar(oF:Length()) + "[" + oF:GetValue("ZZ4_SEQ") + "]")
    oF:SetValue("ZZ4_SEQ", "E1")
    // apagar o item 02 apaga os filhos dele
    oI:GoLine(2)
    oI:DeleteLine()
    ConOut(cValToChar(oM:VldData()) + cValToChar(oM:CommitData()))
    ConOut(Q("SELECT COUNT(*) AS N FROM ZZ4 WHERE ZZ4_ITEM = '01' AND ZZ4_SEQ = 'A9' AND D_E_L_E_T_ = ' '") + Q("SELECT COUNT(*) AS N FROM ZZ4 WHERE ZZ4_ITEM = '02' AND D_E_L_E_T_ = ' '") + Q("SELECT COUNT(*) AS N FROM ZZ4 WHERE ZZ4_ITEM = '05' AND ZZ4_SEQ = 'E1' AND ZZ4_NUM = '000001'"))
Return
`)
	want := "01:1A1\n02:2B1\n3B3\n1[  ]\n.T..T.\n101"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
