package vm

import "testing"

const mvcFixtureEvt = `
Class EvT From FWModelEvent
    Method New() Constructor
    Method VldActivate(oModel, cId)
    Method Activate(oModel, lCopy)
    Method FieldPreVld(oSub, cId, cAction, cFld, xVal)
    Method GridLinePreVld(oSub, cId, nLine, cAction, cFld, xVal, xCur)
    Method GridLinePosVld(oSub, cId, nLine)
    Method ModelPosVld(oModel, cId)
    Method BeforeTTS(oModel, cId)
    Method InTTS(oModel, cId)
    Method AfterTTS(oModel, cId)
    Method DeActivate(oModel)
EndClass

Method New() Class EvT
    _Super:New()
Return Self

Method VldActivate(oModel, cId) Class EvT
    cLog += "VA" + cId + ";"
Return .T.

Method Activate(oModel, lCopy) Class EvT
    cLog += "A" + cValToChar(lCopy) + ";"
Return

Method FieldPreVld(oSub, cId, cAction, cFld, xVal) Class EvT
    cLog += "FP" + cId + cAction + AllTrim(cFld) + ";"
Return xVal != 99

Method GridLinePreVld(oSub, cId, nLine, cAction, cFld, xVal, xCur) Class EvT
    cLog += "LP" + cValToChar(nLine) + cAction + ";"
Return !(cAction == "DELETE" .And. nLine == 2)

Method GridLinePosVld(oSub, cId, nLine) Class EvT
    cLog += "LV" + cValToChar(nLine) + ";"
Return .T.

Method ModelPosVld(oModel, cId) Class EvT
    cLog += "MV;"
Return lPosOk

Method BeforeTTS(oModel, cId) Class EvT
    cLog += "B;"
Return

Method InTTS(oModel, cId) Class EvT
    cLog += "I;"
Return

Method AfterTTS(oModel, cId) Class EvT
    cLog += "T;"
Return

Method DeActivate(oModel) Class EvT
    cLog += "D;"
Return

User Function ZZ1G()
    Local aP := PARAMIXB
    cLog += "<" + aP[2]
    If aP[2] == "FORMPRE"
        cLog += aP[4] + AllTrim(aP[5])
    ElseIf aP[2] == "FORMLINEPRE"
        cLog += cValToChar(aP[4]) + aP[5]
    ElseIf aP[2] $ "FORMCOMMITTTSPRE/FORMCOMMITTTSPOS"
        cLog += aP[3] + cValToChar(aP[4])
    EndIf
    cLog += ">;"
Return .T.

User Function PEX()
Return Len(PARAMIXB) * 10
`

