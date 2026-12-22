package vm

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Erro capturado em uma linha: usado para comparar a mensagem do AppServer.
const l6bTrap = `
Static Function Tr(bB)
    Local oE, cR := ""
    Begin Sequence
        cR := cValToChar(Eval(bB))
    Recover Using oE
        cR := "ERRO " + oE:Description
    End Sequence
Return cR
`

func l6bRoda(t *testing.T, corpo string) string {
	t.Helper()
	return rodaComBanco(t, "User Function T()\n"+corpo+"\nReturn\n"+l6bTrap)
}

func l6bLinhas(t *testing.T, got string, want ...string) {
	t.Helper()
	if exp := strings.TrimSpace(strings.Join(want, "\n")); got != exp {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", got, exp)
	}
}

func TestLeva6bWFTokenChar(t *testing.T) {
	out := l6bRoda(t, `
    ConOut(cValToChar(Len(WFTokenChar("a;b;c",";"))) + "|" + WFTokenChar("a;b;c")[2])
    ConOut(cValToChar(Len(WFTokenChar("a;b;;c",";"))) + "|" + WFTokenChar("a;b;;c",";")[3] + "|")
    ConOut(cValToChar(Len(WFTokenChar(";a;b;",";"))) + "|" + WFTokenChar(";a;b;",";")[1] + "|")
    ConOut(cValToChar(Len(WFTokenChar("a;;",";"))) + cValToChar(Len(WFTokenChar(";",";"))) + cValToChar(Len(WFTokenChar(";;",";"))) + cValToChar(Len(WFTokenChar("a; ",";"))))
    ConOut(cValToChar(Len(WFTokenChar("",";"))) + cValToChar(Len(WFTokenChar())) + cValToChar(Len(WFTokenChar("A"))))
    ConOut(WFTokenChar("a::b::c","::")[2] + "|" + WFTokenChar("a::b::c","::")[3])
    ConOut(WFTokenChar(" a ; b ",";")[1] + "|" + cValToChar(Len(WFTokenChar("a;b;c",";",2))))
    ConOut(cValToChar(Len(WFTokenChar("a;b;c",""))) + cValToChar(Len(WFTokenChar("abc","b"))))
    ConOut(Tr({|| WFTokenChar("a;b;c",1)}))
    ConOut(Tr({|| WFTokenChar(1)}))
    ConOut(Tr({|| WFTokenChar({})}))
`)
	l6bLinhas(t, out, "3|b", "4||", "3||", "2121", "001", ":b|:c", " a |3", "12",
		"ERRO argument #0 error, expected C->N,  function at",
		"ERRO argument #1 error, expected C->N,  function at",
		"ERRO argument #1 error, expected C->A,  function at")
}

func TestLeva6bWFForceDirEPrepEnv(t *testing.T) {
	base := filepath.ToSlash(t.TempDir())
	out := l6bRoda(t, `
    ConOut(cValToChar(WFForceDir("`+base+`/a/b/")))
    ConOut(cValToChar(WFForceDir("`+base+`/a/b/")))
    ConOut(cValToChar(WFForceDir("`+base+`/c/d.txt")))
    ConOut(cValToChar(WFForceDir(Nil)) + cValToChar(WFForceDir()))
    ConOut(Tr({|| WFForceDir(1)}))
    ConOut(Tr({|| WFForceDir({})}))
    ConOut(cValToChar(WFPrepEnv()) + cValToChar(WFPrepEnv("")))
    ConOut(cValToChar(WFPrepEnv("99","01")) + "|" + cEmpAnt + "|" + cFilAnt)
`)
	l6bLinhas(t, out, ".T.", ".T.", ".T.", ".F..F.",
		"ERRO argument #0 error, expected C->N,  function strtran",
		"ERRO argument #0 error, expected C->A,  function strtran",
		".F..F.", ".T.|99|01")
	if st, err := os.Stat(filepath.Join(base, "c", "d.txt")); err != nil || !st.IsDir() {
		t.Fatal("c/d.txt devia virar pasta")
	}
}

