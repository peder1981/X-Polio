package vm

import "testing"

// Grid MVC (FWFormGridModel): SetUniqueLine, SetMaxLine, SetOnlyQuery,
// SetDelAllLine, SetLoadFilter, ClearData/CanClearData, IsEmpty, SetLPost e
// SetFldNoCopy; método inexistente dá o erro medido.
func TestLeva8dMvcGrid(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+mvcFixtureGrid+`
#include "fwmvcdef.ch"
User Function T()
	Local oM, oG, oErr
	Prep()
	PrepG()
	DbSelectArea("ZZ1")
	DbGoTop()
	oM := ModelG()
	oG := oM:GetModel("ZZ2DETAIL")
	oG:SetUniqueLine({"ZZ2_ITEM"})
	oG:SetMaxLine(3)
	oG:SetDelAllLine(.T.)
	oG:SetUseOldGrid(.T.)
	oM:GetModel("ZZ1MASTER"):SetFldNoCopy({"ZZ1_QTD"})
	oM:SetOperation(4)
	oM:Activate()
	ConOut(cValToChar(oG:Length()) + cValToChar(oG:IsEmpty()) + cValToChar(oG:CanClearData()))
	// item repetido: VldData recusa
	oG:AddLine()
	oG:SetValue("ZZ2_ITEM", "01")
	ConOut(cValToChar(oM:VldData()) + "|" + oM:GetErrorMessage()[6])
	oG:SetValue("ZZ2_ITEM", "05")
	ConOut(cValToChar(oM:VldData()))
	// SetMaxLine(3): a quarta linha não entra
	ConOut(cValToChar(oG:AddLine()) + cValToChar(oG:Length()))
	Try
		oG:NaoExiste()
	Catch oErr
		ConOut(oErr:Description + "|" + cValToChar(oErr:GenCode))
	EndTry
	oG:ClearData()
	ConOut(cValToChar(oG:Length()) + cValToChar(oG:IsEmpty()))
	oM:DeActivate()
	// SetLoadFilter: só as linhas do filtro são carregadas
	oM := ModelG()
	oM:GetModel("ZZ2DETAIL"):SetLoadFilter({{"ZZ2_ITEM", "'02'", MVC_LOADFILTER_EQUAL}})
	oM:SetOperation(4)
	oM:Activate()
	ConOut(cValToChar(oM:GetModel("ZZ2DETAIL"):Length()) + oM:GetModel("ZZ2DETAIL"):GetValue("ZZ2_ITEM"))
	oM:DeActivate()
	oM := ModelG()
	oM:GetModel("ZZ2DETAIL"):SetLoadFilter(, "ZZ2_VAL > 15")
	oM:SetOperation(4)
	oM:Activate()
	ConOut(cValToChar(oM:GetModel("ZZ2DETAIL"):Length()) + oM:GetModel("ZZ2DETAIL"):GetValue("ZZ2_ITEM"))
	oM:DeActivate()
	// SetOnlyQuery: o grid não é gravado
	oM := ModelG()
	oM:GetModel("ZZ2DETAIL"):SetOnlyQuery(.T.)
	oM:GetModel("ZZ2DETAIL"):SetLPost({|oGrid| oGrid:GetValue("ZZ2_VAL") < 1000})
	oM:SetOperation(4)
	oM:Activate()
	oM:GetModel("ZZ2DETAIL"):SetValue("ZZ2_VAL", 77)
	ConOut(cValToChar(oM:VldData() .And. oM:CommitData()) + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_VAL = 77")[1]:N))
	oM:GetModel("ZZ2DETAIL"):SetValue("ZZ2_VAL", 5000)
	ConOut(cValToChar(oM:VldData()))
Return
`)
	want := "2.F..T.\n.F.|ZZ2DETAIL: linha 3 repete a linha 1 nos campos ZZ2_ITEM\n.T.\n03\n" +
		"Cannot find method FWFORMGRIDMODEL:NAOEXISTE|13\n0.T.\n102\n102\n.T.0\n.F."
	if out != want {
		t.Fatalf("saída:\n%s\nquero:\n%s", out, want)
	}
}

