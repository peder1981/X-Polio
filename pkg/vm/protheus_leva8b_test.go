package vm

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// roda8 executa o corpo de User Function T() sem interface (headless).
func roda8(t *testing.T, corpo string) string {
	t.Helper()
	return rodaComDlg(t, nil, "#include \"protheus.ch\"\nUser Function T()\n"+corpo+"\nReturn\n")
}

func confere8(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("saida\n got: %q\nwant: %q", got, want)
	}
}

func TestLeva8bListBoxItens(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oLbx, cVar := "b", aIt := {"a","b","c"}
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 10,20 LISTBOX oLbx VAR cVar ITEMS aIt SIZE 100,50 OF oDlg PIXEL ON CHANGE ConOut("mudou")
	ConOut(ValType(oLbx) + " " + oLbx:ClassName())
	ConOut(cValToChar(oLbx:nTop) + " " + cValToChar(oLbx:nLeft) + " " + cValToChar(oLbx:nWidth) + " " + cValToChar(oLbx:nHeight))
	ConOut(cValToChar(oLbx:nAt) + " " + cValToChar(Len(oLbx:aItems)) + " " + ValType(oLbx:bChange) + " " + cValToChar(oLbx:lPixel))
	oLbx:Select(3)
	ConOut(cVar + " " + cValToChar(oLbx:nAt) + " " + oLbx:GetSelText())
	oLbx:Add("d")
	ConOut(cValToChar(oLbx:Len()))
	oLbx:Del(1)
	ConOut(cValToChar(oLbx:Len()))`)
	confere8(t, out, "O TListBox\n10 20 100 50\n2 3 B .T.\nc 3 c\n4\n3")
}

func TestLeva8bListBoxVarNumerica(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oLbx, nVar := 2, aIt := {"a","b","c"}
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 10,20 LISTBOX oLbx VAR nVar ITEMS aIt SIZE 100,50 OF oDlg PIXEL
	ConOut(cValToChar(oLbx:nAt))
	oLbx:Select(3)
	ConOut(cValToChar(nVar))`)
	confere8(t, out, "2\n3")
}

// HEADER seguido de números soltos: larguras das colunas (limitação da leva 7).
func TestLeva8bListBoxHeaderComLarguras(t *testing.T) {
	out := roda8(t, `
	Local oBrw
	@ 10,10 LISTBOX oBrw FIELDS "x","y" HEADER "A","B" 50,40 SIZE 100,50 PIXEL
	ConOut(ValType(oBrw) + " " + oBrw:ClassName())
	ConOut(cValToChar(Len(oBrw:aHeaders)) + " " + oBrw:aHeaders[2] + " " + cValToChar(oBrw:aColSizes[1]) + " " + cValToChar(oBrw:aColSizes[2]))
	ConOut(cValToChar(oBrw:nWidth) + " " + cValToChar(oBrw:nHeight) + " " + ValType(oBrw:bLine))
	ConOut(cValToChar(Len(Eval(oBrw:bLine))))`)
	confere8(t, out, "O TWBrowse\n2 B 50 40\n100 50 B\n2")
}

func TestLeva8bListBoxFieldsNoDialogo(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oBrw
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 10,10 LISTBOX oBrw FIELDS "x","y" HEADER "A","B" 50,40 SIZE 100,50 OF oDlg PIXEL
	ConOut(ValType(oBrw) + " " + cValToChar(oBrw:nAt))`)
	confere8(t, out, "O 1")
}

func TestLeva8bCheckBox(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oChk, oChk2, lOk := .T., lB := .F.
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 5,5 CHECKBOX oChk VAR lOk PROMPT "Aceito" SIZE 80,10 OF oDlg PIXEL
	ConOut(oChk:ClassName() + " " + oChk:cCaption + " " + cValToChar(oChk:lChecked) + " " + cValToChar(oChk:nWidth))
	oChk:SetCheck(.F.)
	ConOut(cValToChar(lOk) + " " + cValToChar(oChk:lChecked))
	@ 20,5 CHECKBOX lB PROMPT "Outro" SIZE 80,10 OF oDlg PIXEL
	@ 30,5 CHECKBOX "Texto" VAR lB OBJECT oChk2
	ConOut(ValType(oChk2) + " " + oChk2:cCaption)`)
	confere8(t, out, "TCheckBox Aceito .T. 80\n.F. .F.\nO Texto")
}

