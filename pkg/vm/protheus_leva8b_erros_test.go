package vm

import (
	"strings"
	"testing"
)

// Controles de tela da leva 8b: método inexistente dá o erro medido
// (GenCode 13); os métodos sem efeito usados nos fontes reais seguem aceitos.
func TestLeva8bControlesMetodoInexistente(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local aObj := {}, nI, oErr, cS := ""
	aObj := {TListBox():New(), TCheckBox():New(), TComboBox():New(), TRadMenu():New(), ;
		TGroup():New(), TBitmap():New(), TFolder():New(), TPanel():New(), TScrollBox():New(), ;
		TTimer():New(), TBar():New(), TPages():New(), TMsgBar():New(), SButton():New()}
	For nI := 1 To Len(aObj)
		aObj[nI]:Refresh()
		aObj[nI]:SetFocus()
		aObj[nI]:Hide()
		Try
			aObj[nI]:MetodoInventado()
			cS += "silencio;"
		Catch oErr
			cS += cValToChar(oErr:GenCode) + ";"
		EndTry
	Next
	aObj[2]:CtrlRefresh()
	aObj[3]:Set3DLook(.T.)
	aObj[5]:SetFont(Nil)
	aObj[6]:SetEmpty()
	aObj[7]:ShowPage(1)
	aObj[8]:SetCss("")
	aObj[9]:FreeChildren()
	aObj[13]:SetMsg("x")
	ConOut(cS)
Return
`)
	if strings.Contains(out, "silencio") || strings.Count(out, "13;") != 14 {
		t.Fatalf("esperado 14 erros GenCode 13, saída: %q", out)
	}
}
