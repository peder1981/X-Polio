package vm

import (
	"encoding/json"
	"testing"
)

func edResp(n int, rows ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{"n": n, "rows": rows})
	return string(b)
}

func edRow(src int, del bool, cells map[string]string) map[string]any {
	return map[string]any{"src": src, "del": del, "cells": cells}
}

func TestL6T2GetGravaEmQualquerAlvo(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(0, map[string]string{
		"cLocal": "L2", "cPriv": "P2", "M->A1_NOME": "Memoria", "aDados[2]": "E2", "aDados[nPos]": "E3",
		"SA1->A1_NOME": "Campo", "dData": "25/12/2026", "nNum": "7.5",
	})}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, cLocal := "L", aDados := {"a", "b", "c"}, dData := CToD(""), nNum := 0
    Private cPriv := "P", nPos := 3
    Private M->A1_NOME := "M"
`+l6AxPreparo+`
    DbSelectArea("SA1")
    DbGoTo(1)
    RecLock("SA1", .F.)
    DEFINE MSDIALOG oDlg TITLE "T" FROM 0,0 TO 300,400 PIXEL
    @ 10,10 MSGET cLocal SIZE 50,10 OF oDlg PIXEL
    @ 20,10 GET cPriv SIZE 50,10 OF oDlg PIXEL
    @ 30,10 MSGET M->A1_NOME SIZE 50,10 OF oDlg PIXEL
    @ 40,10 MSGET aDados[2] SIZE 50,10 OF oDlg PIXEL
    @ 50,10 MSGET aDados[nPos] SIZE 50,10 OF oDlg PIXEL
    @ 60,10 MSGET SA1->A1_NOME SIZE 50,10 OF oDlg PIXEL
    @ 70,10 MSGET dData SIZE 50,10 OF oDlg PIXEL
    @ 80,10 MSGET nNum SIZE 50,10 OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    MsUnLock()
    ConOut(cLocal + "|" + cPriv + "|" + M->A1_NOME + "|" + aDados[2] + "|" + aDados[3])
    DbGoTo(1)
    ConOut(Trim(SA1->A1_NOME) + "|" + DToC(dData) + "|" + cValToChar(nNum) + "|" + ValType(dData))
Return
`)
	want := "L2|P2|Memoria|E2|E3\nCampo|25/12/2026|7.5|D"
	if out != want {
		t.Fatalf("saida %q", out)
	}
}

const l6T2Grade = `
    Private aHeader := {{"Codigo", "COD", "", 3, 0, "", "", "C"}, {"Qtd", "QTD", "", 3, 0, "", "", "N"}}
    Private aCols := {{"A  ", 5, .F.}, {"B  ", 6, .F.}}
    Private n := 1
`

func TestL6T2MsGetDadosEdita(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			g := gridDoSpec(s)
			if !g.Edit || !g.CanAdd || !g.CanDel || len(g.EditCols) != 1 || g.EditCols[0] != "2" {
				t.Errorf("grade: %+v", g)
			}
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(2,
				edRow(1, false, map[string]string{"1": "A  ", "2": "9"}),
				edRow(2, true, map[string]string{"1": "B  ", "2": "6"}),
				edRow(0, false, map[string]string{"1": "C", "2": "4"}))}}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
`+l6T2Grade+`
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDados():New(10, 5, 120, 190, 3, "AllwaysTrue()", "AllwaysTrue()", "", .T., {"QTD"}, , , 99, , , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(Len(aCols)) + " n=" + cValToChar(n) + " nAt=" + cValToChar(oGet:nAt))
    ConOut(cValToChar(aCols[1][2]) + " " + cValToChar(aCols[2][3]) + " " + cValToChar(aCols[3][2]) + "|" + cValToChar(Len(aCols[3][1])) + "|" + cValToChar(aCols[3][3]))
Return
`)
	want := "3 n=2 nAt=2\n9 .T. 4|3|.F."
	if out != want {
		t.Fatalf("saida %q", out)
	}
}

func TestL6T2MsGetDadosValidaLinhaEFieldOk(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { // qtd 0 recusada pelo LinhaOk
			g := gridDoSpec(s)
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(1,
				edRow(1, false, map[string]string{"1": "A  ", "2": "0"}), edRow(2, false, nil))}}
		},
		func(s dialogSpec) dialogAction { // reaberta com aviso; agora o FieldOk recusa 99
			g := gridDoSpec(s)
			if len(s.Rows) == 0 || s.Rows[0][0].Kind != "say" || s.Rows[0][0].Text == "" || g.Items[0]["2"] != "0" {
				t.Errorf("sem aviso na reabertura: %+v", s.Rows[0][0])
			}
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(1,
				edRow(1, false, map[string]string{"1": "A  ", "2": "99"}), edRow(2, false, nil))}}
		},
		func(s dialogSpec) dialogAction { // valor válido
			g := gridDoSpec(s)
			if g.Items[0]["2"] != "0" { // 99 foi desfeito
				t.Errorf("célula recusada não voltou: %v", g.Items[0])
			}
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(1,
				edRow(1, false, map[string]string{"1": "A  ", "2": "3"}), edRow(2, false, nil))}}
		},
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
`+l6T2Grade+`
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDados():New(10, 5, 120, 190, 4, "aCols[n][2] > 0", "AllwaysTrue()", "", .T., , , , 99, "M->QTD < 50", , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(aCols[1][2]))
Return
`)
	if out != "3" || len(ui.specs) != 3 {
		t.Fatalf("saida %q specs %d", out, len(ui.specs))
	}
}

func TestL6T2MsGetDadosSomenteLeitura(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{func(s dialogSpec) dialogAction {
		g := gridDoSpec(s)
		return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(1, edRow(1, false, map[string]string{"2": "77"}))}}
	}}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
`+l6T2Grade+`
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDados():New(10, 5, 120, 190, 2, , , , , , , , , , , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(aCols[1][2]) + " " + cValToChar(Len(aCols)))
Return
`)
	if out != "5 2" || gridDoSpec(ui.specs[0]).Edit {
		t.Fatalf("saida %q", out)
	}
}

