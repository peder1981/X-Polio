package vm

import "testing"

// I2: Try/Catch dentro de ponto de entrada (laço runFrameSync) e de função
// chamada por bloco do modelo (callBlockSync) captura o erro ali mesmo.
func TestMVCTryCatchEmPEEBloco(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local oM
    Prep()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelDef()
    oM:SetOperation(4)
    oM:Activate()
    ConOut(cValToChar(oM:VldData()))
    oM:DeActivate()
    oM := MPFormModel():New("ZZ1X", , {|o| Chk()})
    oM:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oM:SetOperation(4)
    oM:Activate()
    ConOut(cValToChar(oM:VldData()))
Return

User Function ZZ1M()
    Local aP := PARAMIXB, oErr
    If aP[2] == "MODELPOS"
        Try
            UserException("boom")
        Catch oErr
            ConOut("pe:" + oErr:Description)
        EndTry
    EndIf
Return .T.

Static Function Chk()
    Local oErr, lOk := .F.
    Try
        UserException("bloco")
    Catch oErr
        ConOut("bloco:" + oErr:Description)
        lOk := .T.
    EndTry
Return lOk

`)
	if want := "pe:boom\n.T.\nbloco:bloco\n.T."; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// I3: ativar e desativar um segundo modelo devolve o FWModelActive ao primeiro.
func TestMVCModeloAtivoEmPilha(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local oA, oB
    Prep()
    DbSelectArea("ZZ1")
    DbGoTop()
    oA := ModelDef()
    oA:SetOperation(4)
    oA:Activate()
    oB := MPFormModel():New("ZZ1B")
    oB:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oB:SetOperation(1)
    oB:Activate()
    ConOut(FWModelActive():GetId())
    oB:DeActivate()
    ConOut(FWModelActive():GetId() + "|" + cValToChar(FWFldGet("ZZ1_QTD")))
Return
`)
	if want := "ZZ1B\nZZ1M|5"; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// I4: as variáveis de memória do modelo somem no DeActivate (o campo da
// área volta a valer) e a Private que já existia volta ao valor dela.
func TestMVCMemvarsRestauradasNoDeActivate(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local oM
    Private ZZ1_DT := "minha"
    Prep()
    DbSelectArea("ZZ1")
    DbGoTop()
    oM := ModelDef()
    oM:SetOperation(4)
    oM:Activate()
    oM:SetValue("ZZ1MASTER", "ZZ1_QTD", 9)
    ConOut(cValToChar(M->ZZ1_QTD))
    oM:DeActivate()
    ConOut(cValToChar(ZZ1_QTD) + "|" + ZZ1_DT)
Return
`)
	if want := "9\n5|minha"; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