func TestLeva6bWFStubsMedidos(t *testing.T) {
	out := l6bRoda(t, `
    ConOut(cValToChar(WFKillProcess("A")) + cValToChar(WFKillProcess()) + cValToChar(WFMessenger("A")) + cValToChar(FWWFFluig()))
    ConOut(cValToChar(WFSendMail({"99","01"})) + "|" + cValToChar(WFSendMail({})))
    ConOut("[" + WFReturn({"99","01"}) + "]" + "[" + WFReturn({"",""}) + "]" + "[" + WFReturn({"99",1}) + "]")
    ConOut(Tr({|| WFReturn({})}))
    ConOut(Tr({|| WFReturn("A")}))
    ConOut(Tr({|| WFReturn({1,2})}))
    ConOut(Tr({|| WFReturn({"A"},"B")}))
    ConOut(Tr({|| WFReturn({"A"},.T.)}))
    ConOut(Tr({|| WFReturn({"A"},.F.,"C")}))
    ConOut(Tr({|| WFSendMail("A")}))
    ConOut(Tr({|| WFSendMail(1)}))
`)
	l6bLinhas(t, out, ".T..T..F..F.", "|", "[][][]",
		"ERRO array out of bounds [1] of [0] ",
		"ERRO variable is not array - Type [C]",
		"ERRO type mismatch on + ",
		"ERRO type mismatch on .OR. ",
		"ERRO array out of bounds [2] of [1] ",
		"ERRO type mismatch on .NOT. ",
		"ERRO argument #0 error, expected A->C,  function aadd",
		"ERRO argument error in function Len()")
}

func TestLeva6bWFSalvaID(t *testing.T) {
	out := l6bRoda(t, `
    TCSqlExec("CREATE TABLE SCR (CR_NUM TEXT, CR_DT TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO SCR VALUES ('1', '', ' ', 1)")
    DbUseArea(.T., "TOPCONN", "SCR", "SCR", .T., .F.)
    ConOut(cValToChar(WFSalvaID("SCR", "CR_DT", "20260101")))
    ConOut(SCR->CR_DT)
    ConOut(Tr({|| WFSalvaID("NAOEXISTE", "X", 1)}))
    ConOut(Tr({|| WFSalvaID()}))
    ConOut("fim")
`)
	l6bLinhas(t, out, ".T.", "20260101", "ERRO  Alias does not exist: NAOEXISTE ", "ERRO type mismatch on + ", "fim")
}

func TestLeva6bWFProcessID(t *testing.T) {
	t.Setenv("XPOLIO_WF_SEQ", filepath.Join(t.TempDir(), "seq"))
	dir := filepath.ToSlash(t.TempDir())
	os.WriteFile(filepath.Join(dir, "m.htm"), []byte("<p>Ola !nome!</p>"), 0o644)
	out := l6bRoda(t, `
    Local oP, oP2, cId, cId2, cT
    oP := TWFProcess():New("XP1", "Teste")
    ConOut(oP:fProcessID + "|" + oP:fTaskID)
    cT := oP:NewTask("T", "`+dir+`/m.htm")
    ConOut(cValToChar(cT) + "|" + oP:fProcessID + "|" + oP:fTaskID + "|" + oP:cHtmlFile)
    oP2 := TWFProcess():New("XP2", "Teste 2")
    oP2:NewTask("T", "`+dir+`/m.htm")
    cId := oP:Start("`+dir+`/out/")
    cId2 := oP2:Start()
    ConOut(cValToChar(Len(cId)) + "|" + Left(cId, 10) + "|" + Left(cId2, 10))
    ConOut(cId)
    oP:NewTask("T", "`+dir+`/m.htm")
    ConOut(Left(oP:Start(), 10))
    ConOut(oP:fProcessID)
    oP2:NewTask("T", "`+dir+`/naoexiste.htm")
    ConOut(oP2:fTaskID)
    ConOut(Tr({|| oP2:Start()}))
    oP2 := TWFProcess():New("XP3", "Teste 3")
    ConOut(Tr({|| oP2:Start()}))
    ConOut(oP2:fProcessID)
`)
	ls := strings.Split(out, "\n")
	if len(ls) != 10 {
		t.Fatalf("saída %q", out)
	}
	if ls[0] != "00000001|00" || ls[1] != ".F.|00000001|01|"+dir+"/m.htm" {
		t.Fatalf("linhas 0-1 %q", ls[:2])
	}
	// Segundos do dia em hexa: 4 dígitos até 18:12, 5 depois (65536 s).
	if want := strconv.Itoa(10+len(l6bWFToken(time.Now()))) + "|0000000101|0000000201"; ls[2] != want {
		t.Fatalf("ids %q", ls[2])
	}
	if !regexp.MustCompile(`^0000000101[0-9a-f]{10,11}$`).MatchString(ls[3]) {
		t.Fatalf("formato do ID %q", ls[3])
	}
	if ls[4] != "0000000102" || ls[5] != "00000001" || ls[6] != "02" ||
		ls[7] != "ERRO variable is not array - Type [U]" || ls[8] != "ERRO variable is not array - Type [U]" || ls[9] != "00000003" {
		t.Fatalf("restante %q", ls[4:])
	}
	if _, err := os.Stat(filepath.Join(dir, "out", ls[3]+".htm")); err != nil {
		t.Fatalf("html do Start não gravado: %v", err)
	}
}