func TestLeva8bComboBox(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oCbx, oCbx2, cVar := "2", cV2 := "z", aIt := {"1=Sim","2=Nao"}
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 5,5 COMBOBOX oCbx VAR cVar ITEMS aIt SIZE 60,12 OF oDlg PIXEL ON CHANGE ConOut("c")
	ConOut(oCbx:ClassName() + " " + cValToChar(oCbx:nAt) + " " + oCbx:cVarName)
	oCbx:Select(1)
	ConOut(cVar + " " + cValToChar(oCbx:nAt))
	@ 25,5 MSCOMBOBOX oCbx2 VAR cV2 ITEMS {"x","z"} SIZE 60,12 OF oDlg PIXEL
	ConOut(oCbx2:ClassName() + " " + cValToChar(oCbx2:nAt))`)
	confere8(t, out, "TComboBox 2 cVar\n1 1\nTComboBox 2")
}

func TestLeva8bRadio(t *testing.T) {
	out := runRadio(t)
	confere8(t, out, "TRadMenu 2 3\n3 3\nTRadMenu 1")
}

func runRadio(t *testing.T) string {
	return roda8(t, `
	Local oDlg, oRad, oRad2, nOpc := 2, nB := 1
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 5,5 RADIO oRad VAR nOpc ITEMS "Um","Dois","Tres" SIZE 60,12 OF oDlg PIXEL 3D
	ConOut(oRad:ClassName() + " " + cValToChar(oRad:nOption) + " " + cValToChar(Len(oRad:aItems)))
	oRad:SetOption(3)
	ConOut(cValToChar(nOpc) + " " + cValToChar(oRad:nOption))
	@ 5,5 RADIO {"a","b"} VAR nB OBJECT oRad2
	ConOut(oRad2:ClassName() + " " + cValToChar(oRad2:nOption))`)
}

func TestLeva8bGrupoPainelScrollbox(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oG, oP, oS
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 2,3 GROUP oG TO 40,90 LABEL "Dados" OF oDlg PIXEL
	ConOut(oG:ClassName() + " " + oG:cCaption + " " + cValToChar(oG:nTop) + " " + cValToChar(oG:nLeft) + " " + cValToChar(oG:nBottom) + " " + cValToChar(oG:nRight))
	@ 5,6 MSPANEL oP PROMPT "titulo" SIZE 70,20 OF oDlg COLORS 0,16777215 LOWERED
	ConOut(oP:ClassName() + " " + oP:cText + " " + cValToChar(oP:nWidth) + " " + cValToChar(oP:nHeight) + " " + cValToChar(oP:lLowered))
	@ 7,8 SCROLLBOX oS VERTICAL SIZE 30,40 OF oDlg BORDER
	ConOut(oS:ClassName() + " " + cValToChar(oS:nHeight) + " " + cValToChar(oS:nWidth) + " " + cValToChar(oS:lVertical) + " " + cValToChar(oS:lHorizontal) + " " + cValToChar(oS:lBorder))`)
	confere8(t, out, "TGroup Dados 2 3 40 90\nTPanel titulo 70 20 .T.\nTScrollBox 30 40 .T. .F. .T.")
}

