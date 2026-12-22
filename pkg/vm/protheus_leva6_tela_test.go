package vm

import (
	"strings"
	"testing"
)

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

const l6AxPreparo = `
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_CONTEXT TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1','01','A1_FILIAL','C',2,0,'Filial','Filial',''), ('SA1','02','A1_COD','C',6,0,'Codigo','Codigo do Cliente',''), ('SA1','03','A1_NOME','C',20,0,'Nome','Nome',''), ('SA1','04','A1_LC','N',12,2,'Limite','Limite de Credito',''), ('SA1','05','A1_VIRT','C',3,0,'Virt','Virtual','V')")
    TCSqlExec("CREATE TABLE SA1 (A1_FILIAL TEXT, A1_COD TEXT, A1_NOME TEXT, A1_LC NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_FILIAL, A1_COD, A1_NOME, A1_LC) VALUES ('  ','000001','Alfa',5)")
`

func TestLeva6AxIncluiAlteraDeleta(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"A1_COD": "000002", "A1_NOME": "Beta", "A1_LC": "10.5"}),
		clica(0, map[string]string{"A1_NOME": "Beta2"}),
		clica(0, nil),
		clica(1, nil),
		clica(0, nil),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local nR
`+l6AxPreparo+`
    nR := AxInclui("SA1", 0, 3)
    ConOut("inc=" + cValToChar(nR) + " " + cValToChar(RecCount()))
    DbSelectArea("SA1")
    DbGoTo(2)
    ConOut(A1_COD + "|" + A1_NOME + "|" + cValToChar(A1_LC))
    nR := AxAltera("SA1", 2, 4)
    DbGoTo(2)
    ConOut("alt=" + cValToChar(nR) + " " + A1_COD + "|" + A1_NOME)
    nR := AxVisual("SA1", 1, 2)
    ConOut("vis=" + cValToChar(nR))
    nR := AxDeleta("SA1", 1, 5)
    DbGoTo(1)
    ConOut("del-cancelado=" + cValToChar(nR) + " " + cValToChar(Deleted()))
    nR := AxDeleta("SA1", 1, 5)
    DbGoTo(1)
    ConOut("del=" + cValToChar(nR) + " " + cValToChar(Deleted()))
Return
`)
	want := "inc=1 2\n000002|Beta                |10.5\nalt=1 000002|Beta2               \nvis=1\ndel-cancelado=1 .F.\ndel=2 .T."
	if out != want {
		t.Fatalf("saida %q", out)
	}
	if n := len(ui.specs[0].Rows); n != 3 { // sem filial nem virtual
		t.Fatalf("linhas da tela: %d", n)
	}
}

func TestLeva6AxValidacaoESemTelaEAuto(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"A1_COD": "999999", "A1_NOME": "Recusado"}),
		clica(0, map[string]string{"A1_COD": "000003", "A1_NOME": "Aceito"}),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local nR
`+l6AxPreparo+`
    nR := AxInclui("SA1", 0, 3, , , , "M->A1_COD <> '999999'")
    ConOut("v=" + cValToChar(nR) + " " + cValToChar(RecCount()))
    nR := AxInclui("SA1", 0, 3, , , , , , , , , {{"A1_COD", "000004"}, {"A1_NOME", "Auto"}})
    DbSelectArea("SA1")
    DbGoTo(3)
    ConOut("auto=" + cValToChar(nR) + " " + A1_COD + A1_NOME)
Return
`)
	if out != "v=1 2\nauto=1 000004Auto" || len(ui.specs) != 2 {
		t.Fatalf("saida %q specs %d", out, len(ui.specs))
	}
	if sem := rodaComDlg(t, nil, `
User Function T()
`+l6AxPreparo+`
    Try
        AxInclui("SA1", 0, 3)
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`); sem != l6TelaErroJob {
		t.Fatalf("sem interface: %q", sem)
	}
}