func TestLeva6bWFProcessSequenciaPersiste(t *testing.T) {
	seq := filepath.Join(t.TempDir(), "seq")
	t.Setenv("XPOLIO_WF_SEQ", seq)
	for i := 0; i < 2; i++ {
		out := l6bRoda(t, `ConOut(TWFProcess():New("A","B"):fProcessID)`)
		want := map[int]string{0: "00000001", 1: "00000002"}[i]
		if out != want {
			t.Fatalf("execução %d: %q, esperado %q", i, out, want)
		}
	}
	if b, _ := os.ReadFile(seq); strings.TrimSpace(string(b)) != "2" {
		t.Fatalf("arquivo da sequência %q", b)
	}
}

func TestLeva6bHTMLDefault(t *testing.T) {
	out := l6bRoda(t, `
    Local cH := HTMLDefault("Titulo", "Msg")
    ConOut(cValToChar(Len(cH)))
    ConOut(cValToChar("<span class=" + Chr(34) + "titulo_opcao" + Chr(34) + ">Titulo</span>" $ cH))
    ConOut(cValToChar("<p>Msg!</p>" $ cH))
    ConOut(cValToChar('<a href="W_TCFW006.APW" target="divPrincipal">' $ cH))
    ConOut(cValToChar(Left(cH, 43) + Chr(13) + Chr(10) + "<!doctype" == Left(cH, 54)))
    ConOut(cValToChar(Right(cH, 9) == "</html>" + Chr(13) + Chr(10)))
    ConOut(cValToChar("</td>" + Chr(13) + Chr(10) + "</tr>" + Chr(13) + Chr(10) + "</table>" $ HTMLDefault("T","M","")))
    ConOut(cValToChar("<td>" + Chr(13) + Chr(10) + "Y" + Chr(13) + Chr(10) + "</td>" $ HTMLDefault("T","M","Y")))
    ConOut(cValToChar('W_TCFWRETURN.APW" >' $ HTMLDefault("T","M","Y",.T.)) + cValToChar('W_TCFWRETURN.APW" >' $ HTMLDefault("T","M",Nil,2)) + cValToChar('W_TCFWRETURN.APW' $ HTMLDefault("T","M",Nil,0)))
    ConOut(cValToChar("<span class=" + Chr(34) + "titulo_opcao" + Chr(34) + "></span>" $ HTMLDefault()) + cValToChar("<p>!</p>" $ HTMLDefault(Nil, "")))
    ConOut(Tr({|| HTMLDefault(1)}))
    ConOut(Tr({|| HTMLDefault("T", 1)}))
    ConOut(Tr({|| HTMLDefault("T", "M", 1)}))
    ConOut(Tr({|| HTMLDefault("T", "M", Nil, "x")}))
    ConOut(Tr({|| HTMLDefault("T", "M", Nil, .F., "z")}))
`)
	ls := strings.Split(out, "\n")
	if ls[0] != "1858" {
		t.Logf("tamanho %s (informativo)", ls[0])
	}
	l6bLinhas(t, strings.Join(ls[1:], "\n"), ".T.", ".T.", ".T.", ".T.", ".T.", ".T.", ".T.", ".T..T..F.", ".T..T.",
		"ERRO type mismatch on + ", "ERRO type mismatch on + ", "ERRO type mismatch on + ",
		"ERRO invalid typecast in file ../../../advpl/instrvar.inl at line 970 ",
		"ERRO invalid typecast in file ../../../advpl/instrvar.inl at line 970 ")
}