func TestL6T2MsGetDBEditaComoGetDados(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{func(s dialogSpec) dialogAction {
		g := gridDoSpec(s)
		return dialogAction{Action: "button", Index: 0, Data: map[string]string{g.Name: edResp(1, edRow(1, false, map[string]string{"2": "77"}), edRow(2, false, nil))}}
	}}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oGet
`+l6T2Grade+`
    DEFINE MSDIALOG oDlg TITLE "Itens" FROM 0,0 TO 300,400 PIXEL
    oGet := MsGetDB():New(10, 5, 120, 190, 3, "AllwaysTrue()", "AllwaysTrue()", "", .T., , , , , , , , , oDlg)
    @ 130, 5 BUTTON "Ok" ACTION (n := n) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cValToChar(aCols[1][2]))
Return
`)
	if out != "77" {
		t.Fatalf("saida %q", out)
	}
}

func TestL6T2MsMGetMemoria(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"M->A1_NOME": "NoMemoria", "M->A1_LC": "12.5"}),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oEnch
    Private M->A1_COD := "000001"
    Private M->A1_NOME := "x"
    Private M->A1_LC := 0
`+l6AxPreparo+`
    DEFINE MSDIALOG oDlg TITLE "Cli" FROM 0,0 TO 300,400 PIXEL
    oEnch := MsMGet():New("SA1", 1, 3, , , , , {10, 5, 200, 190}, , 3, , , , oDlg, , .T.)
    @ 150, 5 BUTTON "Ok" ACTION (n := 1) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(Trim(M->A1_NOME) + "|" + cValToChar(M->A1_LC) + "|" + Trim(SA1->A1_NOME))
Return
`)
	if out != "NoMemoria|12.5|Alfa" {
		t.Fatalf("saida %q", out)
	}
	if n := len(ui.specs[0].Rows); n != 3 { // sem filial nem virtual
		t.Fatalf("campos da enchoice: %d", n)
	}
}

func TestL6T2EnchoiceNoRegistro(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"M->A1_NOME": "NoRegistro"}),
		clica(0, map[string]string{"M->A1_NOME": "Visual"}),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg
`+l6AxPreparo+`
    DEFINE MSDIALOG oDlg TITLE "Cli" FROM 0,0 TO 300,400 PIXEL
    Enchoice("SA1", 1, 4, , , , , {10, 5, 200, 190}, , 3, , , , oDlg)
    @ 150, 5 BUTTON "Ok" ACTION (n := 1) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    DbSelectArea("SA1")
    DbGoTo(1)
    ConOut(Trim(SA1->A1_NOME))
    DEFINE MSDIALOG oDlg TITLE "Cli" FROM 0,0 TO 300,400 PIXEL
    Enchoice("SA1", 1, 2, , , , , {10, 5, 200, 190}, , 3, , , , oDlg)
    @ 150, 5 BUTTON "Ok" ACTION (n := 1) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(Trim(SA1->A1_NOME))
Return
`)
	if out != "NoRegistro\nNoRegistro" {
		t.Fatalf("saida %q", out)
	}
}

func TestL6T2Modelo2GradeEditavelECancela(t *testing.T) {
	edita := func(s dialogSpec, idx int) dialogAction {
		g := gridDoSpec(s)
		if !g.Edit {
			t.Errorf("grade do Modelo2 não editável")
		}
		return dialogAction{Action: "button", Index: idx, Data: map[string]string{"CNOME": "Ana", g.Name: edResp(2,
			edRow(1, false, map[string]string{"1": "8"}), edRow(2, false, map[string]string{"1": "9"}), edRow(0, false, map[string]string{"1": "1"}))}}
	}
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return edita(s, 1) }, // Cancelar: nada grava
		func(s dialogSpec) dialogAction { return edita(s, 0) },
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local lR
    Private aHeader := {{"Qtd", "QTD", "", 3, 0, "", "", "N"}}
    Private aCols := {{5, .F.}, {7, .F.}}
    Private n := 1
    Private cNome := "x"
    lR := Modelo2("Doc", {{"cNome", {10, 5}, "Nome", "C", "@!", "", Nil, .T.}}, {}, {40, 5, 120, 190}, 3, "AllwaysTrue()", "AllwaysTrue()", , , , 5, , .T.)
    ConOut(cValToChar(lR) + " " + Trim(cNome) + " " + cValToChar(Len(aCols)) + " " + cValToChar(aCols[1][1]))
    lR := Modelo2("Doc", {{"cNome", {10, 5}, "Nome", "C", "@!", "", Nil, .T.}}, {}, {40, 5, 120, 190}, 3, "AllwaysTrue()", "AllwaysTrue()", , , , 5, , .T.)
    ConOut(cValToChar(lR) + " " + Trim(cNome) + " " + cValToChar(Len(aCols)) + " " + cValToChar(aCols[1][1]) + " " + cValToChar(aCols[3][1]) + " n=" + cValToChar(n))
Return
`)
	want := ".F. x 2 5\n.T. Ana 3 8 1 n=2"
	if out != want {
		t.Fatalf("saida %q", out)
	}
}

func TestL6T2SemInterfaceMantemErroDeJob(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Try
        MsMGet():New("SA1", 1, 3)
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	if out != l6TelaErroJob {
		t.Fatalf("saida %q", out)
	}
}