func TestLeva8bBitmapJpegIcone(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oB, oJ, oI, oR
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 1,2 BITMAP oB RESOURCE "LOGO" SIZE 30,20 OF oDlg NOBORDER PIXEL ON CLICK ConOut("clicou")
	ConOut(oB:ClassName() + " " + oB:cResName + " " + cValToChar(oB:nWidth) + " " + cValToChar(oB:lNoBorder) + " " + ValType(oB:bLClick))
	@ 1,2 BITMAP oB FILE "a.bmp" SIZE 30,20 OF oDlg
	ConOut(oB:cBmpFile)
	@ 3,4 JPEG oJ FILE "foto.jpg" SIZE 50,40 OF oDlg PIXEL
	ConOut(oJ:ClassName() + " " + oJ:cBmpFile + " " + cValToChar(oJ:lJpeg))
	@ 5,6 ICON oI RESOURCE "ICO" OF oDlg PIXEL
	ConOut(oI:ClassName() + " " + cValToChar(oI:nWidth) + " " + cValToChar(oI:lIcon))
	@ 7,8 REPOSITORY oR RESOURCE "REP" SIZE 10,10 OF oDlg
	ConOut(oR:ClassName() + " " + oR:cResName)`)
	confere8(t, out, "TBitmap LOGO 30 .T. B\na.bmp\nTBitmap foto.jpg .T.\nTBitmap 32 .T.\nTBmpRep REP")
}

func TestLeva8bFolderETabs(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oFld, oT
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 1,1 FOLDER oFld OF oDlg PROMPT "Geral","Itens" PAGES "P1","P2" SIZE 200,100 PIXEL
	ConOut(oFld:ClassName() + " " + cValToChar(Len(oFld:aPrompts)) + " " + cValToChar(Len(oFld:aDialogs)) + " " + cValToChar(oFld:nOption) + " " + cValToChar(oFld:nWidth))
	oFld:SetOption(2)
	ConOut(cValToChar(oFld:nOption))
	@ 1,1 TABS oT OF oDlg PROMPT "A","B" ACTION ConOut("aba " + cValToChar(nOption)) SIZE 100,12 PIXEL
	ConOut(oT:ClassName() + " " + cValToChar(Len(oT:aPrompts)) + " " + ValType(oT:bAction))`)
	confere8(t, out, "TFolder 2 2 1 200\n2\nTTabs 2 B")
}

func TestLeva8bMeter(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oM, nAtual := 5
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 5,5 METER oM VAR nAtual TOTAL 100 SIZE 120,10 OF oDlg PIXEL NOPERCENTAGE
	ConOut(oM:ClassName() + " " + cValToChar(oM:nTotal) + " " + cValToChar(oM:nPos) + " " + cValToChar(oM:lNoPercentage))
	oM:Set(40)
	ConOut(cValToChar(nAtual) + " " + cValToChar(oM:nPos))`)
	confere8(t, out, "TMeter 100 5 .T.\n40 40")
}

// BMPBUTTON/BTNBMP viram botões do diálogo na tela web; o clique roda o ACTION.
func TestLeva8bBotoesNaTelaWeb(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(0, nil)}}
	out := rodaComDlg(t, ui, `
#include "protheus.ch"
User Function T()
	Local oDlg, oBtn, oBmp
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	@ 5,5 BMPBUTTON TYPE 1 ACTION ConOut("ok") OBJECT oBtn
	@ 5,30 BTNBMP oBmp RESOURCE "X" SIZE 20,20 MESSAGE "Salvar" ACTION ConOut("bmp") OF oDlg
	ConOut(oBtn:ClassName() + " " + cValToChar(oBtn:nType) + " " + oBmp:ClassName() + " " + oBmp:cMsg)
	ACTIVATE MSDIALOG oDlg CENTERED
Return
`)
	confere8(t, out, "SButton 1 TBtnBmp2 Salvar\nok")
	if len(ui.specs) != 1 || len(ui.specs[0].Buttons) != 2 || ui.specs[0].Buttons[0].Text != "OK" || ui.specs[0].Buttons[1].Text != "Salvar" {
		t.Fatalf("botões do diálogo: %+v", ui.specs)
	}
}

func TestLeva8bTimer(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oT
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	DEFINE TIMER oT INTERVAL 1500 ACTION ConOut("tic") OF oDlg
	ConOut(oT:ClassName() + " " + cValToChar(oT:nInterval) + " " + cValToChar(oT:lActive) + " " + ValType(oT:bAction))
	ACTIVATE TIMER oT
	ConOut(cValToChar(oT:lActive))
	oT:DeActivate()
	ConOut(cValToChar(oT:lActive))`)
	confere8(t, out, "TTimer 1500 .F. B\n.T.\n.F.")
}

