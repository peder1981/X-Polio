package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Comportamentos medidos no Protheus real (build 7.00.210324P), ver a nota
// Joplin "Protheus real — comportamento medido de PswRet, SetModulo...".

const leva4Dic = `
Static Function Dic()
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_ARQUIVO TEXT, X2_NOME TEXT)")
    TCSqlExec("INSERT INTO SX2 VALUES ('SA1','SA1','Clientes'), ('SC5','SC5','Pedidos')")
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_CONTEXT TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SC5','01','C5_FILIAL','C',2,0,'Filial','Filial',''), ('SC5','02','C5_NUM','C',6,0,'Numero','Numero do Pedido',''), ('SC5','03','C5_TIPO','C',1,0,'Tipo','Tipo do Pedido',''), ('SC5','04','C5_CLIENTE','C',6,0,'Cliente','Codigo do Cliente',''), ('SC5','05','C5_LOJACLI','C',2,0,'Loja','Loja do Cliente',''), ('SC5','06','C5_VIRT','C',3,0,'Virtual','Campo Virtual','V')")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1','01','A1_FILIAL','C',2,0,'Filial','Filial',''), ('SA1','02','A1_COD','C',6,0,'Codigo','Codigo do Cliente',''), ('SA1','03','A1_NOME','C',20,0,'Nome','Nome',''), ('SA1','04','A1_LC','N',12,2,'Limite','Limite de Credito','')")
    TCSqlExec("CREATE TABLE SA1 (A1_FILIAL TEXT, A1_COD TEXT, A1_NOME TEXT, A1_LC NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_FILIAL, A1_COD, A1_NOME, A1_LC) VALUES ('  ','000001','ALFA',10), ('  ','000002','BETA',20)")
    TCSqlExec("CREATE TABLE SC5 (C5_FILIAL TEXT, C5_NUM TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('SA1','1','A1_FILIAL+A1_COD')")
Return
`