func TestLeva6bRedirPageEIDs(t *testing.T) {
	out := l6bRoda(t, `
    ConOut(RedirPage("A"))
    ConOut(RedirPage("A","B"))
    ConOut(RedirPage("A","B",0))
    ConOut(StrTran(RedirPage("A","B",2), Chr(13) + Chr(10), "|"))
    ConOut(StrTran(RedirPage("G","H",0.5), Chr(13) + Chr(10), "|"))
    ConOut(StrTran(RedirPage("K","L",1.4), Chr(13) + Chr(10), "|"))
    ConOut(Tr({|| RedirPage()}))
    ConOut(Tr({|| RedirPage("A",1)}))
    ConOut(Tr({|| RedirPage("A","B",.T.)}))
    ConOut(StrTran(HTMLProcID(), Chr(13) + Chr(10), "|"))
    ConOut(StrTran(HTMLProcID(1.5), Chr(13) + Chr(10), "|"))
    ConOut(StrTran(HTMLProcID(-1), Chr(13) + Chr(10), "|"))
    ConOut(Tr({|| HTMLProcID("A")}))
    ConOut(Tr({|| HTMLProcID(.T.)}))
    ConOut(TCFRetDirImg() + TCFRetDirImg("A", 1) + "|" + RetLogoEmp())
    ConOut(Tr({|| RetLogoEmp("99")}))
`)
	cab := `<HTML><HEAD><META HTTP-EQUIV="Content-Type" content="text/html"<META HTTP-EQUIV="pragma" content="no-cache"><META HTTP-EQUIV="Expires" content="-1">`
	l6bLinhas(t, out,
		cab+`<META HTTP-EQUIV="Refresh" content="0; url=A"></HEAD></HEAD></HTML>`,
		cab+`<script>B.window.location="A"</script></HEAD></HEAD></HTML>`,
		cab+`<script>B.window.location="A"</script></HEAD></HEAD></HTML>`,
		cab+`<script>|setTimeout("autoredir()",    2000);|function autoredir() { B.window.location="A"; }|</script>|</HEAD></HEAD></HTML>`,
		cab+`<script>|setTimeout("autoredir()",     500);|function autoredir() { H.window.location="G"; }|</script>|</HEAD></HEAD></HTML>`,
		cab+`<script>|setTimeout("autoredir()",    1400);|function autoredir() { L.window.location="K"; }|</script>|</HEAD></HEAD></HTML>`,
		"ERRO type mismatch on + ", "ERRO type mismatch on + ", "ERRO type mismatch on compare ",
		`<meta HTTP-EQUIV="Set-cookie" Content="ap5ProcId=0">|<meta HTTP-EQUIV="Expires" Content="-1">`,
		`<meta HTTP-EQUIV="Set-cookie" Content="ap5ProcId=2">|<meta HTTP-EQUIV="Expires" Content="-1">`,
		`<meta HTTP-EQUIV="Set-cookie" Content="ap5ProcId=-1">|<meta HTTP-EQUIV="Expires" Content="-1">`,
		"ERRO argument #0 error, expected N->C,  function str",
		"ERRO argument #0 error, expected N->L,  function str",
		"imagens-rhimagens-rh|imagens-rh/LGRO.JPG",
		"ERRO invalid typecast in file ../../../advpl/instrvar.inl at line 970 ")
}