// Eventos FWModelEvent (InstallEvent) e ponto de entrada MVC (User Function
// com o ID do MPFormModel, PARAMIXB {oObj, cIdPonto, cIdModel, ...}).
func TestMVCEventos(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+`
User Function T()
    Local oM, oG, oM2
    Private cLog := "", lPosOk := .F.
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelG()
    oM:InstallEvent("EVT", , EvT():New())
    oM:SetOperation(4)
    ConOut(cValToChar(oM:Activate()) + "|" + cLog)
    cLog := ""
    ConOut(cValToChar(oM:SetValue("ZZ1MASTER", "ZZ1_QTD", 99)) + oM:GetErrorMessage()[6] + "|" + cValToChar(oM:SetValue("ZZ1MASTER", "ZZ1_QTD", 7)) + "|" + cLog)
    cLog := ""
    oG := oM:GetModel("ZZ2DETAIL")
    oG:GoLine(2)
    ConOut(cValToChar(oG:DeleteLine()) + cValToChar(oG:IsDeleted()) + "|" + cLog)
    cLog := ""
    oG:GoLine(1)
    ConOut(cValToChar(oG:SetValue("ZZ2_VAL", 11)) + cValToChar(oG:DeleteLine()) + "|" + cLog)
    cLog := ""
    ConOut(cValToChar(oM:VldData()) + "|" + cLog)
    lPosOk := .T.
    cLog := ""
    ConOut(cValToChar(oM:VldData()) + cValToChar(oM:CommitData()) + "|" + cLog)
    ConOut(cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1")[1]:Q) + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '")[1]:N))
    cLog := ""
    oM:CancelData()
    oM:DeActivate()
    ConOut(cLog)
    cLog := ""
    oM2 := FWFormModel():New("ZZ1G")
    oM2:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oM2:SetOperation(1)
    oM2:Activate()
    ConOut("[" + cLog + "]")
    ConOut(cValToChar(ExistBlock("ZZ1G")) + cValToChar(ExistBlock("NAOHA")) + cValToChar(ExecBlock("PEX", .F., .F., {1, 2})) + Type("PARAMIXB"))
Return
`+mvcFixtureEvt)
	want := ".T.|VAZZ1G;<MODELVLDACTIVE>;A.F.;\n" +
		".F.ZZ1MASTER: setvalue recusado pela pré-validação|.T.|<MODELPRE>;FPZZ1MASTERSETVALUEZZ1_QTD;<MODELPRE>;FPZZ1MASTERSETVALUEZZ1_QTD;<FORMPRESETVALUEZZ1_QTD>;\n" +
		".F..F.|<MODELPRE>;LP2DELETE;\n" +
		".T..T.|<MODELPRE>;LP1SETVALUE;<FORMLINEPRE1SETVALUE>;<MODELPRE>;LP1DELETE;<FORMLINEPRE1DELETE>;\n" +
		".F.|LV2;<FORMLINEPOS>;<FORMPOS>;<FORMPOS>;MV;\n" +
		".T..T.|LV2;<FORMLINEPOS>;<FORMPOS>;<FORMPOS>;MV;<MODELPOS>;B;<FORMCOMMITTTSPREZZ1MASTER.F.>;<FORMCOMMITTTSPOSZZ1MASTER.F.>;<FORMCOMMITTTSPREZZ2DETAIL.F.>;<FORMCOMMITTTSPOSZZ2DETAIL.F.>;I;<MODELCOMMITTTS>;T;<MODELCOMMITNTTS>;\n" +
		"71\n" +
		"<MODELCANCEL>;D;\n" +
		"[]\n" +
		".T..F.20U"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestMVCMenuRotAuto(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+`
User Function T()
    Local aR, oM, lOk, aQ
    Private lMsErroAuto := .F.
    Prep()
    PrepG()
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('ZZ1','1','ZZ1_FILIAL+ZZ1_COD')")
    aR := FWMVCMenu("ZZ1TST")
    ConOut(cValToChar(Len(aR)) + aR[1][1] + aR[1][2] + cValToChar(aR[1][4]) + "|" + aR[3][1] + aR[3][2] + cValToChar(aR[3][4]) + cValToChar(aR[3][5]) + "|" + aR[7][1] + cValToChar(aR[7][4]))
    oM := ModelG()
    lOk := FWMVCRotAuto(oM, "ZZ1", 3, {{"ZZ1MASTER", {{"ZZ1_COD", "000009", Nil}, {"ZZ1_QTD", 3, Nil}}}, {"ZZ2DETAIL", {{{"ZZ2_ITEM", "01", Nil}, {"ZZ2_VAL", 5, Nil}}, {{"ZZ2_ITEM", "02", Nil}, {"ZZ2_VAL", 6, Nil}}}}})
    aQ := TCSqlQuery("SELECT COUNT(*) AS N, SUM(ZZ2_VAL) AS S FROM ZZ2 WHERE ZZ2_NUM = '000009' AND D_E_L_E_T_ = ' '")
    ConOut(cValToChar(lOk) + cValToChar(oM:IsActive()) + cValToChar(aQ[1]:N) + cValToChar(aQ[1]:S) + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1 WHERE ZZ1_COD = '000009'")[1]:Q))
    DbSelectArea("ZZ1")
    DbGoBottom()
    lOk := FWMVCRotAuto(oM, "ZZ1", 4, {{"ZZ1MASTER", {{"ZZ1_COD", "000001", Nil}, {"ZZ1_QTD", 8, Nil}}}, {"ZZ2DETAIL", {{{"LINPOS", "ZZ2_ITEM", "02"}, {"AUTDELETA", "S", Nil}}, {{"LINPOS", "ZZ2_ITEM", "01"}, {"ZZ2_VAL", 15, Nil}}, {{"ZZ2_ITEM", "05", Nil}, {"ZZ2_VAL", 50, Nil}}}}})
    aQ := TCSqlQuery("SELECT COUNT(*) AS N, SUM(ZZ2_VAL) AS S FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '")
    ConOut(cValToChar(lOk) + cValToChar(aQ[1]:N) + cValToChar(aQ[1]:S) + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1 WHERE ZZ1_COD = '000001'")[1]:Q) + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1 WHERE ZZ1_COD = '000009'")[1]:Q))
    lOk := FWMVCRotAuto(oM, "ZZ1", 4, {{"ZZ1MASTER", {{"ZZ1_COD", "000001", Nil}, {"ZZ1_NAOHA", 1, Nil}}}})
    ConOut(cValToChar(lOk) + cValToChar(lMsErroAuto) + "|" + oM:GetErrorMessage()[6])
    lMsErroAuto := .F.
    lOk := FWMVCRotAuto(oM, "ZZ1", 5, {{"ZZ1MASTER", {{"ZZ1_COD", "000009", Nil}}}})
    ConOut(cValToChar(lOk) + cValToChar(lMsErroAuto) + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZZ1 WHERE D_E_L_E_T_ = ' '")[1]:N) + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000009' AND D_E_L_E_T_ = ' '")[1]:N))
Return
`)
	want := "7PesquisarPesqBrw1|IncluirVIEWDEF.ZZ1TST30|Copiar9\n" +
		".T..F.2113\n" +
		".T.26583\n" +
		".F..T.|ZZ1MASTER: campo ZZ1_NAOHA não existe\n" +
		".T..F.10"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