func TestLeva8bWizard(t *testing.T) {
	out := roda8(t, `
	Local oW, lRet
	DEFINE WIZARD oW TITLE "Assistente" HEADER "Cab" MESSAGE "Msg" TEXT "Txt" NEXT {|| ConOut("n1"), .T.} FINISH {|| .T.} PANEL
	CREATE PANEL oW HEADER "P2" MESSAGE "m2" BACK {|| .T.} NEXT {|| ConOut("n2"), .T.} FINISH {|| ConOut("fim"), .T.} PANEL EXEC {|o| ConOut("exec")}
	ConOut(oW:ClassName() + " " + oW:cTitle + " " + oW:cHTitle + " " + cValToChar(oW:nPanels))
	lRet := oW:Activate(.T., {|| .T.}, {|| ConOut("init")}, {|| .T.})
	ConOut(cValToChar(lRet) + " " + cValToChar(oW:lFinished))
	ACTIVATE WIZARD oW CENTERED VALID {|| ConOut("valid"), .T.}`)
	confere8(t, out, "APWizard Assistente Cab 2\ninit\nn1\nexec\nn2\nfim\n.T. .T.\nn1\nexec\nn2\nfim\nvalid")
}

func TestLeva8bWizardNextBarra(t *testing.T) {
	out := roda8(t, `
	Local oW
	DEFINE WIZARD oW TITLE "A" HEADER "H" MESSAGE "M" TEXT "T" NEXT {|| .F.} FINISH {|| ConOut("nunca"), .T.}
	ConOut(cValToChar(oW:Activate()) + " " + cValToChar(oW:lFinished))`)
	confere8(t, out, ".F. .F.")
}

func TestLeva8bBarraBotaoCursorPaginasMsgItem(t *testing.T) {
	out := roda8(t, `
	Local oDlg, oBar, oBtn, oCur, oPg, oMsg
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	DEFINE BUTTONBAR oBar SIZE 25,25 3D TOP OF oDlg
	DEFINE BUTTON oBtn RESOURCE "SALVAR" OF oBar ACTION ConOut("s") MESSAGE "Salvar" TOOLTIP "dica"
	ConOut(oBar:ClassName() + " " + cValToChar(oBar:nWidth) + " " + oBar:cMode + " " + cValToChar(oBar:l3D))
	ConOut(oBtn:ClassName() + " " + oBtn:cResName1 + " " + oBtn:cMsg + " " + oBtn:cToolTip + " " + cValToChar(oBtn:oBar == oBar))
	DEFINE CURSOR oCur RESOURCE "MAO"
	ConOut(oCur)
	REDEFINE PAGES oPg ID 101 OF oDlg DIALOGS "D1","D2","D3"
	ConOut(oPg:ClassName() + " " + cValToChar(oPg:nId) + " " + cValToChar(Len(oPg:aDialogs)))
	DEFINE MSGITEM oMsg PROMPT "Pronto" SIZE 80 ACTION ConOut("m")
	ConOut(oMsg:ClassName() + " " + oMsg:cMsg + " " + cValToChar(oMsg:nSize))`)
	confere8(t, out, "TBar 25 TOP .T.\nTBtnBmp SALVAR Salvar dica .T.\nMAO\nTPages 101 3\nTMsgItem Pronto 80")
}