func TestLeva6bPaginasAPH(t *testing.T) {
	out := rodaComBanco(t, `
Function H_XPAG()
Return "<b>x</b>"
User Function T()
    ConOut(Tr({|| ExecInPage("A")}))
    ConOut(Tr({|| ExecInPage("")}))
    ConOut(Tr({|| ExecInPage("XPAG.APH")}))
    ConOut(Tr({|| ExecInPage("xpag")}))
    ConOut(Tr({|| ExecInPage(" XPAG ")}))
    ConOut(Tr({|| ExecInPage()}))
    ConOut(Tr({|| ExecInPage(1)}))
    ConOut(Tr({|| PWSHTMLAlert("A")}))
    ConOut(Tr({|| W_PWSF130Cpy()}))
    ConOut(Tr({|| GridHeader()}))
    ConOut(Tr({|| GridHeader("A","B")}))
    ConOut(cValToChar(GridHeader({},{})) + cValToChar(GridHeader({{"A1_COD","Codigo"}},{})))
    ConOut(Tr({|| GridHeader({"A1_COD"},{"A1_NOME"})}))
    ConOut(Tr({|| GridHeader({},{},"X")}))
    ConOut(Tr({|| GridLinesEx()}))
    ConOut(Tr({|| GridLinesEx({1,2,3,4,5})}))
    ConOut(Tr({|| GridLinesEx({})}))
Return
`+l6bTrap)
	l6bLinhas(t, out,
		"ERRO [APWEXERR_0007] APH page [A] not found in .RPO",
		"ERRO [APWEXERR_0007] APH page [] not found in .RPO",
		"ERRO [APWEXERR_0007] APH page [XPAG.APH] not found in .RPO",
		"ERRO type mismatch on + ",
		"ERRO type mismatch on + ",
		"ERRO argument #0 error, expected C->U,  function upper",
		"ERRO argument #0 error, expected C->N,  function upper",
		"ERRO [APWEXERR_0005] Function PWSHTMLALERT requires APWEBEX Routines.",
		"ERRO invalid use of httpSession in file ../../../advpl/globallst.cpp at line 357 ",
		"ERRO argument error in function Len()",
		"ERRO variable is not array - Type [C]",
		"",
		"ERRO variable is not an object ",
		"ERRO variable is not array - Type [C]",
		"ERRO variable is not array - Type [U]",
		"ERRO array out of bounds [8] of [5] ",
		"ERRO array out of bounds [5] of [0] ")
}

