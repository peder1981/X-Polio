package vm

import (
	"strings"
	"testing"
)

// TTimer ativo no MSDIALOG vai no spec; cada "timer" que a UI devolve roda o
// bloco (com o GET digitado já gravado) e a tela é redesenhada; oDlg:End()
// no bloco encerra o ACTIVATE.
func TestTTimerNoDialogo(t *testing.T) {
	tick := func(nome string) func(s dialogSpec) dialogAction {
		return func(s dialogSpec) dialogAction {
			if len(s.Timers) != 1 || s.Timers[0].Interval != 250 {
				t.Fatalf("timers no spec: %+v", s.Timers)
			}
			return dialogAction{Action: "timer", Index: s.Timers[0].Index, Data: dados(s, map[string]string{"cTxt": nome})}
		}
	}
	ui := &dlgUI{resp: []func(s dialogSpec) dialogAction{tick("a"), tick("b"), tick("c")}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oTmr, oTm2, nN := 0, cTxt := Space(5)
    DEFINE MSDIALOG oDlg TITLE "t" FROM 0, 0 TO 100, 100 PIXEL
    @ 10, 10 GET cTxt SIZE 40, 10 OF oDlg PIXEL
    oTmr := TTimer():New(250, {|| nN++, ConOut(cValToChar(nN) + AllTrim(cTxt)), If(nN >= 3, oDlg:End(), Nil)}, oDlg)
    oTmr:Activate()
    DEFINE TIMER oTm2 INTERVAL 999 ACTION ConOut("nunca") OF oDlg
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut("fim " + cValToChar(nN) + " " + cValToChar(oTmr:lActive))
Return
`)
	if out != "1a\n2b\n3c\nfim 3 .T." {
		t.Fatalf("saída %q", out)
	}
	if len(ui.specs) != 3 {
		t.Fatalf("o diálogo devia ser mostrado 3 vezes, foi %d", len(ui.specs))
	}
	if !strings.Contains(ui.specs[1].Rows[0][0].Value, "a") {
		t.Fatalf("o GET devia voltar com o valor do tique anterior: %+v", ui.specs[1].Rows[0][0])
	}
}
