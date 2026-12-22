package vm

import (
	"strings"
	"testing"
)

// Regressões da revisão da leva 4.

// Esc/X no diálogo (Fyne e terminal mandam "close" sem Data) não pode
// apagar as marcas que já estavam gravadas.
func TestLeva4FecharSemBotaoMantemMarcas(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return dialogAction{Action: "close"} },
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Local oDlg, oMark
    Local lInverte := .F.
    Local cMarca := "Mu"
    Trb()
    TCSqlExec("UPDATE TRB SET OK = 'Mu' WHERE COD = '2'")
    TRB->(DbCloseArea())
    DbUseArea(.T., "TOPCONN", "TRB", "TRB", .F., .F.)
    ConOut(Marcados("Mu"))
    DEFINE MSDIALOG oDlg TITLE "Selecione" FROM 0,0 TO 300,400 PIXEL
    oMark := MsSelect():New("TRB", "OK", "", {{"OK", , "", ""}, {"COD", , "Codigo", ""}}, @lInverte, @cMarca, {30, 1, 140, 230}, , , oDlg)
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut(Marcados("Mu"))
Return
`)
	if out != "2\n2" {
		t.Fatalf("saida %q (esperado a marca do item 2 preservada)", out)
	}
}

// X3_CAMPO gravado com espaços à direita (como no Protheus): a busca pelo
// nome sem espaços tem que achar o campo em todo banco.
func TestLeva4SX3ComEspacos(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local o
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_CONTEXT TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1','01','A1_COD    ','C',6,0,'Codigo','Codigo do Cliente','')")
    o := FWSX3Util():New()
    ConOut(o:GetFieldType("A1_COD") + "|" + AllTrim(o:GetDescription("A1_COD")))
Return
`)
	if out != "C|Codigo do Cliente" {
		t.Fatalf("saida %q", out)
	}
}

// cExprFilTop do MBrowse devolve R_E_C_N_O_ físico; com buracos na
// numeração a linha filtrada tem que aparecer.
func TestLeva4MBrowseFiltroComRecnoComBuraco(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	rodaComDlg(t, ui, `
User Function T()
    Private aRotina := {{"Pesquisar", "AllwaysTrue", 0, 1}}
    TCSqlExec("CREATE TABLE TRB (COD TEXT, NOME TEXT, VAL NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO TRB (COD, NOME, VAL, R_E_C_N_O_) VALUES ('1','UM',10,1), ('2','DOIS',20,2), ('5','CINCO',50,5)")
    DbUseArea(.T., "TOPCONN", "TRB", "TRB", .F., .F.)
    MBrowse(6, 1, 22, 75, "TRB", , , , , , , , , , , , , , "VAL >= 50")
Return
`)
	items := ui.specs[0].Rows[0][0].Items
	if len(items) != 1 || items[0]["NOME"] != "CINCO" {
		t.Fatalf("itens %+v", items)
	}
}

// Botão do aRotina sem linha escolhida: nReg é o registro atual da área.
func TestLeva4MBrowseSemLinhaUsaRegistroAtual(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: 0} },
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Private aRotina := {{"Mostrar", "U_MOSTRA", 0, 2}}
    Trb()
    TRB->(DbGoTo(2))
    MBrowse(6, 1, 22, 75, "TRB")
Return

User Function Mostra(cAlias, nReg, nOpc)
    ConOut(cValToChar(nReg))
Return
`)
	if out != "2" {
		t.Fatalf("saida %q", out)
	}
}

// MarkBrow sem cMarca gera a marca (GetMark) em vez de gravar vazio.
func TestLeva4MarkBrowSemMarca(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: len(s.Buttons) - 1, Data: map[string]string{"__GRID": "1,3"}}
		},
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Local n := 0
    Private aRotina := {}
    Trb()
    MarkBrow("TRB", "OK")
    TRB->(DbGoTop())
    While !TRB->(Eof())
        If !Empty(TRB->OK)
            n++
        EndIf
        TRB->(DbSkip())
    EndDo
    ConOut(cValToChar(n))
Return
`)
	if out != "2" {
		t.Fatalf("saida %q", out)
	}
}