func TestLeva6bWSFuncoes(t *testing.T) {
	out := l6bRoda(t, `
    Local aA := WSAutoOpc({{"a1_cod","001"},{"A1_NOME",Nil},{"A1_VEND",3},{"X","y",Nil}}, 3)
    ConOut(cValToChar(Len(aA)) + "|" + aA[1][1] + "|" + aA[2][1] + "|" + cValToChar(Len(aA[3])))
    ConOut(cValToChar(Len(WSAutoOpc({{"A",Nil},{"B",Nil}}))) + cValToChar(Len(WSAutoOpc({}))) + cValToChar(Len(WSAutoOpc({},{}))))
    ConOut(cValToChar(Len(WSAutoOpc({{"A",""},{"B",0},{"C",.F.},{"D",{}}}, .T.))))
    ConOut(Tr({|| WSAutoOpc({{"A","x"}}, "")}))
    ConOut(Tr({|| WSAutoOpc({{"A","x"}}, {})}))
    ConOut(Tr({|| WSAutoOpc({{"A"}})}))
    ConOut(Tr({|| WSAutoOpc({"A","B"})}))
    ConOut(Tr({|| WSAutoOpc("A")}))
    ConOut(Tr({|| WSAutoOpc()}))
    ConOut(Tr({|| WSAutoOpc(1)}))
    ConOut("[" + WSProcH({{"A1_COD"}}, "SA1") + "][" + WSProcH({}, "SA1") + "][" + WSProcH({{"A1_COD"}}, "") + "]")
    ConOut(Tr({|| WSProcH({{"A1_COD"}})}))
    ConOut(Tr({|| WSProcH({}, 1)}))
    ConOut(Tr({|| WSProcH({}, {})}))
    ConOut(Tr({|| WSProcH("SA1")}))
    ConOut(Tr({|| WSProcH({"A1_COD"}, "SA1")}))
    ConOut(Tr({|| WSProcH({{}}, "SA1")}))
    ConOut(cValToChar(UserFields()) + cValToChar(UserFields("SA1")) + cValToChar(PutUserFields()) + cValToChar(PutUserFields("SA1",{})))
    ConOut(Tr({|| PutUserFields("A","B","C")}))
    ConOut(cValToChar(WSChangeModule("M")) + cValToChar(WSChangeModule()) + cValToChar(WSChgURL("A")) + cValToChar(WSChgURL(1,{})) + cValToChar(WSChgURL()))
    ConOut(Tr({|| WSChangeModule(1)}))
    ConOut(Tr({|| WSChangeModule({})}))
    ConOut(Tr({|| WSChgURL("A",{},{})}))
`)
	l6bLinhas(t, out, "3|a1_cod|A1_VEND|3", "000", "4",
		"ERRO type mismatch on .NOT. ", "ERRO type mismatch on .NOT. ",
		"ERRO array out of bounds ( 2 of 1 ) ",
		"ERRO variable is not array - Type [C]", "ERRO variable is not array - Type [C]",
		"ERRO argument error in function Len()", "ERRO argument error in function Len()",
		"[][][]",
		"ERRO argument #1 error, expected C->U,  function at",
		"ERRO argument #1 error, expected C->N,  function at",
		"ERRO argument #1 error, expected C->A,  function at",
		"ERRO type mismatch on ascan",
		"ERRO variable is not array - Type [C]",
		"ERRO array out of bounds [1] of [0] ",
		".T..T..T..T.",
		"ERRO type mismatch on ascan",
		".T..T..T..T..T.",
		"ERRO type mismatch on compare ", "ERRO type mismatch on compare ", "ERRO type mismatch on compare ")
}

func TestLeva6bWSQueryAddETimeout(t *testing.T) {
	out := l6bRoda(t, `
    ConOut(WSQueryAdd("A=1","B=2") + "|" + WSQueryAdd("A","") + "|" + WSQueryAdd("","B") + "|" + WSQueryAdd("A",Nil) + "|" + WSQueryAdd("A","B","OR","C"))
    ConOut(WSQueryAdd("P=1","P") + "|" + WSQueryAdd("A AND B","C") + "|" + WSQueryAdd("tt","TT") + "|" + WSQueryAdd(" ","Z1") + "|[" + WSQueryAdd("","") + "]")
    ConOut(cValToChar(WSQueryAdd()) + cValToChar(WSQueryAdd(1)) + cValToChar(Len(WSQueryAdd({}))))
    ConOut(Tr({|| WSQueryAdd(Nil,"B")}))
    ConOut(Tr({|| WSQueryAdd("A",1)}))
    ConOut(Tr({|| WSQueryAdd(1,2)}))
    ConOut(Tr({|| WSQueryAdd("A",{})}))
    ConOut(cValToChar(WSCTimeOut()) + "|" + cValToChar(WSCTimeOut(0)) + "|" + cValToChar(WSCTimeOut(5)) + "|" + cValToChar(WSCTimeOut(Nil)) + "|" + cValToChar(WSCTimeOut("")) + "|" + cValToChar(WSCTimeOut(-1)))
    ConOut(cValToChar(WSCTimeOut(300.5)) + "|" + cValToChar(WSCTimeOut({})) + "|" + cValToChar(WSCTimeOut(.F.)) + "|" + cValToChar(WSCTimeOut("30")) + "|" + cValToChar(WSCTimeOut("  ")) + "|" + cValToChar(WSCTimeOut(.T.)) + "|" + cValToChar(WSCTimeOut()))
`)
	l6bLinhas(t, out, "A=1 AND B=2|A| AND B|A|A AND B", "P=1 AND P|A AND B AND C|tt AND TT|  AND Z1|[]", "10",
		"ERRO type mismatch on += ", "ERRO type mismatch on $ ", "ERRO type mismatch on $ ", "ERRO type mismatch on $ ",
		"120|120|5|5|5|-1", "300.5|300.5|300.5|30|30|.T.|.T.")
}