func TestLeva8bJanelaEDialogo(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(0, nil), clica(0, nil)}}
	out := rodaComDlg(t, ui, `
#include "protheus.ch"
User Function T()
	Local oW, oD
	DEFINE WINDOW oW FROM 0,0 TO 100,200 TITLE "Janela"
	@ 1,1 BUTTON "Ir" SIZE 30,10 ACTION ConOut("w") OF oW
	ACTIVATE WINDOW oW CENTERED
	DEFINE DIALOG oD FROM 0,0 TO 100,200 TITLE "Dialogo"
	@ 1,1 BUTTON "Ir" SIZE 30,10 ACTION ConOut("d") OF oD
	ACTIVATE DIALOG oD CENTERED
Return
`)
	confere8(t, out, "w\nd")
	if len(ui.specs) != 2 || ui.specs[0].Title != "Janela" || ui.specs[1].Title != "Dialogo" {
		t.Fatalf("diálogos: %+v", ui.specs)
	}
}

func TestLeva8bRelatorio(t *testing.T) {
	out := roda8(t, `
	Local oRep, oSec, oCell, oBrk, oFun
	DEFINE REPORT oRep NAME "REL8" TITLE "Titulo" ACTION {|oR| .T.} DESCRIPTION "Descr"
	DEFINE SECTION oSec OF oRep TITLE "Secao" TABLES "SA1","SA2"
	DEFINE CELL oCell NAME "A1_COD" OF oSec ALIAS "SA1" TITLE "Codigo" PICTURE "@!" SIZE 8 ALIGN RIGHT
	DEFINE BREAK oBrk NAME "QUEBRA" OF oSec TITLE "Quebra" WHEN {|| .T.}
	DEFINE FUNCTION oFun NAME "TOTAL" FROM oCell FUNCTION SUM BREAK oBrk TITLE "Soma" NO END SECTION
	ConOut(ValType(oRep) + " " + oRep:Title())
	ConOut(ValType(oSec) + " " + cValToChar(oRep:Section(1) == oSec) + " " + cValToChar(oSec:oReport == oRep))
	ConOut(ValType(oCell) + " " + cValToChar(oCell:nSize) + " " + cValToChar(oSec:Cell("A1_COD") == oCell))
	ConOut(ValType(oBrk) + " " + ValType(oFun) + " " + cValToChar(oSec:GetFunction("TOTAL") == oFun))`)
	confere8(t, out, "O Titulo\nO .T. .T.\nO 8 .T.\nO O .T.")
}

func TestLeva8bSetKey(t *testing.T) {
	out := roda8(t, `
	Local bAnt
	SET KEY 123 TO MinhaF
	bAnt := SetKey(123)
	ConOut(ValType(bAnt) + " " + cValToChar(Eval(bAnt, "a", 1, "v")))
	SET KEY 123 TO
	ConOut(ValType(SetKey(123)))
	SET KEY 7 TO OutraF()
	ConOut(ValType(SetKey(7)))
	ConOut(ValType(SetKey(99, {|| 1})) + ValType(SetKey(99)))
	SetKey(99, Nil)
	ConOut(ValType(SetKey(99)))`+"\nReturn\nStatic Function MinhaF(p,l,v)\nReturn p + cValToChar(l) + v\nStatic Function OutraF(p,l,v)")
	confere8(t, out, "B a1v\nU\nB\nUB\nU")
}

func TestLeva8bSetDiversos(t *testing.T) {
	out := roda8(t, `
	Local oWnd
	DEFINE MSDIALOG oWnd FROM 0,0 TO 100,200 TITLE "x" PIXEL
	SET MESSAGE OF oWnd TO "Pronto"
	ConOut(oWnd:oMsgBar:ClassName() + " " + oWnd:oMsgBar:cMsg)
	SET COLOR TO W+/R
	SET CURSOR ON
	SET PRINT OFF
	SET RESOURCES TO "x.rpo"
	ConOut("ok")`)
	confere8(t, out, "TMsgBar Pronto\nok")
}

