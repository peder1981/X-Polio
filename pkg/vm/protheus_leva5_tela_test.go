package vm

import "testing"

func gridDoSpec(s dialogSpec) *dlgControl {
	for _, r := range s.Rows {
		for _, c := range r {
			if c.Kind == "grid" {
				return c
			}
		}
	}
	return nil
}

func TestLeva5MsGetDados(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { // escolhe a linha 2 e fecha
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{gridDoSpec(s).Name: "2"}}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
    Private aHeader := {{"Codigo", "COD", "@!", 6, 0, "", "", "C"}, {"Qtd", "QTD", "", 3, 0, "", "", "N"}}
    Private aCols := {{"A", 5, .F.}, {"B", 0, .F.}, {"C", 7, .T.}}
    Private n := 1
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDados():New(10, 5, 120, 190, 3, "U_LinOk()", "AllwaysTrue()", "", .T., {"QTD"}, , , 99, , , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(oGet:nAt) + " " + cValToChar(oGet:oBrowse:nAt))
    oGet:ForceRefresh()
    oGet:Refresh()
    oGet:GoTop()
    ConOut(cValToChar(oGet:nAt))
    ConOut(cValToChar(oGet:LinhaOk()) + " " + cValToChar(oGet:TudoOk()))
    GetDRefresh()
Return

User Function LinOk()
    ConOut("linok n=" + cValToChar(n))
Return aCols[n][2] > 0
`)
	if len(ui.specs) == 0 {
		t.Fatalf("sem diálogo; saida %q", out)
	}
	g := gridDoSpec(ui.specs[0])
	if g == nil || len(g.Columns) != 2 || g.Columns[0].Label != "Codigo" || len(g.Items) != 3 ||
		g.Items[0]["1"] != "A" || g.Items[2]["2"] != "7" {
		t.Fatalf("grade: %+v", g)
	}
	if out != "2 2\n1\nlinok n=1\n.T. .T." {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5MsGetDadosValidaLinhaEscolhida(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{gridDoSpec(s).Name: "2"}}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
    Private aHeader := {{"Qtd", "QTD", "", 3, 0, "", "", "N"}}
    Private aCols := {{5, .F.}, {0, .F.}}
    Private n := 1
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDados():New(10, 5, 120, 190, 3, "aCols[n][1] > 0", "Len(aCols) > 1", , , , , , , , , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(oGet:LinhaOk()) + cValToChar(oGet:TudoOk()) + cValToChar(n))
Return
`)
	if out != ".F..T.2" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5GetDadosSemJanela(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oGet
    Private aHeader := {}
    Private aCols := {}
    Try
        oGet := MsGetDados():New(10, 5, 120, 190, 3)
    Catch oE
        ConOut("erro:" + oE:Description)
    EndTry
    ConOut(ValType(oGet))
Return
`)
	if out != "erro:MsGetDados: sem janela (DEFINE MSDIALOG) para a grade\nU" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5FWDialogModal(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(1, nil)}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oModal := FWDialogModal():New()
    Private cQuem := "nada"
    oModal:SetTitle("Modal")
    oModal:SetSize(200, 300)
    oModal:EnableAllClient()
    oModal:CreateDialog()
    oModal:AddButton("Salvar", {|| cQuem := "salvar"}, "Salvar")
    oModal:AddOkButton({|| cQuem := "ok"})
    oModal:AddCloseButton()
    oModal:Activate()
    ConOut(cQuem)
    oModal:DeActivate()
Return
`)
	if out != "ok" {
		t.Fatalf("saida %q", out)
	}
	s := ui.specs[0]
	if s.Title != "Modal" || len(s.Buttons) != 3 || s.Buttons[0].Text != "Salvar" || s.Buttons[1].Text != "Confirmar" || s.Buttons[2].Text != "Fechar" {
		t.Fatalf("spec: %+v", s)
	}
}