func TestLeva6bFWMarkTimer(t *testing.T) {
	out := l6bRoda(t, `
    Local oT := FwMarkTimer():New()
    Local n1, n2
    ConOut(cValToChar(oT:ElapseTime()) + "|" + cValToChar(oT:nTimer) + "|" + cValToChar(Empty(oT:dDate)) + "|" + cValToChar(oT:bValidaTrib))
    oT:StartTimer()
    Sleep(150)
    n1 := oT:ElapseTime()
    n2 := oT:ElapseTime(.T.)
    ConOut(cValToChar(n1 >= 0.15 .And. n1 < 1) + cValToChar(n2 >= n1) + cValToChar(oT:ElapseTime() >= n2) + cValToChar(oT:nTimer > 0) + cValToChar(!Empty(oT:dDate)))
    ConOut(Tr({|| oT:ElapseTime("x")}))
    ConOut(cValToChar(oT:ElapseTime(1) > 0))
    oT:ResetTimer()
    ConOut(cValToChar(oT:ElapseTime()) + "|" + cValToChar(oT:nTimer) + "|" + cValToChar(Empty(oT:dDate)))
    oT:StartTimer()
    oT:Destroy()
    ConOut(cValToChar(oT:ElapseTime()))
    ConOut(GetClassName(FwMarkTimer():New(1, 2)))
    ConOut(cValToChar(Round(oT:ElapseTime(), 3) == oT:ElapseTime()))
`)
	l6bLinhas(t, out, "0|0|.T.|", ".T..T..T..T..T.",
		"ERRO invalid typecast in file ../../../advpl/instrvar.inl at line 970 ",
		".T.", "0|0|.T.", "0", "FWMARKTIMER", ".T.")
}

func TestLeva6bEventInsertEGP(t *testing.T) {
	l6bEventos.Lock()
	l6bEventos.lista = nil
	l6bEventos.Unlock()
	out := l6bRoda(t, `
    ConOut("[" + EventInsert("002","001","ID1",1,"cargo","titulo","mensagem",.T.) + "]")
    ConOut("[" + EventInsert("002","001","ID1",9,"cargo","titulo","mensagem") + "]")
    ConOut(Tr({|| EventInsert()}))
    ConOut(Tr({|| EventInsert("A")}))
    ConOut(Tr({|| EventInsert(2,1,"ID1",1,"cargo","titulo","mensagem",.T.)}))
    ConOut(cValToChar(GPProcRegua(10)) + cValToChar(GPIncProc("passo")) + cValToChar(GPIncProc()))
`)
	l6bLinhas(t, out, "[]", "[]", "ERRO type mismatch on + ", "ERRO type mismatch on + ", "ERRO type mismatch on compare ", "")
	l6bEventos.Lock()
	defer l6bEventos.Unlock()
	if len(l6bEventos.lista) != 2 || l6bEventos.lista[0].Titulo != "titulo" || l6bEventos.lista[0].Nivel != 1 || !l6bEventos.lista[0].Publico || l6bEventos.lista[1].Nivel != 9 {
		t.Fatalf("eventos %+v", l6bEventos.lista)
	}
}

// O sufixo cresce para 5 dígitos hexa depois das 18:12:16 (65536 s do dia).
func TestLeva6bWFTokenSegundosDoDia(t *testing.T) {
	manha := time.Date(2026, 12, 22, 11, 36, 23, 0, time.UTC) // 41783 s
	tarde := time.Date(2026, 12, 22, 19, 25, 0, 0, time.UTC)  // 69900 s
	if got := l6bWFToken(manha); got != "7eac16a337" {
		t.Fatalf("manhã: %q", got)
	}
	if got := l6bWFToken(tarde); got != "7eac161110c" {
		t.Fatalf("tarde: %q", got)
	}
}
