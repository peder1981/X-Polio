package vm

import (
	"strings"
	"testing"
)

// FWWizardControl (uso real em fontes de cliente): sem tela, Activate percorre
// os passos como se o usuário avançasse em cada um; um NextAction .F. para ali.
func TestFWWizardControlPercorrePassos(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local oW, oP, cS := "", oErr
	oW := FWWizardControl():New(, {100, 200})
	oW:ActiveUISteps()
	oP := oW:AddStep("1")
	oP:SetStepDescription("Um")
	oP:SetConstruction({|oPnl| cS += "c1:" + Upper(oPnl:ClassName()) + ";"})
	oP:SetNextAction({|| cS += "n1;", .T.})
	oP:SetCancelAction({|| .T.})
	oP := oW:AddStep("2", {|oPnl| cS += "c2;"})
	oP:SetPrevAction({|| .T.})
	oP:SetPrevWhen({|| .T.})
	oP:SetNextWhen({|| .T.})
	oP:SetNextAction({|| cS += "n2;", .F.})
	oP := oW:AddStep("3", {|oPnl| cS += "c3;"})
	oW:Activate()
	oW:Destroy()
	Try
		oW:MetodoInventado()
		cS += "silencio"
	Catch oErr
		cS += cValToChar(oErr:GenCode)
	EndTry
	ConOut(cS)
Return
`)
	if !strings.Contains(out, "c1:TPANEL;n1;c2;n2;13") || strings.Contains(out, "c3") {
		t.Fatalf("saída: %q", out)
	}
}

// APWizard():New(...) devolve o assistente (antes devolvia Nil) e método
// inexistente dá o erro medido.
func TestAPWizardNewDevolveObjeto(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local oW, cS := "", oErr, lOk
	oW := APWizard():New("cab", "msg", "tit", "txt", {|| cS += "n1;", .T.}, {|| cS += "f;", .T.})
	oW:NewPanel("cab2", "msg2", Nil, {|| cS += "n2;", .T.}, {|| cS += "f2;", .T.})
	lOk := oW:Activate()
	cS += cValToChar(lOk) + ";"
	Try
		oW:MetodoInventado()
		cS += "silencio"
	Catch oErr
		cS += cValToChar(oErr:GenCode)
	EndTry
	ConOut(cS)
Return
`)
	if !strings.Contains(out, "n1;n2;f2;.T.;13") {
		t.Fatalf("saída: %q", out)
	}
}

// Propriedades do APWizard que os fontes reais leem: oMPanel (um painel por
// NewPanel), nPanel (painel corrente), botões e janela.
func TestAPWizardPropriedades(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local oW, cS := ""
	oW := APWizard():New("cab", "msg", "tit", "txt", {|| .T.}, {|| .T.})
	oW:NewPanel("cab2", "msg2", Nil, {|| cS += "p" + cValToChar(oW:nPanel) + ";", .T.}, {|| .T.})
	cS += cValToChar(Len(oW:oMPanel)) + ":" + Upper(oW:oMPanel[2]:ClassName()) + ";"
	cS += ValType(oW:oFinish) + ValType(oW:oCancel) + ValType(oW:oDlg) + ";"
	cS += cValToChar(oW:nPanel) + ";"
	oW:Activate()
	ConOut(cS)
Return
`)
	if !strings.Contains(out, "2:TPANEL;OOO;1;p2;") {
		t.Fatalf("saída: %q", out)
	}
}

// SetFinish logo após DEFINE WIZARD ... NOFIRSTPANEL FINISH (uso real): o
// Activate conclui pelo FINISH do próprio assistente.
func TestAPWizardSetFinish(t *testing.T) {
	out := leva8dRoda(t, `
#include "totvs.ch"
User Function T()
	Local oWizard, lUpdate := .F.
	DEFINE WIZARD oWizard TITLE "t" HEADER "h" PANEL NOFIRSTPANEL FINISH {|| lUpdate := .T.}
	oWizard:SetFinish()
	ACTIVATE WIZARD oWizard CENTERED
	ConOut("upd=" + cValToChar(lUpdate))
Return
`)
	if !strings.Contains(out, "upd=.T.") {
		t.Fatalf("saída: %q", out)
	}
}
