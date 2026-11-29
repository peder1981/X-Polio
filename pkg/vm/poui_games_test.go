package vm

import (
	"strings"
	"testing"
)

// J-UI: PoHtml (superfície de HTML cru) e a ponte keydown -> OnKeyDown.

func TestPoHtmlNoMount(t *testing.T) {
	v, _, err := rodaPrg(t, `
User Function Main()
	Local oApp := PoApp():New("T")
	Local oPg  := PoPage():New(oApp, "P")
	Local oHtml := PoHtml():New(oPg, "<b>tabuleiro</b>")
	Local oHtml2 := PoHtml():New(oPg)
	oHtml2:SetHtml("<i>x</i>")
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	m := string(v.poApp.mountJSON())
	if !strings.Contains(m, `"type":"html"`) {
		t.Fatalf("mount sem componente html: %s", m)
	}
	// o encoding/json escapa < > & como < etc.
	if !strings.Contains(m, "tabuleiro") || !strings.Contains(m, "x") {
		t.Errorf("mount sem os HTMLs: %s", m)
	}
}

func TestPoHtmlGetSetValue(t *testing.T) {
	_, out, err := rodaPrg(t, `
User Function Main()
	Local oApp  := PoApp():New("T")
	Local oPg   := PoPage():New(oApp, "P")
	Local oHtml := PoHtml():New(oPg)
	ConOut("v=" + oHtml:GetValue())
	oHtml:SetValue("<u>y</u>")
	ConOut("v=" + oHtml:GetValue())
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "v=<u>y</u>") || strings.Count(out, "v=") != 2 {
		t.Errorf("saída = %q", out)
	}
}

func TestPoHtmlFilhoDeContainer(t *testing.T) {
	// PoHtml é folha: aceita filhos só onde o pai é contêiner; dentro de
	// widget/container funciona, direto na PoApp não.
	_, _, err := rodaPrg(t, `
User Function Main()
	Local oApp := PoApp():New("T")
	Local oPg  := PoPage():New(oApp, "P")
	Local oW   := PoWidget():New(oPg, "W")
	Local oHtml := PoHtml():New(oW, "<b>x</b>")
Return
`)
	if err != nil {
		t.Fatal(err)
	}
}

// O browser posta "keydown" no id da página corrente; o valor é a string
// da tecla (contrato em app.ts:App.onKeydown).
func TestKeydownChegaAoOnKeyDown(t *testing.T) {
	// ids: página 1, PoHtml 2
	f := newFakeUI(fakeEv{1, "keydown", []byte(`"ArrowLeft"`)}, fakeEv{1, "keydown", []byte(`"A"`)})
	out, errc, done := rodaComUI(t, `
User Function Main()
	Local oApp  := PoApp():New("T")
	Local oPg   := PoPage():New(oApp, "P")
	Local oHtml := PoHtml():New(oPg, "<b>0</b>")
	oPg:OnKeyDown({|o, c| Trata(oApp, c)})
	oApp:Activate()
Return

Static Function Trata(oApp, c)
	ConOut("tecla=" + c)
	If c == "A"
		oApp:Close()
	EndIf
Return
`, f)
	esperaFim(t, done, errc)
	if !strings.Contains(out.String(), "tecla=ArrowLeft") || !strings.Contains(out.String(), "tecla=A") {
		t.Errorf("saída = %q", out.String())
	}
}

// Sem OnKeyDown o evento é ignorado e o laço segue (outros eventos do
// mesmo nó continuam funcionando).
func TestKeydownSemHandlerIgnorado(t *testing.T) {
	// ids: página 1, botão 2
	f := newFakeUI(fakeEv{1, "keydown", []byte(`"X"`)}, fakeEv{2, "click", nil})
	out, errc, done := rodaComUI(t, `
User Function Main()
	Local oApp := PoApp():New("T")
	Local oPg  := PoPage():New(oApp, "P")
	Local oBtn := PoButton():New(oPg, "Sair", {|| ConOut("saiu"), oApp:Close()})
	oApp:Activate()
Return
`, f)
	esperaFim(t, done, errc)
	if !strings.Contains(out.String(), "saiu") {
		t.Errorf("saída = %q", out.String())
	}
	if strings.Contains(out.String(), "erro") {
		t.Errorf("keydown sem handler gerou erro: %q", out.String())
	}
}