func TestLeva6ControlesVisuais(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(0, nil)}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local oDlg, oBtn, oM
    Private cQuem := "nada"
    DEFINE MSDIALOG oDlg TITLE "T" FROM 0,0 TO 100,200 PIXEL
    oBtn := TBtnBmp2():New(1, 1, 20, 20, "ok", "ok", "ok", {|| cQuem := "clicou"}, oDlg, "Gravar")
    oM := TMeter():New(10, 10, {|u| 0}, 100, oDlg, 100, 10)
    oM:Set(5)
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(cQuem + " " + ValType(oM))
Return
`)
	if out != "clicou O" || len(ui.specs[0].Buttons) != 1 || ui.specs[0].Buttons[0].Text != "Gravar" {
		t.Fatalf("saida %q", out)
	}
	sem := rodaComDlg(t, nil, `
User Function T()
    Try
        TBtnBmp2():New(1, 1, 20, 20, "ok")
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	if sem != l6TelaErroJob {
		t.Fatalf("sem interface %q", sem)
	}
}

func TestLeva6Modelo2e3(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"A1_COD": "000009", "A1_NOME": "Novo"}),
		clica(0, map[string]string{"CNOME": "Maria", "NQTD": "3"}),
		clica(1, nil),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local lR
    Private aHeader := {{"Qtd", "QTD", "", 3, 0, "", "", "N"}}
    Private aCols := {{5, .F.}, {7, .F.}}
    Private n := 1
    Private cNome := Space(10)
    Private nQtd := 0
    Private A1_COD := Space(6)
    Private A1_NOME := Space(20)
`+l6AxPreparo+`
    lR := Modelo3("Pedido", "SA1", "SA1", , "AllwaysTrue()", "AllwaysTrue()", 3, 3)
    ConOut(cValToChar(lR) + " " + A1_COD + "|" + Trim(A1_NOME))
    lR := Modelo2("Doc", {{"cNome", {10, 5}, "Nome", "C", "@!", "", Nil, .T.}}, {{"nQtd", {10, 5}, "Qtd", "N", "999", "", Nil, .T.}}, {40, 5, 120, 190}, 3, "AllwaysTrue()", "nQtd > 0")
    ConOut(cValToChar(lR) + " " + Trim(cNome) + "|" + cValToChar(nQtd))
    lR := Modelo2("Doc", {{"cNome", {10, 5}, "Nome", "C", "@!", "", Nil, .T.}}, {}, {40, 5, 120, 190}, 3)
    ConOut(cValToChar(lR))