func TestLeva5FWDialogModalPainelEFWLayer(t *testing.T) {
	ui := &dlgUI{}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oModal := FWDialogModal():New()
    Local oLayer := FWLayer():New()
    Local oPanel
    oModal:SetTitle("Painel")
    oModal:CreateDialog()
    oPanel := oModal:GetPanelMain()
    oLayer:Init(oPanel)
    oLayer:AddLine("L1", 100, .F.)
    oLayer:AddCollumn("C1", 100, .T., "L1")
    oLayer:AddWindow("C1", "W1", "Titulo", 100, .F., .F., , "L1")
    oLayer:SetColSplit("C1", 1, "L1")
    @ 5, 5 SAY "dentro" OF oLayer:GetWinPanel("C1", "W1", "L1") PIXEL
    ConOut(ValType(oLayer:GetColPanel("C1", "L1")) + ValType(oLayer:GetLinePanel("L1")))
    oModal:Activate()
Return
`)
	if out != "OO" {
		t.Fatalf("saida %q", out)
	}
	if len(ui.specs) != 1 || len(ui.specs[0].Rows) != 1 || ui.specs[0].Rows[0][0].Text != "dentro" {
		t.Fatalf("spec: %+v", ui.specs)
	}
}

func TestLeva5FWDialogModalSemInterface(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oModal := FWDialogModal():New()
    ConOut(ValType(oModal))
    Try
        oModal:CreateDialog()
        oModal:Activate()
    Catch oE
        ConOut("capturou " + oE:Description)
    EndTry
Return
`)
	if out != "O\ncapturou MSDIALOG: requer o modo web (advplc serve)" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5TWBrowse(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{gridDoSpec(s).Name: "3"}}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg
    Private oBrw
    Private aDados := {{"A", 1}, {"B", 2}, {"C", 3}}
    DEFINE MSDIALOG oDlg TITLE "Lista" FROM 0,0 TO 300,400 PIXEL
    oBrw := TWBrowse():New(5, 5, 190, 100, , {"Letra", "Num"}, {30, 30}, oDlg)
    oBrw:SetArray(aDados)
    oBrw:bLine := {|| {aDados[oBrw:nAt][1], aDados[oBrw:nAt][2] * 10}}
    @ 130, 5 BUTTON "Ok" ACTION (oBrw:nAt := oBrw:nAt) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    oBrw:Refresh()
    ConOut(cValToChar(oBrw:nAt) + aDados[oBrw:nAt][1])
Return
`)
	if out != "3C" {
		t.Fatalf("saida %q", out)
	}
	g := gridDoSpec(ui.specs[0])
	if g == nil || g.Mark || len(g.Columns) != 2 || g.Columns[1].Label != "Num" || len(g.Items) != 3 ||
		g.Items[1]["1"] != "B" || g.Items[2]["2"] != "30" {
		t.Fatalf("grade: %+v", g)
	}
}

func TestLeva5TCBrowseSemBLine(t *testing.T) {
	ui := &dlgUI{}
	rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oBrw
    Local aDados := {{"A", 1}, {"B", 2}}
    DEFINE MSDIALOG oDlg TITLE "Lista" FROM 0,0 TO 300,400 PIXEL
    oBrw := TCBrowse():New(5, 5, 190, 100, , , , oDlg)
    oBrw:SetArray(aDados)
    ACTIVATE MSDIALOG oDlg CENTERED
Return
`)
	g := gridDoSpec(ui.specs[0])
	if g == nil || len(g.Columns) != 2 || len(g.Items) != 2 || g.Items[1]["1"] != "B" || g.Items[1]["2"] != "2" {
		t.Fatalf("grade: %+v", g)
	}
}

func TestLeva5TelaFuncoesSimples(t *testing.T) {
	ui := &dlgUI{}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg
    ConOut(ValType(GetWndDefault()))
    DEFINE MSDIALOG oDlg TITLE "X" FROM 0,0 TO 300,400 PIXEL
    ConOut(ValType(GetWndDefault()))
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(ValType(GetWndDefault()))
    ConOut(ValType(SysRefresh()) + ValType(MsProcTxt("lendo")))
Return
`)
	if out != "U\nO\nU\nUU" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5FilBrowse(t *testing.T) {
	out := rodaComBanco(t, leva4Trb+`
User Function T()
    Local aIndex := {}
    Local cS := ""
    Trb()
    FilBrowse("TRB", @aIndex, "VAL > 15")
    TRB->(DbGoTop())
    While !TRB->(Eof())
        cS += AllTrim(TRB->COD)
        TRB->(DbSkip())
    EndDo
    ConOut(cS + cValToChar(Len(aIndex)))
    EndFilBrw("TRB", aIndex)
    cS := ""
    TRB->(DbGoTop())
    While !TRB->(Eof())
        cS += AllTrim(TRB->COD)
        TRB->(DbSkip())
    EndDo
    ConOut(cS)
Return
`)
	if out != "231\n123" {
		t.Fatalf("saida %q", out)
	}
}