// FWBulk grava em lote, preenche D_E_L_E_T_/R_E_C_N_O_ e informa o erro;
// FWSX1Util:ExistPergunte consulta o SX1.
func TestLeva8dBulkEPergunte(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
	Local oB, aR
	TCSqlExec("CREATE TABLE ZB1 (ZB1_COD CHAR(3), ZB1_VAL NUMERIC(10,2), D_E_L_E_T_ CHAR(1), R_E_C_N_O_ INTEGER)")
	TCSqlExec("CREATE TABLE SX1 (X1_GRUPO CHAR(10), X1_ORDEM CHAR(2), D_E_L_E_T_ CHAR(1))")
	TCSqlExec("INSERT INTO SX1 VALUES ('PERGA', '01', ' ')")
	ConOut(cValToChar(FWBulk():CanBulk()))
	oB := FWBulk():New("ZB1", 2)
	oB:SetFields({{"ZB1_COD", "C", 3, 0}, {"ZB1_VAL", "N", 10, 2}})
	ConOut(cValToChar(oB:AddData({"001", 10})) + cValToChar(oB:AddData({"002", 20})) + cValToChar(oB:AddData({"003", 30})))
	ConOut(cValToChar(oB:AddData({"004"})) + "|" + oB:GetError())
	ConOut(cValToChar(oB:Close()))
	oB:Destroy()
	aR := TCSqlQuery("SELECT COUNT(*) AS N, MAX(R_E_C_N_O_) AS R, SUM(ZB1_VAL) AS S FROM ZB1 WHERE D_E_L_E_T_ = ' '")
	ConOut(cValToChar(aR[1]:N) + "|" + cValToChar(aR[1]:R) + "|" + cValToChar(aR[1]:S))
	oB := FWBulk():New("NAOTEM")
	oB:SetFields({"X"})
	oB:AddData({"1"})
	ConOut(cValToChar(oB:Flush()) + cValToChar(!Empty(oB:GetError())))
	ConOut(cValToChar(FWSX1Util():ExistPergunte("PERGA")) + cValToChar(FWSX1Util():ExistPergunte("NAOHA")))
Return
`)
	want := ".T.\n.T..T..T.\n.F.|FWBulk: AddData com 1 valores para 2 campos\n.T.\n3|3|60\n.F..T.\n.T..F."
	if out != want {
		t.Fatalf("saída:\n%s\nquero:\n%s", out, want)
	}
}

// FWSM0Util:setSM0PositionBycFilAnt posiciona o SM0 na filial corrente sem
// trocar a área de trabalho.
func TestLeva8dSM0PosFilAnt(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
	Private cEmpAnt := "01", cFilAnt := "02"
	TCSqlExec("CREATE TABLE SM0 (M0_CODIGO CHAR(2), M0_CODFIL CHAR(2), M0_NOME CHAR(10), D_E_L_E_T_ CHAR(1), R_E_C_N_O_ INTEGER)")
	TCSqlExec("INSERT INTO SM0 VALUES ('01', '01', 'MATRIZ', ' ', 1)")
	TCSqlExec("INSERT INTO SM0 VALUES ('01', '02', 'FILIAL', ' ', 2)")
	TCSqlExec("CREATE TABLE ZZ9 (ZZ9_COD CHAR(2), D_E_L_E_T_ CHAR(1), R_E_C_N_O_ INTEGER)")
	DbSelectArea("ZZ9")
	ConOut(cValToChar(FWSM0Util():setSM0PositionBycFilAnt()) + Alias() + "|" + AllTrim(SM0->M0_NOME))
Return
`)
	if out != ".T.ZZ9|FILIAL" {
		t.Fatalf("saída %q", out)
	}
}
