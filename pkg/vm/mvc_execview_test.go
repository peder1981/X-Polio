package vm

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// fakeMVCUI roteiriza a tela: cada chamada guarda o spec recebido e devolve
// a próxima ação da lista.
type fakeMVCUI struct {
	acts  []string
	specs []map[string]any
}

func (f *fakeMVCUI) MVCView(spec []byte) []byte {
	var m map[string]any
	_ = json.Unmarshal(spec, &m)
	f.specs = append(f.specs, m)
	if len(f.acts) == 0 {
		return []byte(`{"action":"close"}`)
	}
	a := f.acts[0]
	f.acts = f.acts[1:]
	return []byte(a)
}

func rodaComMVCUI(t *testing.T, src string, ui any) string {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	if ui != nil {
		v.mvcUI = ui.(MVCViewUI)
	}
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String())
}

func TestMVCExecView(t *testing.T) {
	src := mvcFixture + mvcFixtureGrid + mvcFixtureView + `
User Function T()
    Local nRet
    Private lConf := .F.
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    nRet := FWExecView("Alterar pedido", "VIEWDEF.ZZ1TST", 4, , {|| .T.}, {|| lConf})
    ConOut(cValToChar(nRet) + "|" + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1")[1]:Q) + "|" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '")[1]:N) + "|" + TCSqlQuery("SELECT MAX(ZZ2_ITEM) AS M FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '")[1]:M)
    nRet := FWExecView("Ver", "ZZ1TST", 1)
    ConOut(cValToChar(nRet))
Return
`
	ui := &fakeMVCUI{acts: []string{
		`{"action":"set","sub":"ZZ1MASTER","field":"ZZ1_QTD","value":"x9"}`,
		`{"action":"set","sub":"ZZ1MASTER","field":"ZZ1_QTD","value":"12"}`,
		`{"action":"addline","sub":"ZZ2DETAIL"}`,
		`{"action":"set","sub":"ZZ2DETAIL","line":3,"field":"ZZ2_VAL","value":"7,5"}`,
		`{"action":"deleteline","sub":"ZZ2DETAIL","line":1}`,
		`{"action":"ok"}`,
		`{"action":"button","index":0}`,
		`{"action":"set","sub":"ZZ1MASTER","field":"ZZ1_DT","value":"2026-12-31"}`,
		`{"action":"ok"}`,
		`{"action":"cancel"}`,
	}}
	// o 1º "ok" é recusado pelo bOk (lConf .F.); o botão de usuário muda lConf.
	src = strings.Replace(src, `{|oV| ConOut("botao")}`, `{|oV| lConf := .T., ConOut("botao")}`, 1)
	out := rodaComMVCUI(t, src, ui)
	if out != "botao\n0|12|2|03\n1" {
		t.Fatalf("saida:\n%s", out)
	}
	if len(ui.specs) != 10 {
		t.Fatalf("specs: %d, quer 10", len(ui.specs))
	}
	s0 := ui.specs[0]
	if s0["title"] != "Alterar pedido" || s0["operation"] != float64(4) || s0["readOnly"] != false {
		t.Fatalf("spec inicial: %v", s0)
	}
	lay := s0["layout"].(map[string]any)
	if lay["desc"] != "Pedido" || len(lay["root"].([]any)) != 2 {
		t.Fatalf("layout: %v", lay)
	}
	cab := s0["data"].(map[string]any)["ZZ1MASTER"].(map[string]any)
	vals := cab["lines"].([]any)[0].(map[string]any)["values"].(map[string]any)
	if vals["ZZ1_COD"] != "000001" || vals["ZZ1_QTD"] != float64(5) || vals["ZZ1_DT"] != "2026-12-20" {
		t.Fatalf("valores do cabeçalho: %v", vals)
	}
	if e := ui.specs[1]["error"]; e == nil || e == "" {
		t.Fatalf("valor inválido sem erro na tela: %v", ui.specs[1])
	}
	if ui.specs[2]["error"] != "" {
		t.Fatalf("erro não limpo após valor válido: %v", ui.specs[2]["error"])
	}
	grid := ui.specs[3]["data"].(map[string]any)["ZZ2DETAIL"].(map[string]any)
	lines := grid["lines"].([]any)
	nova := lines[2].(map[string]any)
	if len(lines) != 3 || grid["line"] != float64(3) || nova["values"].(map[string]any)["ZZ2_ITEM"] != "03" || nova["inserted"] != true {
		t.Fatalf("linha nova (AddIncrementField): %v", grid)
	}
	if del := ui.specs[5]["data"].(map[string]any)["ZZ2DETAIL"].(map[string]any)["lines"].([]any)[0].(map[string]any)["deleted"]; del != true {
		t.Fatalf("linha 1 não marcada apagada: %v", del)
	}
	if e := ui.specs[6]["error"]; e == nil || e == "" {
		t.Fatalf("OK recusado pelo bOk sem mensagem: %v", ui.specs[7])
	}
	vw := ui.specs[9]
	if vw["readOnly"] != true || vw["operation"] != float64(1) {
		t.Fatalf("visualização: %v", vw)
	}
}

// Sem interface (advplc run sem janela): erro explícito, nada é gravado.
func TestMVCExecViewSemTela(t *testing.T) {
	src := mvcFixture + mvcFixtureGrid + mvcFixtureView + `
User Function T()
    Local cErr := ""
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    Try
        FWExecView("x", "ZZ1TST", 4)
    Catch oErr
        cErr := oErr:Description
    EndTry
    ConOut(cErr)
Return
`
	if out := rodaComMVCUI(t, src, nil); !strings.Contains(out, "FWExecView: requer interface") {
		t.Fatalf("saida: %q", out)
	}
}

// Ações com alterações pendentes ("sets"): aplicadas em ordem antes da
// ação; uma recusada impede a ação (o OK não grava) e volta como erro.
func TestMVCExecViewSetsPendentes(t *testing.T) {
	src := mvcFixture + mvcFixtureGrid + mvcFixtureView + `
User Function T()
    Local nRet
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    nRet := FWExecView("x", "ZZ1TST", 4)
    ConOut(cValToChar(nRet) + "|" + cValToChar(TCSqlQuery("SELECT ZZ1_QTD AS Q FROM ZZ1")[1]:Q) + "|" + cValToChar(TCSqlQuery("SELECT SUM(ZZ2_VAL) AS S FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '")[1]:S))
Return
`
	ui := &fakeMVCUI{acts: []string{
		`{"action":"ok","sets":[{"sub":"ZZ1MASTER","field":"ZZ1_QTD","value":"9"},{"sub":"ZZ2DETAIL","line":2,"field":"ZZ2_VAL","value":"abc"}]}`,
		`{"action":"ok","sets":[{"sub":"ZZ2DETAIL","line":2,"field":"ZZ2_VAL","value":"21"}]}`,
	}}
	out := rodaComMVCUI(t, src, ui)
	if out != "0|9|31" {
		t.Fatalf("saida %q", out)
	}
	if len(ui.specs) != 2 || ui.specs[1]["errorField"] != "ZZ2_VAL" {
		t.Fatalf("specs %d, erro %v", len(ui.specs), ui.specs[len(ui.specs)-1]["error"])
	}
}
