package ui

import (
	"encoding/json"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// spec no formato de pkg/vm/mvc_execview.go (mvcUISpecOf + layoutJSON).
const mvcSpecTeste = `{
 "title":"Alterar pedido","operation":4,"readOnly":false,"error":"ZZ1MASTER: qtd alta","errorField":"ZZ1_QTD",
 "layout":{"desc":"Pedido","root":[
   {"type":"box","id":"SUP","size":30,"children":[
     {"type":"view","id":"VIEW_CAB","kind":"FIELD","sub":"ZZ1MASTER","fields":[
       {"id":"ZZ1_COD","type":"C","size":6,"title":"Codigo","canChange":false},
       {"id":"ZZ1_QTD","type":"N","size":5,"dec":0,"title":"Qtd"},
       {"id":"ZZ1_ST","type":"C","size":1,"title":"Status","combo":["A=Ativo","I=Inativo"]},
       {"id":"ZZ1_OK","type":"L","size":1,"title":"Ok"}]}]},
   {"type":"box","id":"INF","size":70,"children":[
     {"type":"folder","id":"PASTAS","sheets":[
       {"id":"ABA1","title":"Itens","children":[
         {"type":"box","id":"ITENS","vertical":true,"size":100,"children":[
           {"type":"view","id":"VIEW_ITE","kind":"GRID","sub":"ZZ2DETAIL","title":"Itens do pedido","fields":[
             {"id":"ZZ2_ITEM","type":"C","size":2,"title":"Item"},
             {"id":"ZZ2_VAL","type":"N","size":12,"dec":2,"title":"Valor"}]}]}]},
       {"id":"ABA2","title":"Mensagens"}]}]}],
  "buttons":[{"title":"Exportar","tooltip":"Exportar dados","ops":[3,4]},{"title":"Só inclusão","ops":[3]}]},
 "data":{
   "ZZ1MASTER":{"grid":false,"line":1,"lines":[{"values":{"ZZ1_COD":"000001","ZZ1_QTD":5,"ZZ1_ST":"A","ZZ1_OK":true}}]},
   "ZZ2DETAIL":{"grid":true,"line":1,"lines":[
     {"values":{"ZZ2_ITEM":"01","ZZ2_VAL":10}},
     {"values":{"ZZ2_ITEM":"02","ZZ2_VAL":20},"deleted":true}]}}
}`

func novoForm(t *testing.T, raw string) *mvcForm {
	t.Helper()
	test.NewApp()
	var spec mvcSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatal(err)
	}
	return newMvcForm(&spec)
}

func TestMVCFormMontaCamposEGrid(t *testing.T) {
	f := novoForm(t, mvcSpecTeste)
	cod, qtd := f.inputs["ZZ1MASTER|1|ZZ1_COD"], f.inputs["ZZ1MASTER|1|ZZ1_QTD"]
	if cod == nil || qtd == nil || cod.text() != "000001" || qtd.text() != "5" {
		t.Fatalf("campos do cabeçalho: %+v %+v", cod, qtd)
	}
	if !cod.disabled() || qtd.disabled() {
		t.Fatal("CANCHANGE .F. deveria travar só o código")
	}
	if sel, ok := f.inputs["ZZ1MASTER|1|ZZ1_ST"].w.(*widget.Select); !ok || len(sel.Options) != 2 || sel.Selected != "A=Ativo" {
		t.Fatalf("combo: %#v", f.inputs["ZZ1MASTER|1|ZZ1_ST"].w)
	}
	if chk, ok := f.inputs["ZZ1MASTER|1|ZZ1_OK"].w.(*widget.Check); !ok || !chk.Checked {
		t.Fatal("lógico deveria ser um Check marcado")
	}
	if v := f.inputs["ZZ2DETAIL|1|ZZ2_VAL"]; v == nil || v.text() != "10,00" {
		t.Fatalf("valor da linha 1: %+v", v)
	}
	if v := f.inputs["ZZ2DETAIL|2|ZZ2_VAL"]; v == nil || !v.disabled() {
		t.Fatal("linha apagada deveria ficar travada")
	}
	if tabs := findTabs(f.content); tabs == nil || len(tabs.Items) != 2 || tabs.Items[1].Text != "Mensagens" {
		t.Fatal("pasta com 2 abas não montada")
	}
	if len(f.userButtons) != 1 || f.userButtons[0].Text != "Exportar" {
		t.Fatalf("botões de usuário (filtrados pela operação): %d", len(f.userButtons))
	}
	if f.errLabel == nil || f.errLabel.Text != "ZZ1MASTER: qtd alta" {
		t.Fatal("erro da VM não exibido")
	}
	if f.okButton == nil {
		t.Fatal("alteração sem botão Confirmar")
	}
}

func TestMVCFormAcaoLevaAlteracoesPendentes(t *testing.T) {
	f := novoForm(t, mvcSpecTeste)
	f.inputs["ZZ1MASTER|1|ZZ1_QTD"].w.(*widget.Entry).SetText("9")
	f.inputs["ZZ1MASTER|1|ZZ1_ST"].w.(*widget.Select).SetSelected("I=Inativo")
	f.inputs["ZZ1MASTER|1|ZZ1_OK"].w.(*widget.Check).SetChecked(false)
	f.inputs["ZZ2DETAIL|1|ZZ2_VAL"].w.(*widget.Entry).SetText("15,5")
	var act mvcAct
	if err := json.Unmarshal(f.action(mvcAct{Action: "addline", Sub: "ZZ2DETAIL"}), &act); err != nil {
		t.Fatal(err)
	}
	if act.Action != "addline" || act.Sub != "ZZ2DETAIL" || len(act.Sets) != 4 {
		t.Fatalf("ação: %+v", act)
	}
	want := map[string]string{"ZZ1_QTD": "9", "ZZ1_ST": "I", "ZZ1_OK": "F", "ZZ2_VAL": "15,5"}
	for _, s := range act.Sets {
		if want[s.Field] != s.Value {
			t.Errorf("%s = %q, quer %q", s.Field, s.Value, want[s.Field])
		}
		if s.Field == "ZZ2_VAL" && (s.Sub != "ZZ2DETAIL" || s.Line != 1) {
			t.Errorf("set do grid sem sub/linha: %+v", s)
		}
	}
}

func TestMVCFormVisualizacaoSemConfirmar(t *testing.T) {
	raw := `{"title":"Ver","operation":1,"readOnly":true,"layout":{"desc":"x","root":[{"type":"box","id":"T","children":[
	  {"type":"view","id":"V","kind":"FIELD","sub":"M","fields":[{"id":"A","type":"C","size":3}]}]}]},
	  "data":{"M":{"grid":false,"line":1,"lines":[{"values":{"A":"x"}}]}}}`
	f := novoForm(t, raw)
	if f.okButton != nil || !f.inputs["M|1|A"].disabled() {
		t.Fatal("visualização deveria travar campos e não ter Confirmar")
	}
}

func findTabs(o any) *container.AppTabs {
	switch c := o.(type) {
	case *container.AppTabs:
		return c
	case *fyneContainer:
		for _, ch := range c.Objects {
			if t := findTabs(ch); t != nil {
				return t
			}
		}
	case *container.Scroll:
		return findTabs(c.Content)
	}
	return nil
}

type fyneContainer = fyne.Container