Return
`)
	want := ".T. 000009|Novo\n.T. Maria|3\n.F."
	if out != want {
		t.Fatalf("saida %q", out)
	}
	if len(ui.specs) != 3 || gridDoSpec(ui.specs[0]) == nil {
		t.Fatalf("specs %d", len(ui.specs))
	}
}

func TestLeva6GetTextWidthMedido(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    ConOut(cValToChar(GetTextWidth(0, "abc")) + " " + cValToChar(GetTextWidth(0, "WWWW")) + " " + cValToChar(GetTextWidth(0, "iiii")) + " " + cValToChar(GetTextWidth(0, "0123456789", "Arial")) + " " + cValToChar(GetTextWidth(0, "a b")) + " " + cValToChar(GetTextWidth(0, "")) + " " + cValToChar(GetTextWidth(0, Nil)) + " " + cValToChar(GetTextWidth("abc")) + " " + cValToChar(GetTextWidth(0, "Tahoma teste 123")) + " " + cValToChar(GetTextWidth(1, "abcdef", "Arial")))
    ConOut(cValToChar(GetFocus()) + ValType(SetCursor()) + ValType(SetCursor(1)))
Return
`)
	if out != "18 40 8 60 15 0 0 0 86 34\n0UU" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6MsObjGetPosMedido(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local a := MsObjGetPos(630, 315, {{3, 33, 160}, {10, 20}})
    Local b := MsObjGetPos(100, 200, {{3, 33, 160}})
    ConOut(cValToChar(a[1][1]) + "," + cValToChar(a[1][3]) + "," + cValToChar(a[2][2]) + " " + cValToChar(b[1][1]) + "," + cValToChar(b[1][2]))
    ConOut(cValToChar(Len(MsObjGetPos(600, 315, {}))) + cValToChar(MsObjGetPos(600, 0, {{3}})[1][1]) + cValToChar(Len(MsObjGetPos(600, 315, {{}})[1])))
Return
`)
	if out != "6,320,40 1.5,16.5\n000" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6BrowseEAtalhosMedidos(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local aK := GetKeys()
    ConOut(cValToChar(Len(aK)) + ValType(aK[1]) + ValType(RestKeys(aK)) + ValType(MbrChgLoop(.T.)) + ValType(FWMbrwActive()) + ValType(MenuAddItem()))
    ConOut(cValToChar(SndPlaySound("x.wav")) + cValToChar(IsMark("A1_OK", "x")))
    Try
        CloseBrowse(Nil)
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	if out != "13UUUUU\n.F..F.\nargument #0 error, expected O->U,  function GetClassName on CLOSEBROWSE" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6IsMarkNoRegistro(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
`+l6AxPreparo+`
    TCSqlExec("ALTER TABLE SA1 ADD COLUMN A1_OK TEXT")
    TCSqlExec("UPDATE SA1 SET A1_OK = 'x'")
    DbSelectArea("SA1")
    DbGoTop()
    ConOut(cValToChar(IsMark("A1_OK", "x")) + cValToChar(IsMark("A1_OK", "y")) + cValToChar(IsMark("A1_OK", "y", .T.)) + cValToChar(IsMark("A1_OK", "")))
Return
`)
	if out != ".T..F..T..F." {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6MenuDefEModelo(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local a := FWLoadMenuDef("TESTE")
    ConOut(ValType(a) + " " + ValType(FWModelActivate()) + ValType(PtSetTheme("TEMAP10")))
    If ValType(a) == "A"
        ConOut(cValToChar(Len(a)))
    EndIf
Return

Static Function MenuDef()
Return {{"Incluir", "U_X", 0, 3}}
`)
	if out != "A UU\n1" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6CodigoDeBarras(t *testing.T) {
	w, err := l6Code128Larguras("A")
	want := []int{2, 1, 1, 2, 1, 4, 1, 1, 1, 3, 2, 3, 1, 3, 1, 1, 2, 3, 2, 3, 3, 1, 1, 1, 2}
	if err != nil || len(w) != len(want) {
		t.Fatalf("larguras %v %v", w, err)
	}
	for i := range want {
		if w[i] != want[i] {
			t.Fatalf("larguras %v", w)
		}
	}
	if tot := l6BarraTotal(w); tot != 11+11+11+13 { // início + A + verificador + parada
		t.Fatalf("total %d", tot)
	}
	// só dígitos pares: CODE128-C (início 105)
	if v, _ := l6Code128Valores("1234"); v[0] != 105 || v[1] != 12 || v[2] != 34 {
		t.Fatalf("valores %v", v)
	}
	if _, err := l6Code39Larguras("ab-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := l6Code39Larguras("a~"); err == nil {
		t.Fatal("esperava erro")
	}

	out := rodaComDlg(t, nil, `
User Function T()
    Local oPr := TMSPrinter():New("barras")
    oPr:StartPage()
    MsBar("CODE128", 1, 1, "ABC123", oPr, Nil, Nil, Nil, 0.015, 0.7, Nil, Nil, Nil, .T., 1, 1)
    MsBar3("CODE39", 3, 1, "ABC", oPr, 5, 1)
    oPr:EndPage()
    Try
        MsBar("CODE128", 1, 1, "ABC123", Nil)
    Catch oE
        ConOut(oE:Description)
    EndTry
    Try
        MsBar("XXX", 1, 1, "ABC123", oPr)
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	if !strings.HasPrefix(out, "variable is not an object  on MSBAR\nMsBar: tipo") {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva6MsgMeterEGetScreenRes(t *testing.T) {
	out := rodaComDlg(t, &dlgUI{}, `
User Function T()
    Local a := GetScreenRes()
    Local nR := 0
    MsgMeter({|oM, oD| nR := 7, oM:Set(3)}, "msg", "titulo")
    ConOut(cValToChar(Len(a)) + " " + cValToChar(nR))
Return
`)
	if out != "2 7" {
		t.Fatalf("saida %q", out)
	}
	sem := rodaComDlg(t, nil, `
User Function T()
    Try
        GetScreenRes()
    Catch oE
        ConOut(oE:Description)
    EndTry
    Try
        MsgMeter({|| .T.}, "m", "t")
    Catch oE
        ConOut(oE:Description)
    EndTry
Return
`)
	if sem != "Function GetScreenRes() isn't available in JOB.\n"+l6TelaErroJob {
		t.Fatalf("sem interface %q", sem)
	}
}