func TestLeva4Dicionario(t *testing.T) {
	out := rodaComBanco(t, leva4Dic+`
User Function T()
    Local a, o, nRec
    Dic()
    a := FWVetByDic({{"C5_CLIENTE","x"},{"ZZ_FAKE",1},{"C5_NUM","1"},{"C5_TIPO","N"}}, "SC5")
    ConOut(a[1][1] + "," + a[2][1] + "," + a[3][1] + "," + a[4][1])
    a := FWVetByDic({{{"C5_TIPO",1},{"C5_NUM",2}}, {{"C5_LOJACLI",1},{"C5_FILIAL",2}}}, "SC5", .T.)
    ConOut(a[1][1][1] + a[2][1][1])
    a := FWVetByDic({{"c5_tipo",1},{"c5_num",2}}, "SC5")
    ConOut(a[1][1])
    ConOut(cValToChar(AliasInDic("SA1")) + cValToChar(AliasInDic("ZZ9")) + cValToChar(FWAliasInDic("SC5")))
    DbSelectArea("SC5")
    ConOut(cValToChar(ChkFile("SA1")) + cValToChar(ChkFile("ZZ9")) + Alias())
    ConOut(cValToChar(ChkFile("SA1", .F., "XSA1")) + Alias() + XSA1->A1_NOME)
    o := FWSX3Util():New()
    ConOut(FWSX3Util():GetFieldType("A1_COD") + "[" + FWSX3Util():GetFieldType("NAOHA") + "]" + FWSX3Util():GetDescription("A1_COD"))
    a := FWSX3Util():GetFieldStruct("A1_LC")
    ConOut(a[1] + "|" + a[2] + cValToChar(a[3]) + cValToChar(a[4]))
    a := FWSX3Util():GetAllFields("SC5", .F.)
    ConOut(cValToChar(Len(a)) + a[2] + "/" + cValToChar(Len(FWSX3Util():GetAllFields("SC5", .T.))))
    a := FWSX3Util():GetListFieldsStruct("SA1")
    ConOut(cValToChar(Len(a)) + a[3][1] + a[3][2] + cValToChar(a[3][3]))
    DbSelectArea("SA1")
    DbSetOrder(1)
    DbGoTop()
    DbSkip()
    nRec := Recno()
    ConOut(GetAdvFVal("SA1", "A1_NOME", "  000001", 1, "dflt") + "|" + GetAdvFVal("SA1", "A1_NOME", "  999999", 1, "dflt") + "|" + cValToChar(GetAdvFVal("SA1", "A1_LC", "  999999", 1, 5)))
    a := GetAdvFVal("SA1", {"A1_NOME", "A1_LC"}, "  000001", 1)
    ConOut(a[1] + cValToChar(a[2]) + cValToChar(Recno() == nRec) + Alias())
Return
`)
	want := "C5_NUM,C5_TIPO,C5_CLIENTE,ZZ_FAKE\nC5_NUMC5_FILIAL\nc5_tipo\n.T..F..T.\n.T..F.SC5\n.T.XSA1ALFA\n" +
		"C[]Codigo do Cliente\nA1_LC     |N122\n5C5_NUM/6\n4A1_NOMEC20\n" +
		"ALFA|                    |0\nALFA10.T.SA1"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

const leva4Usr = `
Static Function Usr()
    TCSqlExec("CREATE TABLE SYS_USR (USR_ID TEXT, USR_CODIGO TEXT, USR_NOME TEXT, USR_EMAIL TEXT, USR_DEPTO TEXT, USR_CARGO TEXT, USR_MSBLQL TEXT, USR_QTDACESSOS INTEGER, USR_DTINC TEXT, USR_DTCHGPSW TEXT, USR_ANO INTEGER, USR_RAMAL TEXT, USR_NIVELREAD INTEGER, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR (USR_ID, USR_CODIGO, USR_NOME, USR_EMAIL, USR_DEPTO, USR_CARGO, USR_MSBLQL, USR_QTDACESSOS, USR_DTINC, USR_DTCHGPSW, USR_ANO, USR_RAMAL, USR_NIVELREAD) VALUES ('000002','peder','Peder M','p@x.com','TI','Dev','2',1,'20260101','20260201',4,'12',5), ('000003','bloq','Bloqueado','','','','1',1,'','',4,'',5)")
    TCSqlExec("CREATE TABLE SYS_USR_GROUPS (USR_ID TEXT, USR_GRUPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR_GROUPS (USR_ID, USR_GRUPO) VALUES ('000002','000001'), ('000002','000000')")
    TCSqlExec("CREATE TABLE SYS_USR_MODULE (USR_ID TEXT, USR_MODULO INTEGER, USR_CODMOD TEXT, USR_NIVEL INTEGER, USR_ARQMENU TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR_MODULE (USR_ID, USR_MODULO, USR_CODMOD, USR_NIVEL, USR_ARQMENU) VALUES ('000002',2,'SIGACOM',5,'X'), ('000002',1,'SIGAATF',5,' ')")
Return
`

func TestLeva4Usuarios(t *testing.T) {
	out := rodaComBanco(t, leva4Usr+`
User Function T()
    Local a
    Usr()
    ConOut(cValToChar(PswOrder(1)) + cValToChar(PswSeek("000002", .T.)))
    a := PswRet()
    ConOut(cValToChar(Len(a)) + cValToChar(Len(a[1])) + cValToChar(Len(a[2])) + cValToChar(Len(a[3])) + cValToChar(Len(a[4])))
    ConOut(a[1][1] + "|" + a[1][2] + "|" + a[1][3] + "|" + a[1][4] + "|")
    ConOut(a[1][10][1] + a[1][10][2] + "|" + a[1][12] + "|" + a[1][14] + "|" + cValToChar(a[1][15]) + DToS(a[1][16]) + cValToChar(a[1][17]) + cValToChar(a[1][18]) + DToS(a[1][24]) + cValToChar(a[1][25]))
    ConOut(a[3][1] + "|" + a[3][2] + "|" + a[3][3])
    ConOut(cValToChar(Len(PswRet(1))) + cValToChar(Len(a[1][22])))
    PswOrder(2)
    ConOut(cValToChar(PswSeek("BLOQ")) + cValToChar(PswRet(1)[1][17]))
    ConOut(cValToChar(PswSeek("ninguem")) + "[" + PswRet(1)[1][2] + "]")
    ConOut(UsrRetName("000002") + "|" + UsrFullName("000002") + "|" + UsrRetMail("000002") + "|" + UsrRetName("999999") + "|")
    SetModulo("SIGAFAT", "FAT")
    ConOut(cModulo + cValToChar(nModulo))
    SetModulo("SIGAXYZ", "XYZ")
    ConOut(cModulo + cValToChar(nModulo))
Return
`)
	pad := func(s string, n int) string { return s + strings.Repeat(" ", n-len(s)) }
	want := "1.T.\n4261399" + "4\n" +
		"000002|" + pad("peder", 25) + "|******|" + pad("Peder M", 40) + "|\n" +
		"000001000000|" + pad("TI", 40) + "|" + pad("p@x.com", 150) + "|120260201.F.420260101" + "5\n" +
		"015|025/SYSTEM/SIGACOM.XNU|035\n" +
		"120\n" +
		".T..T.\n.F.[]\n" +
		"peder|Peder M|p@x.com||\nFAT5\nXYZ0"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva4MoedaMarcaJson(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local o, c1, c2
    TCSqlExec("CREATE TABLE SM2 (M2_DATA TEXT, M2_MOEDA2 NUMERIC, M2_MOEDA3 NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SM2 (M2_DATA, M2_MOEDA2, M2_MOEDA3) VALUES ('20261201', 5, 0)")
    ConOut(cValToChar(xMoeda(100, 2, 1, Date(), 2, 5.257)) + "|" + cValToChar(xMoeda(100, 2, 1, Date(), , 5.257777)) + "|" + cValToChar(xMoeda(100, 1, 2, Date(), 0, 1, 3)) + "|" + cValToChar(xMoeda(100, 2, 3, Date(), 2, 4, 2)))
    ConOut(cValToChar(xMoeda(100.456, 2, 2, Date(), 2)) + "|" + cValToChar(xMoeda(100, 1)) + "|" + cValToChar(xMoeda(100, 2, 1, SToD("20261201"), 2)) + "|" + cValToChar(xMoeda(100, 3, 1, SToD("20261201"), 2)) + "|" + cValToChar(xMoeda(100, 2, 1, SToD("20261202"), 2)))
    ConOut(cValToChar(RecMoeda(SToD("20261201"), 2)) + cValToChar(RecMoeda(SToD("20261202"), 2)))
    c1 := GetMark()
    c2 := GetMark()
    ConOut(cValToChar(Len(c1)) + cValToChar(c1 != c2))
    ConOut(cValToChar(FWJsonDeserialize('{"a":1,"b":"x","c":[1,2],"d":{"e":true}}', @o)) + cValToChar(o:a) + o:b + cValToChar(Len(o:c)) + cValToChar(o:d:e))
    ConOut(cValToChar(FWJsonDeserialize('{xx', @o)) + ValType(o))
    ConOut(cValToChar(Len(FWGetDialogSize())) + cValToChar(FWGetDialogSize()[3]) + "[" + GetWSCError(1) + "]" + ValType(GetWSCError(3)))
    LjMsgRun("m", "t", {|| ConOut("bloco") })
    ConOut(ValType(CursorWait()) + ValType(CursorArrow()))
    ConOut(cValToChar(Rastro("X")))
Return
`)
	want := "525.7|525.77|33|200\n100.456|100|500|0|0\n50\n2.T.\n.T.1x2.T.\n.F.U\n40[]U\nbloco\nUU\n.F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva4FileReader(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "fr.txt")
	if err := os.WriteFile(f, []byte("linha1\r\nlinha2\n\r\nultima"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodaComBanco(t, `
User Function T()
    Local o := FWFileReader():New("`+filepath.ToSlash(f)+`")
    Local a
    ConOut(cValToChar(o:Open()) + cValToChar(o:HasLine()))
    ConOut(o:GetLine() + "|" + StrTran(o:GetLine(), Chr(10), "<LF>") + "|" + o:GetLine() + "|" + o:GetLine() + "|" + cValToChar(o:HasLine()))
    o:Close()
    o := FWFileReader():New("`+filepath.ToSlash(f)+`")
    o:Open()
    a := o:GetAllLines()
    ConOut(cValToChar(Len(a)) + cValToChar(o:GetFileSize()))
    o:Close()
    o := FWFileReader():New("`+filepath.ToSlash(f)+`")
    o:Open()
    ConOut(StrTran(StrTran(o:GetLine(.T.), Chr(13), "<CR>"), Chr(10), "<LF>"))
    o:Close()
    o := FWFileReader():New("`+filepath.ToSlash(dir)+`/nao.txt")
    ConOut(cValToChar(o:Open()) + cValToChar("abertura" $ o:Error():Message))
Return
`)
	want := ".T..T.\nlinha1|linha2<LF>|ultima||.F.\n323\nlinha1<CR><LF>\n.F..T."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva4EmpresaTravaLog(t *testing.T) {
	logf := filepath.Join(t.TempDir(), "x.log")
	t.Setenv("ADVPP_LOG", logf)
	out := rodaComBanco(t, `
User Function T()
    Local a, oErr
    Private aHeader := {{"Item","C6_ITEM","",2,0}}
    Private aCols := {{"01", .F.}, {"02", .T.}}
    Private n := 2
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    TCSqlExec("CREATE TABLE SYS_COMPANY (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_NOME TEXT, M0_FILIAL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_COMPANY (M0_CODIGO, M0_CODFIL, M0_NOME, M0_FILIAL) VALUES ('99','01','TESTE','MATRIZ'), ('99','02','TESTE','FILIAL 2')")
    ConOut(ValType(OpenSM0()) + SM0->M0_CODIGO + SM0->M0_FILIAL + FWGrpCompany())
    a := FWSM0Util():GetSM0Data(, , {"M0_NOME", "M0_FILIAL"})
    ConOut(a[1][1] + "=" + a[1][2] + "," + a[2][1] + "=" + a[2][2])
    a := FWSM0Util():GetSM0Data("99", "02", {"M0_FILIAL"})
    ConOut(a[1][2])
    ConOut(cValToChar(GdDeleted()) + cValToChar(GdDeleted(1)) + cValToChar(GdDeleted(1, aHeader, aCols)))
    TCSqlExec("CREATE TABLE ZZ2 (ZZ2_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZ2 (ZZ2_COD) VALUES ('A')")
    DbSelectArea("ZZ2")
    DbGoTop()
    ConOut(cValToChar(SimpleLock()) + cValToChar(SimpleLock("ZZ2")))
    ZZ2->(MsUnlock())
    DbSkip()
    ConOut(cValToChar(SimpleLock()))
    FWLogMsg("INFO", , "GRUPOX", "CAT", "PASSO", "ID01", "mensagem teste", 0, 0, {})
    Try
        ApMsgYesNo("pergunta", "titulo")
    Catch oErr
        ConOut("sem tela:" + cValToChar("interface" $ oErr:Description))
    EndTry
    Try
        BrwLegenda("Legenda", "Status", {{"BR_VERDE", "Aberto"}})
    Catch oErr
        ConOut("sem tela:" + cValToChar("interface" $ oErr:Description))
    EndTry
    ConOut(ValType(RpcConnect("srv", 1234, "P12", "99", "01")))
    PutSX1("TST001", "01", "Cliente?", "", "", "mv_ch1", "C", 6, 0, 0, "G", "", "SA1", "", "", "MV_PAR01", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", {"Ajuda"}, {}, {})
    PutSX1("TST001", "01", "Outro?", "", "", "mv_ch1", "C", 6, 0, 0, "G", "", "SA1", "", "", "MV_PAR01", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", {}, {}, {})
    PutSX1("TST001", "02", "Tipo?", "", "", "mv_ch2", "N", 1, 0, 1, "C", "", "", "", "", "MV_PAR02", "Sim", "", "", "", "Nao", "", "", "", "", "", "", "", "", "", "", "", {}, {}, {})
    a := TCSqlQuery("SELECT X1_ORDEM, X1_PERGUNT, X1_F3, X1_DEF01, X1_DEF02, X1_TAMANHO FROM SX1 WHERE X1_GRUPO = 'TST001' ORDER BY X1_ORDEM")
    ConOut(cValToChar(Len(a)) + AllTrim(a[1]:X1_PERGUNT) + AllTrim(a[1]:X1_F3) + AllTrim(a[2]:X1_DEF01) + AllTrim(a[2]:X1_DEF02) + cValToChar(a[1]:X1_TAMANHO))
Return
`)
	want := "U99MATRIZ99\nM0_NOME=TESTE,M0_FILIAL=MATRIZ\nFILIAL 2\n.T..F..F.\n.T..T.\n.F.\nsem tela:.T.\nsem tela:.T.\nU\n2Cliente?SA1SimNao6"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
	b, err := os.ReadFile(logf)
	if err != nil || !strings.Contains(string(b), "GRUPOX") || !strings.Contains(string(b), "mensagem teste") || !strings.Contains(string(b), "INFO") {
		t.Fatalf("FWLogMsg não gravou no log: %q (%v)", b, err)
	}
}

func TestLeva4TelaComInterface(t *testing.T) {
	ui := &dlgUI{}
	out := rodaComDlg(t, ui, `
User Function T()
    BrwLegenda("Legenda", "Status", {{"BR_VERDE", "Aberto"}, {"DISABLE", "Fechado"}})
    ConOut(cValToChar(ApMsgYesNo("p", "t")) + cValToChar(FWAlertYesNo("p", "t")) + cValToChar(FWGetDialogSize()[4]))
Return
`)
	if out != ".F..F.1366" {
		t.Fatalf("saida %q", out)
	}
	if len(ui.specs) != 1 || ui.specs[0].Title != "Legenda" || len(ui.specs[0].Rows) != 3 ||
		ui.specs[0].Rows[1][0].Text != "Aberto (verde)" || ui.specs[0].Rows[2][0].Text != "Fechado (vermelho)" {
		t.Fatalf("spec da legenda: %+v", ui.specs)
	}
}

const leva4Trb = `
Static Function Trb()
    TCSqlExec("CREATE TABLE TRB (OK TEXT DEFAULT '  ', COD TEXT, NOME TEXT, VAL NUMERIC, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO TRB (OK, COD, NOME, VAL) VALUES ('  ','1','UM',10), ('  ','2','DOIS',20), ('  ','3','TRES',30)")
    DbUseArea(.T., "TOPCONN", "TRB", "TRB", .F., .F.)
Return

Static Function Marcados(cMarca)
    Local cS := ""
    TRB->(DbGoTop())
    While !TRB->(Eof())
        If TRB->OK == cMarca
            cS += AllTrim(TRB->COD)
        EndIf
        TRB->(DbSkip())
    EndDo
Return cS
`

func TestLeva4MsSelectNoDialogo(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{s.Rows[1][0].Name: "1,3"}}
		},
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Local oDlg, oMark, nOpc := 0
    Local lInverte := .F.
    Local cMarca := "Mu"
    Local aCampos := {{"OK", , "", ""}, {"COD", , "Codigo", "@!"}, {"NOME", , "Nome", ""}}
    Trb()
    DEFINE MSDIALOG oDlg TITLE "Selecione" FROM 0,0 TO 300,400 PIXEL
    @ 5, 5 SAY "Marque os itens" OF oDlg PIXEL
    oMark := MsSelect():New("TRB", "OK", "", aCampos, @lInverte, @cMarca, {30, 1, 140, 230}, , , oDlg, , {{"VAL > 15", "BR_VERMELHO"}, {".T.", "BR_VERDE"}})
    @ 150, 5 BUTTON "Ok" ACTION (nOpc := 1) OF oDlg PIXEL
    ACTIVATE MSDIALOG oDlg CENTERED
    oMark:oBrowse:Refresh()
    ConOut(Marcados("Mu"))
Return
`)
	if out != "13" {
		t.Fatalf("saida %q", out)
	}
	g := ui.specs[0].Rows[1][0]
	if g.Kind != "grid" || !g.Mark || len(g.Columns) != 2 || g.Columns[0].Label != "Codigo" || len(g.Items) != 3 ||
		g.Items[0]["__cor"] != "verde" || g.Items[1]["__cor"] != "vermelho" || g.Items[1]["NOME"] != "DOIS" {
		t.Fatalf("grade: %+v", g)
	}
}

func TestLeva4MBrowseRotina(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction { // escolhe a linha 2 e o botão "Mostrar"
			return dialogAction{Action: "button", Index: 1, Data: map[string]string{"__GRID": "2"}}
		},
		func(s dialogSpec) dialogAction { // Fechar (último botão)
			return dialogAction{Action: "button", Index: len(s.Buttons) - 1}
		},
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Private cCadastro := "Cadastro TRB"
    Private aRotina := {{"Pesquisar", "AllwaysTrue", 0, 1}, {"Mostrar", "U_MOSTRA", 0, 2}}
    Trb()
    MBrowse(6, 1, 22, 75, "TRB", , , , , , {{"VAL > 25", "BR_AZUL"}}, , , , , , , , "VAL >= 20")
    ConOut("fim" + cValToChar(TRB->(Recno())))
Return

User Function Mostra(cAlias, nReg, nOpc)
    ConOut(cAlias + cValToChar(nReg) + cValToChar(nOpc) + (cAlias)->NOME + cValToChar(ALTERA))
Return
`)
	if out != "TRB22DOIS.F.\nfim2" {
		t.Fatalf("saida %q", out)
	}
	s := ui.specs[0]
	if s.Title != "Cadastro TRB" || len(s.Rows[0][0].Items) != 2 || s.Rows[0][0].Items[1]["__cor"] != "azul" ||
		len(s.Buttons) != 4 || s.Buttons[2].Text != "Legenda" {
		t.Fatalf("spec: %+v", s)
	}
}

func TestLeva4FWMarkBrowse(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{"__GRID": "2,3"}}
		},
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	out := rodaComDlg(t, ui, leva4Trb+`
User Function T()
    Local oCol
    Private oBrw
    Private aRotina := {{"Processar", "U_PROC", 0, 4}}
    Trb()
    oCol := FWBrwColumn():New()
    oCol:SetData({|| TRB->COD + "-" + TRB->NOME})
    oCol:SetTitle("Item")
    oBrw := FWMarkBrowse():New()
    oBrw:SetAlias("TRB")
    oBrw:SetFieldMark("OK")
    oBrw:SetColumns({oCol})
    oBrw:SetDescription("Marcar")
    oBrw:AddLegend("VAL < 15", "GREEN", "Baixo")
    oBrw:SetFilterDefault("VAL > 5")
    oBrw:Activate()
Return

User Function Proc()
    ConOut(Marcados(oBrw:Mark()) + cValToChar(Len(oBrw:Mark())))
Return
`)
	if out != "232" {
		t.Fatalf("saida %q", out)
	}
	g := ui.specs[0].Rows[0][0]
	if !g.Mark || len(g.Columns) != 1 || g.Columns[0].Label != "Item" || g.Items[0]["CITEM"] != "1-UM" || g.Items[0]["__cor"] != "green" {
		t.Fatalf("grade: %+v", g)
	}
}

func TestLeva4FWBrowseArrayESemTela(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		func(s dialogSpec) dialogAction {
			return dialogAction{Action: "button", Index: 0, Data: map[string]string{"__GRID": "2"}}
		},
		func(s dialogSpec) dialogAction { return dialogAction{Action: "button", Index: len(s.Buttons) - 1} },
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Private aDados := {{"a", 1}, {"b", 2}}
    Private oBrw := FWBrowse():New()
    Private aRotina := {{"Ver", {|| ConOut(aDados[oBrw:nAt][1]) }, 0, 2}}
    oBrw:SetArray(aDados)
    oBrw:SetColumns({{"Letra", {|| aDados[oBrw:nAt][1]}, "C", "", 1, 5, 0}})
    oBrw:Activate()
Return
`)
	if out != "b" {
		t.Fatalf("saida %q", out)
	}
	if it := ui.specs[0].Rows[0][0].Items; len(it) != 2 || it[1]["CLETRA"] != "b" {
		t.Fatalf("itens: %+v", it)
	}
	out = rodaComBanco(t, leva4Trb+`
User Function T()
    Local oErr
    Private aRotina := {}
    Trb()
    Try
        MBrowse(6, 1, 22, 75, "TRB")
    Catch oErr
        ConOut(cValToChar("interface" $ oErr:Description))
    EndTry
Return
`)
	if out != ".T." {
		t.Fatalf("sem tela: %q", out)
	}
}
