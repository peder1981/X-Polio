package vm

import "testing"

// TButton e EnchoiceBar viram botões do diálogo; o clique roda o bloco.
func TestLeva3eBotoes(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(1, nil)}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, nOpc := 0, aButtons := {{"IMPRIME", {|| nOpc := 9}, "Imprimir"}}
    Local oBrush := TBrush():New(, 0)
    Local oBmp := LoadBitmap(GetResources(), "OK")
    DEFINE MSDIALOG oDlg TITLE "Tela" FROM 0, 0 TO 200, 300 PIXEL
    TButton():New(10, 10, "Extra", oDlg, {|| nOpc := 7}, 40, 12,,,, .T.)
    ACTIVATE MSDIALOG oDlg CENTERED ON INIT EnchoiceBar(oDlg, {|| nOpc := 1, oDlg:End()}, {|| oDlg:End()},, aButtons)
    ConOut(cValToChar(nOpc))
Return
`)
	if len(ui.specs) != 1 {
		t.Fatalf("specs %+v", ui.specs)
	}
	var nomes []string
	for _, b := range ui.specs[0].Buttons {
		nomes = append(nomes, b.Text)
	}
	if out != "1" || len(nomes) != 4 || nomes[0] != "Extra" || nomes[1] != "Confirmar" || nomes[2] != "Cancelar" || nomes[3] != "Imprimir" {
		t.Fatalf("saida %q botoes %v", out, nomes)
	}
}

// FormBatch mostra o texto e os botões; o botão roda o bloco e a tela só
// fecha com FechaBatch().
func TestLeva3eFormBatch(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(0, nil), clica(1, nil)}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local aSays := {"Linha 1", "Linha 2"}, aButtons := {}, nOpc := 0, nVez := 0
    aAdd(aButtons, {5, .T., {|| nVez++}})
    aAdd(aButtons, {1, .T., {|| nOpc := 1, FechaBatch()}})
    aAdd(aButtons, {2, .T., {|| FechaBatch()}})
    FormBatch("Rotina", aSays, aButtons)
    ConOut(cValToChar(nOpc) + cValToChar(nVez))
Return
`)
	if out != "11" || len(ui.specs) != 2 || ui.specs[0].Title != "Rotina" || len(ui.specs[0].Buttons) != 3 || ui.specs[0].Buttons[0].Text != "Parâmetros" {
		t.Fatalf("saida %q specs %+v", out, ui.specs)
	}
}

// MsObjSize reparte a área na vertical: objeto com lDimensionaAltura .F.
// mantém a altura, os .T. dividem o que sobra (separação entre objetos).
func TestLeva3eMsObjSize(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local aPos := MsObjSize({0, 0, 400, 300, 3, 3}, {{100, 50, .T., .F.}, {100, 100, .T., .T.}, {100, 30, .T., .F.}})
    ConOut(cValToChar(Len(aPos)) + "|" + cValToChar(aPos[1][1]) + "," + cValToChar(aPos[1][3]) + "|" + cValToChar(aPos[2][1]) + "," + cValToChar(aPos[2][3]) + "|" + cValToChar(aPos[3][1]) + "," + cValToChar(aPos[3][3]) + "," + cValToChar(aPos[3][4]))
Return
`)
	if want := "3|0,50|53,367|370,400,300"; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
}
