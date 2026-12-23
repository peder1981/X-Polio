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
