package vm

import "testing"

func TestLeva6TelaMedidoEmJob(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    ConOut(cValToChar(ProcessMessages()) + " " + cValToChar(ProcessMessage()))
    Try
        ApMsgNoYes("x", "t")
    Catch oE
        ConOut(oE:Description)
    EndTry
    Try
        FWAlertSucesS("x", "t")
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	want := ".F. .T.\nJOB threads doesn't support remote/visual components.\nJOB threads doesn't support remote/visual components."
	if out != want {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6TelaMensagensComInterface(t *testing.T) {
	out := rodaComDlg(t, &dlgUI{}, `
User Function T()
    ConOut(cValToChar(ApMsgNoYes("x", "t")) + cValToChar(FWAlertNoYes("x", "t")) + cValToChar(FWAlertSucesS("x", "t")))
Return
`)
	if out != ".F..F..T." {
		t.Fatalf("saida %q", out)
	}
}