func TestLeva8bMenuItemEDbAddTree(t *testing.T) {
	out := rodaComDlg(t, &dlgUI{}, "#include \"protheus.ch\"\nUser Function T()\n"+`
	Local oMenu, oTree := DbTree():New()
	MENU oMenu POPUP
		MENUITEM "Incluir" ACTION ConOut("inc")
		MENUITEM "Excluir" ACTION ConOut("exc"), ConOut("2")
	ENDMENU
	DBADDTREE oTree PROMPT "Raiz" RESOURCE "a","b" CARGO "c1" OPENED
	DBADDTREE oTree PROMPT "Filho" CARGO "c2"
	ConOut(cValToChar(Len(oTree:aNodes)) + " " + oTree:aNodes[1]:cPrompt + " " + cValToChar(oTree:aNodes[1]:lOpened) + " " + oTree:aNodes[2]:cCargo + " " + cValToChar(oTree:aNodes[2]:lOpened))`+"\nReturn\n")
	confere8(t, out, "2 Raiz .T. c2 .F.")
}

func TestLeva8bVtSayEOutros(t *testing.T) {
	out := roda8(t, `
	Local cNome := Space(5), oDlg, oB
	@ 0,0 VTSAY "Digite" VTGET cNome VALID !Empty(cNome)
	@ 5,5 CLEAR
	WEB EXTENDED INIT "x" START "y"
	WEB EXTENDED END
	ConOut("ok")`)
	confere8(t, out, "ok")
}

func TestLeva8bNewDireto(t *testing.T) {
	// New() posicional, como o #xcommand expande
	out := roda8(t, `
	Local oDlg, oLbx, cVar := "b"
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "x" PIXEL
	oLbx := TListBox():New(10, 20, {|u| If(PCount() > 0, cVar := u, cVar)}, {"a","b"}, 100, 50, , oDlg)
	oLbx:Select(1)
	ConOut(cVar + " " + cValToChar(oLbx:nAt) + " " + cValToChar(oLbx:nWidth))`)
	confere8(t, out, "a 1 100")
}

func TestLeva8bNomesSintetizadosTemImplementacao(t *testing.T) {
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	nomes := []string{
		"MSDIALOG", "ACTIVATE_MSDIALOG", "AT_BOX", "AT_SAY", "AT_GET", "AT_MSGET", "AT_MSSAY", "AT_BUTTON",
		"AT_LISTBOX", "AT_CHECKBOX", "AT_COMBOBOX", "AT_MSCOMBOBOX", "AT_COMBOZEUS", "AT_RADIO", "AT_GROUP",
		"AT_BMPBUTTON", "AT_BITMAP", "AT_JPEG", "AT_ICON", "AT_FOLDER", "AT_TABS", "AT_MSPANEL", "AT_SCROLLBOX",
		"AT_BTNBMP", "AT_METER", "AT_REPOSITORY", "AT_BROWSE", "AT_MSGRAPHIC", "AT_CLEAR", "AT_VTSAY", "AT_VTGET",
		"DIALOG", "WINDOW", "WIZARD", "PANEL", "TIMER", "BUTTONBAR", "BUTTON", "CURSOR", "PAGES", "LISTBOX",
		"MSGITEM", "MESSAGE", "SBUTTON", "BITMAP", "REPORT", "SECTION", "CELL", "DEFINE_BREAK", "FUNCTION",
		"MENU_ITEM", "DB_ADD_TREE", "WEB_EXTENDED", "PANELONLINE", "SETKEY",
		"SET_PRINT", "SET_COLOR", "SET_CURSOR", "SET_MESSAGE", "SET_RESOURCES",
	}
	for _, n := range nomes {
		if _, ok := v.natives[n]; !ok {
			t.Errorf("nome sintetizado de tela/relatório sem implementação: %s", n)
		}
	}
}

