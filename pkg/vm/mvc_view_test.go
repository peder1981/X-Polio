package vm

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

const mvcFixtureView = `
Static Function ViewDef()
    Local oModel := ModelG()
    Local oView := FWFormView():New()
    oView:SetModel(oModel)
    oView:SetDescription("Pedido")
    oView:AddField("VIEW_CAB", FWFormStruct(2, "ZZ1"), "ZZ1MASTER")
    oView:AddGrid("VIEW_ITE", FWFormStruct(2, "ZZ2"), "ZZ2DETAIL")
    oView:AddOtherObject("VIEW_MSG", {|oPanel| .T.})
    oView:AddIncrementField("VIEW_ITE", "ZZ2_ITEM")
    oView:CreateHorizontalBox("SUPERIOR", 30)
    oView:CreateHorizontalBox("INFERIOR", 70)
    oView:CreateFolder("PASTAS", "INFERIOR")
    oView:AddSheet("PASTAS", "ABA1", "Itens")
    oView:AddSheet("PASTAS", "ABA2", "Mensagens")
    oView:CreateVerticalBox("ITENS", 100, , , "PASTAS", "ABA1")
    oView:CreateVerticalBox("MSG", 200, , .T., "PASTAS", "ABA2")
    oView:SetOwnerView("VIEW_CAB", "SUPERIOR")
    oView:SetOwnerView("VIEW_ITE", "ITENS")
    oView:SetOwnerView("VIEW_MSG", "MSG")
    oView:EnableTitleView("VIEW_ITE", "Itens do pedido")
    oView:SetViewProperty("VIEW_ITE", "GRIDFILTER")
    oView:AddUserButton("Exportar", "EXECUTE", {|oV| ConOut("botao")}, "Exportar dados", , {3, 4}, .T.)
    oView:SetCloseOnOk({|| .T.})
    oView:SetFieldAction("ZZ1_QTD", {|oV, cIdView, cField, xValue| .T.})
    oView:SetAfterViewActivate({|oV| .T.})
Return oView
`

func TestMVCViewLayout(t *testing.T) {
	src := mvcFixture + mvcFixtureGrid + mvcFixtureView + `
User Function T()
    Local oV, oM
    Prep()
    PrepG()
    DbSelectArea("ZZ1")
    DbGoTop()
    oV := FWLoadView("ZZ1TST")
    oM := oV:GetModel()
    ConOut(oV:ClassName() + "|" + oM:GetId() + "|" + oV:GetModel("ZZ2DETAIL"):GetId() + "|" + cValToChar(oV:GetOperation()))
    oM:SetOperation(4)
    oM:Activate()
    FWViewActive(oV)
    ConOut(cValToChar(FWViewActive():GetOperation()) + "|" + oV:GetValue("ZZ1MASTER", "ZZ1_COD") + "|" + cValToChar(oV:IsActive()))
    oV:SelectFolder("PASTAS", "ABA2", 2)
    ConOut(cValToChar(oV:GetFolderActive("PASTAS", 2)[1]) + oV:GetFolderActive("PASTAS", 2)[2])
    oV:SelectFolder("PASTAS", 1, 2)
    ConOut(cValToChar(oV:GetFolderActive("PASTAS", 2)[1]) + oV:GetFolderActive("PASTAS", 2)[2] + "|" + cValToChar(oV:Refresh()))
Return
`
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	want := "FWFormView|ZZ1G|ZZ2DETAIL|1\n4|000001|.F.\n2Mensagens\n1Itens|.T."
	if got := strings.TrimSpace(out.String()); got != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", got, want)
	}
	vw := v.viewActive
	if vw == nil {
		t.Fatal("FWViewActive não guardou a view")
	}
	raw, err := vw.layoutJSON()
	if err != nil {
		t.Fatal(err)
	}
	var lay struct {
		Desc    string `json:"desc"`
		Root    []struct {
			Type     string  `json:"type"`
			ID       string  `json:"id"`
			Size     float64 `json:"size"`
			Children []struct {
				Type   string `json:"type"`
				ID     string `json:"id"`
				Kind   string `json:"kind"`
				Sub    string `json:"sub"`
				Fields []struct {
					ID    string `json:"id"`
					Title string `json:"title"`
					Order string `json:"order"`
				} `json:"fields"`
				Sheets []struct {
					ID       string `json:"id"`
					Title    string `json:"title"`
					Children []struct {
						Type     string  `json:"type"`
						ID       string  `json:"id"`
						Vertical bool    `json:"vertical"`
						Pixel    bool    `json:"pixel"`
						Size     float64 `json:"size"`
						Children []struct {
							ID    string          `json:"id"`
							Kind  string          `json:"kind"`
							Title string          `json:"title"`
							Incr  string          `json:"increment"`
							Props map[string]any  `json:"props"`
						} `json:"children"`
					} `json:"children"`
				} `json:"sheets"`
			} `json:"children"`
		} `json:"root"`
		Buttons []struct {
			Title string    `json:"title"`
			Tip   string    `json:"tooltip"`
			Ops   []float64 `json:"ops"`
		} `json:"buttons"`
	}
	if err := json.Unmarshal(raw, &lay); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	r := lay.Root
	switch {
	case lay.Desc != "Pedido", len(r) != 2, r[0].ID != "SUPERIOR", r[0].Size != 30, r[1].ID != "INFERIOR":
		t.Fatalf("raiz errada:\n%s", raw)
	case len(r[0].Children) != 1 || r[0].Children[0].ID != "VIEW_CAB" || r[0].Children[0].Kind != "FIELD" || r[0].Children[0].Sub != "ZZ1MASTER":
		t.Fatalf("cabeçalho errado:\n%s", raw)
	case len(r[0].Children[0].Fields) != 4 || r[0].Children[0].Fields[1].ID != "ZZ1_COD" || r[0].Children[0].Fields[1].Title != "Codigo":
		t.Fatalf("campos da view errados:\n%s", raw)
	case len(r[1].Children) != 1 || r[1].Children[0].Type != "folder" || len(r[1].Children[0].Sheets) != 2:
		t.Fatalf("pasta errada:\n%s", raw)
	}
	s := r[1].Children[0].Sheets
	switch {
	case s[0].Title != "Itens" || len(s[0].Children) != 1 || s[0].Children[0].ID != "ITENS" || !s[0].Children[0].Vertical:
		t.Fatalf("aba 1 errada:\n%s", raw)
	case s[1].Children[0].ID != "MSG" || !s[1].Children[0].Pixel || s[1].Children[0].Size != 200 || s[1].Children[0].Children[0].Kind != "OTHER":
		t.Fatalf("aba 2 errada:\n%s", raw)
	}
	it := s[0].Children[0].Children[0]
	if it.ID != "VIEW_ITE" || it.Kind != "GRID" || it.Title != "Itens do pedido" || it.Incr != "ZZ2_ITEM" || it.Props["GRIDFILTER"] == nil {
		t.Fatalf("grid errado:\n%s", raw)
	}
	if len(lay.Buttons) != 1 || lay.Buttons[0].Title != "Exportar" || lay.Buttons[0].Tip != "Exportar dados" || len(lay.Buttons[0].Ops) != 2 {
		t.Fatalf("botões errados:\n%s", raw)
	}
}