// FWBrowse:SetQuery abre a consulta no Activate.
func TestLeva4FWBrowseSetQuery(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Local oBrw
    Trb()
    oBrw := FWBrowse():New()
    oBrw:SetQuery("SELECT COD, NOME FROM TRB WHERE VAL > 15")
    oBrw:SetAlias("QRY")
    oBrw:Activate()
Return
`)
	items := ui.specs[0].Rows[0][0].Items
	if len(items) != 2 || items[0]["NOME"] != "DOIS" {
		t.Fatalf("itens %+v", items)
	}
}

// Erro de SQL no filtro do browse é capturável.
func TestLeva4ErroDoBrowseCapturavel(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Private aRotina := {}
    Trb()
    Try
        MBrowse(6, 1, 22, 75, "TRB", , , , , , , , , , , , , , "VAL >>> )")
        ConOut("sem erro")
    Catch oErr
        ConOut("capturado")
    EndTry
Return
`)
	if out != "capturado" {
		t.Fatalf("saida %q", out)
	}
}

// PswSeek de grupo lê SYS_GRP_GROUP; aCfg[5] vem do SYS_USR_ACCESS.
func TestLeva4GrupoEAcessos(t *testing.T) {
	out := rodaComBanco(t, leva4Usr+`
User Function T()
    Usr()
    TCSqlExec("CREATE TABLE SYS_GRP_GROUP (GR__ID TEXT, GR__CODIGO TEXT, GR__NOME TEXT, GR__MSBLQL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_GRP_GROUP (GR__ID, GR__CODIGO, GR__NOME, GR__MSBLQL) VALUES ('000001','compras','Compras','2')")
    TCSqlExec("CREATE TABLE SYS_USR_ACCESS (USR_ID TEXT, USR_CODACESSO INTEGER, USR_ACESSO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR_ACCESS (USR_ID, USR_CODACESSO, USR_ACESSO) VALUES ('000002',1,'T'), ('000002',2,'F'), ('000002',4,'T')")
    PswOrder(1)
    ConOut(cValToChar(PswSeek("000001", .F.)) + AllTrim(PswRet(1)[1][2]))
    PswSeek("000002", .T.)
    ConOut(Left(PswRet(2)[1][5], 5) + cValToChar(Len(PswRet(2)[1][5])))
Return
`)
	if out != ".T.compras\nSNNSN512" {
		t.Fatalf("saida %q", out)
	}
}

// xMoeda sem nDecimais usa as casas da moeda de destino (MV_CENTn).
func TestLeva4XMoedaCasasDaMoeda(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT)")
    TCSqlExec("INSERT INTO SX6 VALUES ('      ','MV_CENT2  ','N','4')")
    ConOut(cValToChar(xMoeda(100, 1, 2, Date(), , 1, 3)))
Return
`)
	if !strings.HasPrefix(out, "33.3333") {
		t.Fatalf("saida %q", out)
	}
}

// O DBAccess não aceita parâmetros: os valores viram literais escapados.
func TestLeva4InlineArgs(t *testing.T) {
	got := inlineArgs("SELECT * FROM T WHERE A = ? AND B = ? AND C = '?'", []any{"O'Brien", 5})
	// ponytail: um '?' literal só sobrevive se vier depois do último parâmetro; nenhuma consulta da leva tem
	if got != "SELECT * FROM T WHERE A = 'O''Brien' AND B = 5 AND C = '?'" {
		t.Fatalf("%q", got)
	}
	if inlineArgs("X = ? AND Y = ?", []any{"a'b", 1.5}) != "X = 'a''b' AND Y = 1.5" {
		t.Fatalf("%q", inlineArgs("X = ? AND Y = ?", []any{"a'b", 1.5}))
	}
}