// Todo nome de CallExpr literal do parser tem de estar implementado ou na lista dos que não são de tela.
func TestLeva8bFonteDoParserSemNomeOrfao(t *testing.T) {
	src := lerFonteParser(t)
	naoTela := map[string]bool{ // comandos de banco/ambiente/linguagem tratados por outras frentes ou fora da tela
		"WSRESTFUL": true, "WSMETHOD": true, "STORE_VARS": true, "STORE_MACRO": true, "RESET_ENVIRONMENT": true,
		"REPLACE_FIELDS": true, "RELEASE_VARS": true, "PUBLISH_MODEL": true, "POPMSGCOUNT": true, "PARAM_TYPE": true,
		"OPERATOR_": true, "MAILRECEIVE": true, "LOCATE_RECORD": true, "INDEX_ON": true, "IIF": true, "ENDTRAN": true,
		"__DLGX": true, "DELETE_RECORD": true, "DELETE_NODE": true, "DELETE_FILE": true, "DECLARE_MACRO_VAR": true,
		"CREATE_XMLFILE": true, "CREATE_SCOPE": true, "COPY_TO_MEMORY": true, "COPY_TO": true, "COPY_FILE": true,
		"CONIN": true, "ARRAY": true, "APPEND_FROM": true, "ADD_NODE": true, "ACLONE": true, "AADD": true,
		"SET_DATE": true, "SET_BROWSE": true, "SET_": true, "AT_": true, "ADD_": true,
		"P": true, "L": true, "V": true, // parâmetros do bloco do SET KEY (identificadores, não chamadas)
	}
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	for _, m := range reNomeParser.FindAllStringSubmatch(src, -1) {
		n := m[1]
		if naoTela[n] {
			continue
		}
		if _, ok := v.natives[n]; !ok {
			t.Errorf("o parser sintetiza %q e a VM não tem implementação (nem consta como fora de tela)", n)
		}
	}
}

var _ = strings.Contains

var reNomeParser = regexp.MustCompile(`Name: *"([A-Z_0-9]+)"`)

func lerFonteParser(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../parser/expressions.go")
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile("../parser/at_controles.go")
	return string(b) + string(b2)
}

// O caso medido: LISTBOX FIELDS HEADER dentro de um MSDIALOG (quebrava com
// "cannot find function AT_LISTBOX in AppMap") e vai à tela web como grade.
func TestLeva8bListBoxFieldsHeaderNoMsDialog(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{func(dialogSpec) dialogAction { return dialogAction{Action: "close"} }}}
	out := rodaComDlg(t, ui, `
#include "protheus.ch"
User Function T()
	Local oDlg, oLbx
	DEFINE MSDIALOG oDlg FROM 0,0 TO 300,400 TITLE "Lista" PIXEL
	@ 10,10 LISTBOX oLbx FIELDS HEADER "A","B" SIZE 100,50 OF oDlg PIXEL
	oLbx:SetArray({{"1","x"},{"2","y"}})
	ConOut(ValType(oLbx) + " " + cValToChar(oLbx:nAt))
	ACTIVATE MSDIALOG oDlg CENTERED
Return
`)
	confere8(t, out, "O 1")
	if len(ui.specs) != 1 {
		t.Fatalf("diálogo não abriu: %+v", ui.specs)
	}
}

func TestLeva8bRedefineListBoxSemDialogo(t *testing.T) {
	out := roda8(t, `
	Local oLbx
	REDEFINE LISTBOX oLbx FIELDS "a","b" HEAD "A","B" SIZES 10,20 ID 101
	ConOut(ValType(oLbx) + " " + cValToChar(Len(oLbx:aHeaders)) + " " + cValToChar(oLbx:aColSizes[2]))`)
	confere8(t, out, "O 2 20")
}
