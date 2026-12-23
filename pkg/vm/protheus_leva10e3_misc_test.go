package vm

import "testing"

const l10e3XT3O = `
Class XT3O
Data nAt
Method New() Constructor
EndClass
Method New() Class XT3O
::nAt := 1
Return Self
`

func TestLeva10e3Misc(t *testing.T) {
	t.Run("B1", func(t *testing.T) {
		l10e3Confere(t, `Local n := 0, c := "", a := {}, nS := 0, x := Nil, d := Date(), h := "", nH := 0
Private nSeq := 5
P("SDH1", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 5), {x, d, h}})
P("SDH2", {|| d := CToD("01/01/24"), h := "22:00", x := SomaDiaHor(@d, @h, 5), {x, d, h}})
P("SDH3", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 1.5), {x, d, h}})
P("SDH4", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 50), {x, d, h}})
P("SDH5", {|| d := CToD("01/01/24"), h := "10:00:30", x := SomaDiaHor(@d, @h, 5), {x, d, h}})
P("SDH6", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, -5), {x, d, h}})
P("SDH7", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, "05:30"), {x, d, h}})
P("SDH8", {|| d := CToD("01/01/24"), h := "1000", x := SomaDiaHor(@d, @h, 5), {x, d, h}})
P("SDH9", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 14), {x, d, h}})
P("SDH10", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 0.25), {x, d, h}})
P("SDH11", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h), {x, d, h}})
P("SDH12", {|| d := CToD("01/01/24"), h := "23:59", x := SomaDiaHor(@d, @h, 0.01), {x, d, h}})
P("SDH13", {|| d := CToD("01/01/24"), h := "10:00", x := SomaDiaHor(@d, @h, 1.99), {x, d, h}})
P("HO1", {|| Hora()})
P("HO2", {|| Hora(10.5)})
P("HO3", {|| Hora("10:30")})
P("HO4", {|| Hora(Time())})
P("HO5", {|| {Hora(0), Hora(1), Hora(25), Hora(1.75), Hora(-1), Hora(10.999)}})
P("HO6", {|| Hora(.T.)})
P("CST", {|| CloseSPFTxt()})
P("CST2", {|| CloseSPFTxt(1)})
P("GST", {|| GetSPFTxt()})
P("GST2", {|| GetSPFTxt("SIGAADV")})
P("GST3", {|| GetSPFTxt(1)})
P("GAT", {|| MemoWrite("\xb1g.txt", "linha1"+Chr(13)+Chr(10)+"linha2"), GetAllTxtFile("\xb1g.txt")})
P("GAT2", {|| GetAllTxtFile("\naoexiste_xb1.txt")})
P("GAT3", {|| GetAllTxtFile()})
P("GAT4", {|| MemoWrite("\xb1g.txt", "a"+Chr(10)+"b"+Chr(13)+Chr(10)+Chr(13)+Chr(10)+"c"), GetAllTxtFile("\xb1g.txt")})
P("RDB", {|| RDbLine()})
P("RDB2", {|| RDbLine(Nil, {{"a",1},{"b",2}}, {"A","B"}, {"@!","@E 99"})})
P("F2P", {|| File2Printer("\xb1g.txt", "PDF")})
P("F2P2", {|| File2Printer()})
P("F2P3", {|| File2Printer("\naoexiste_xb1.txt", "PDF")})
P("ES", {|| ErrorSys()})
P("EIC", {|| ExecInClient(1)})
P("EIC2", {|| ExecInClient()})
P("FAI", {|| FWAdapterInfo()})
P("FAI2", {|| FWAdapterInfo("MATA010")})
P("FAI3", {|| FWAdapterInfo("MATA010", "CUSTOMER")})
P("FAC", {|| FWAllCompany()})
P("FAC2", {|| FWAllCompany("99")})
P("FAC3", {|| FWAllCompany("XX")})
P("FAU", {|| FWAllUnitBusiness()})
P("FAU2", {|| FWAllUnitBusiness("99")})
P("FAU3", {|| FWAllUnitBusiness("99", "01")})
P("GEH", {|| GetEnvHost()})
P("GSC", {|| GetSysColor()})
P("GSC2", {|| {GetSysColor(0),GetSysColor(1),GetSysColor(5),GetSysColor(15),GetSysColor(30)}})
P("IL", {|| {IsLogix(), IsProtheus(), IsTotvs()}})
`, `
>>SDH1 = {.T.,D20240101,C'15:00'}
>>SDH2 = {.T.,D20240102,C'03:00'}
>>SDH3 = {.T.,D20240101,C'11:30'}
>>SDH4 = {.T.,D20240103,C'12:00'}
>>SDH5 = {.T.,D20240101,C'15:00'}
>>SDH6 = {.T.,D20240101,C'05:00'}
>>SDH7 ERRO type mismatch on += /33
>>SDH8 = {.T.,D20240101,C'15:00'}
>>SDH9 = {.T.,D20240102,C'00:00'}
>>SDH10 = {.T.,D20240101,C'10:15'}
>>SDH11 ERRO type mismatch on += /33
>>SDH12 = {.T.,D20240101,C'23:60'}
>>SDH13 = {.T.,D20240101,C'11:59'}
>>HO1 = N1
>>HO2 = N1
>>HO3 = N1
>>HO4 = N1
>>HO5 = {N1,N1,N1,N1,N1,N1}
>>HO6 = N1
>>CST = U
>>CST2 = U
>>GST ERRO argument #0 error, expected C->U,  function fopen/1
>>GST2 ERRO Probs On GetSPFTxt In File SIGAADV/56
>>GST3 ERRO argument #0 error, expected C->N,  function fopen/1
>>GAT ERRO argument #0 error, expected N->C,  function fread/1
>>GAT2 ERRO argument #0 error, expected N->C,  function fread/1
>>GAT3 ERRO argument #0 error, expected N->U,  function fread/1
>>GAT4 ERRO argument #0 error, expected N->C,  function fread/1
>>RDB ERRO argument error in function Len()/1
>>RDB2 ERRO variable is not an object /57
>>F2P = N1
>>F2P2 ERRO argument #0 error, expected C->U,  function file2Printer/1
>>F2P3 = N1
>>ES = U
>>EIC = {}
>>EIC2 ERRO argument #0 error, expected N->U,  function ExecInClient/1
>>FAI ERRO argumento #0 , parâmetro cRotina erro, previsto C->U/56
>>FAI2 ERRO argumento #1 , parâmetro cModel erro, previsto C->U/56
>>FAI3 = {}
>>FAC = {}
>>FAC2 = {}
>>FAC3 = {}
>>FAU = {}
>>FAU2 = {}
>>FAU3 = {}
>>GEH = C''
>>GSC = U
>>GSC2 = {U,U,U,U,U}
>>IL = {.F.,.T.,.F.}
`)
	})
	t.Run("H1", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("FTD", {|| FTPDirectory("*.csv")})
P("FTD2", {|| FTPDirectory()})
P("FTE", {|| FTPErase("x.csv")})
P("FTE2", {|| FTPErase()})
P("FTS", {|| FTPSetType(1)})
P("FTS2", {|| FTPSetType()})
P("FTS3", {|| FTPSetType(0)})
P("HCA", {|| HttpCache("no-cache")})
P("HCA2", {|| HttpCache()})
P("HCD", {|| HttpCTDisp("attachment; filename=x.txt")})
P("HCD2", {|| HttpCTDisp()})
P("HCL", {|| HttpCTLen(10)})
P("HCL2", {|| HttpCTLen()})
P("HCT", {|| HttpCTType("text/plain")})
P("HCT2", {|| HttpCTType()})
P("HGH", {|| HttpGetHeader()})
P("HGH2", {|| HttpGetHeader("Content-Type")})
P("HIA", {|| HttpIsAPW()})
P("HOC", {|| HttpOtherContent()})
P("HRD", {|| HttpRCTDisp()})
P("HRL", {|| HttpRCTLen()})
P("HRT", {|| HttpRCTType()})
P("HSE", {|| HttpSend("abc")})
P("HSE2", {|| HttpSend()})
P("HSP", {|| HttpSetPart(.T.)})
P("HSP2", {|| HttpSetPart()})
`, `
>>FTD = .F.
>>FTD2 = .F.
>>FTE = .F.
>>FTE2 = .F.
>>FTS ERRO variable is not an object /57
>>FTS2 ERRO variable is not an object /57
>>FTS3 ERRO variable is not an object /57
>>HCA = C''
>>HCA2 ERRO argument #0 error, expected C->U,  function HttpCache/1
>>HCD = C''
>>HCD2 = C''
>>HCL = N0
>>HCL2 = N0
>>HCT = C''
>>HCT2 = C''
>>HGH = U
>>HGH2 = U
>>HIA = .F.
>>HOC = C''
>>HRD = C''
>>HRL = N0
>>HRT = C''
>>HSE = C'abc'
>>HSE2 ERRO argument #0 error, expected C->U,  function HttpSend/1
>>HSP = U
>>HSP2 ERRO argument #0 error, expected L->U,  function HttpSetPart/1
`)
	})
	t.Run("H2", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("MQC2", {|| MQConnect()})
`, `
>>MQC2 ERRO argument #0 error, expected C->U,  function mqconnect/1
`)
	})
	t.Run("HX11", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("XSF", {|| oX := XmlParser("<a><b>1</b></a>", "_", @cErr, @cWarn), x := XmlSaveFile(oX, "\xh1.xml", .T.), {x, MemoRead("\xh1.xml")}})
P("XSF2", {|| oX := XmlParser("<a><b>1</b></a>", "_", @cErr, @cWarn), x := XmlSaveFile(oX, "\xh2.xml"), {x, MemoRead("\xh2.xml")}})
P("XSF3", {|| XmlSaveFile()})
P("FEA", {|| o := FWEAI():New(), o:ClassName()})
P("FHE", {|| FWHasEAI("MATA120",.T.,,.T.)})
P("FHE2", {|| FWHasEAI("MATA120")})
P("FHE3", {|| FWHasEAI()})
P("FWC", {|| FWWFColleagueId("000000")})
P("FWC2", {|| FWWFColleagueId()})
P("FWU", {|| FWWFUserId("000000")})
P("FWU2", {|| FWWFUserId()})
`, `
>>XSF = {.T.,X'3c613e0d0a3c623e0d0a310d0a3c2f623e0d0a3c2f613e0d0a'}
>>XSF2 = {.T.,C'<a><b>1</b></a>'}
>>XSF3 ERRO argument #0 error, expected C->U,  function fcreate/1
>>FEA = C'FWEAI'
>>FHE = .F.
>>FHE2 = .F.
>>FHE3 = .F.
>>FWC = C''
>>FWC2 ERRO argumento #0 , parâmetro cUserId erro, previsto C->U/56
>>FWU ERRO argumento #0 , parâmetro nInstanceId erro, previsto N->C/56
>>FWU2 ERRO argumento #0 , parâmetro nInstanceId erro, previsto N->U/56
`)
	})
	t.Run("HX21", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("FWU3", {|| FWWFUserId("x")})
P("WET", {|| WFExecTask("ZZXP")})
P("WET2", {|| WFExecTask()})
P("WOS", {|| WFOnStart()})
P("WSC", {|| WFScheduler()})
P("GFP", {|| GFlushPrn()})
`, `
>>FWU3 ERRO argumento #0 , parâmetro nInstanceId erro, previsto N->C/56
>>WET = U
>>WET2 = U
>>WOS = .F.
>>WSC = U
>>GFP ERRO variable does not exist MV_LJPORIM/14
`)
	})
	t.Run("HX22", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("IP2b", {|| IsPrinter2("LPT1",, 2)})
`, `
>>IP2b = .F.
`)
	})
	t.Run("HX23", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("MSM", {|| MSCBSayMemo(10,10,10,2,"texto","N","0","10",.F.,"L")})
`, `
>>MSM ERRO variable is not an object /57
`)
	})
	t.Run("HX31", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("MSM2", {|| MSCBSayMemo()})
P("PPR", {|| PreparePrint(.F., "EPSON.DRV", .F., "LPT1",, 1)})
P("PPR2", {|| PreparePrint()})
P("PRD", {|| PrinterDisk(.F.)})
P("PRD2", {|| PrinterDisk(.T.)})
P("PRD3", {|| PrinterDisk()})
P("PRW", {|| PrinterWin(.F.)})
P("PRW2", {|| PrinterWin()})
P("PIW", {|| PrintInWin("\x.rel", .F.,, .F., 1, 1)})
P("PIW2", {|| PrintInWin()})
P("PFL", {|| PrnFlush()})
P("SRN", {|| SetRepName("SIGAADV")})
`, `
>>MSM2 ERRO variable is not an object /57
>>PPR = U
>>PPR2 ERRO argument #0 error, expected L->U,  function PreparePrint/1
>>PRD = U
>>PRD2 = U
>>PRD3 = U
>>PRW = U
>>PRW2 = U
>>PIW = .F.
>>PIW2 ERRO argument #0 error, expected C->U,  function SndToPrnWin/1
>>PFL = U
>>SRN = C'SIGAADV'
`)
	})
	t.Run("HX41", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, nC := 0, nR := 0, oX := Nil, cErr := "", cWarn := ""
P("SRN2", {|| SetRepName()})
P("SRN3", {|| {SetRepName("X"), SetRepName()}})
P("SVL", {|| SetVarNameLen(255)})
P("SVL2", {|| {SetVarNameLen(), SetVarNameLen(10), SetVarNameLen(), SetVarNameLen(0)}})
P("WFS", {|| WFStart()})
`, `
>>SRN2 ERRO Nome inválido para o repositório das imagens/56
>>SRN3 ERRO Nome inválido para o repositório das imagens/56
>>SVL = N10
>>SVL2 = {N255,N10,N10,N10}
>>WFS = .F.
`)
	})
	t.Run("T21", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, c := "", n := 0, nH := 0
P("PTSA", {|| PtSetAcento()})
P("SVL", {|| {SetVarNameLen(0), SetVarNameLen(), SetVarNameLen(-5), SetVarNameLen()}})
P("SRN", {|| {SetRepName("SIGAADV"), SetRepName("SIGAAPT"), SetRepName("sigaadv")}})
`, `
>>PTSA ERRO argument #0 error, expected L->U,  function PtsetAcento/1
>>SVL = {N10,N10,N10,N10}
>>SRN ERRO Nome inválido para o repositório das imagens/56
`)
	})
	t.Run("T31", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, c := "", n := 0, nH := 0
Private nSeq := 1
a := {}
For n := 0 To 255
  AAdd(a, X3Reserv(Chr(n)))
Next
P("GAT", {|| MemoWrite("\xt3g.txt", "linha1"+Chr(13)+Chr(10)+"linha2"), nH := FOpen("\xt3g.txt"), x := GetAllTxtFile(nH), FClose(nH), x})
P("GAT2", {|| MemoWrite("\xt3g.txt", "a"+Chr(10)+"b"+Chr(13)+Chr(10)+Chr(13)+Chr(10)+"c"), nH := FOpen("\xt3g.txt"), x := GetAllTxtFile(nH), FClose(nH), x})
P("GAT3", {|| GetAllTxtFile(-1)})
P("GAT4", {|| MemoWrite("\xt3g.txt", ""), nH := FOpen("\xt3g.txt"), x := GetAllTxtFile(nH), FClose(nH), x})
P("GAT5", {|| MemoWrite("\xt3g.txt", "a"+Chr(13)+Chr(10)), nH := FOpen("\xt3g.txt"), x := GetAllTxtFile(nH), FClose(nH), x})
P("GAT6", {|| MemoWrite("\xt3g.txt", Replicate("x", 2000)+Chr(13)+Chr(10)+"y"), nH := FOpen("\xt3g.txt"), x := GetAllTxtFile(nH), FClose(nH), {Len(x), Len(x[1])}})
P("RDB", {|| o := XT3O():New(), RDbLine(o, {{"a",1},{"b",2}}, {"A","B"}, {"@!","@E 99"})})
P("RDB2", {|| o := XT3O():New(), o:nAt := 2, RDbLine(o, {{"a",1},{"b",2}}, {"A","B"}, {"@!","@E 99.9"})})
P("RDB3", {|| o := XT3O():New(), o:nAt := 5, RDbLine(o, {{"a",1},{"b",2}}, {"A","B"}, {"@!","@E 99"})})
P("RDB4", {|| o := XT3O():New(), RDbLine(o, {{"a",1,.T.}}, {"A","B","C"})})
P("RDB5", {|| o := XT3O():New(), RDbLine(o, {{"a",1}}, {"A","B"}, {"",""})})
P("GSF", {|| MemoWrite("\xt3.spf", "abc"), GetSPFTxt("\xt3.spf")})
P("GSF2", {|| GetSPFTxt("\xt3.spf", 1)})
P("PSAT", {|| PtSetAcento(.T.)})
P("PSAF", {|| PtSetAcento(.F.)})
`, `
>>GAT = {X'6c696e6861310d0a6c696e686132'}
>>GAT2 = {X'610a620d0a0d0a63'}
>>GAT3 = {}
>>GAT4 = {}
>>GAT5 = {X'610d0a'}
>>GAT6 = {N1,N2003}
>>RDB = {C'a',C' 1'}
>>RDB2 = {C'b',C' 2,0'}
>>RDB3 ERRO array out of bounds ( 5 of 2 ) /2
>>RDB4 = {C'a',N1,.T.}
>>RDB5 = {C'a',C'1'}
>>GSF = .T.
>>GSF2 = .F.
>>PSAT = U
>>PSAF = U
`, l10e3XT3O)
	})
	t.Run("T52", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, n := 0
P("XNN", {|| o := XmlParser("<a><b>1</b></a>", "_", @c, @c), XmlNewNode(o:_A, "_C", "c", "NOD"), {ValType(o:_A:_C), XmlChildCount(o:_A)}})
P("XNN2", {|| XmlNewNode()})
`, `
>>XNN = {C'O',N2}
>>XNN2 ERRO argument #1 error, expected C->U,  function XmlNewNode/1
`)
	})
	t.Run("T61", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, n := 0, b := Nil, d := Nil, e := Nil
P("XNB", {|| o := XmlParser("<a><b>1</b></a>", "_", @c, @c), XmlNewNode(o:_A, "_V", "v", "ATT"), {o:_A:_V:REALNAME, o:_A:_V:TEXT, o:_A:_V:TYPE, XmlChildCount(o:_A)}})
P("XNC", {|| o := XmlParser("<a><b>1</b></a>", "_", @c, @c), XmlNewNode(o:_A, "_C", "c", "NOD"), o:_A:_C:TEXT := "z", XmlSaveFile(o, "\xt3n.xml"), MemoRead("\xt3n.xml")})
P("XND", {|| o := XmlParser("<a><b>1</b></a>", "_", @c, @c), XmlNewNode(o:_A, "_B", "b", "NOD"), {ValType(o:_A:_B), XmlChildCount(o:_A)}})
P("XNE", {|| o := XmlParser("<a><b>1</b></a>", "_", @c, @c), XmlNewNode(o:_A, "_C", "c", "XYZ"), {ValType(XmlChildEx(o:_A, "_C"))}})
`, `
>>XNB = {C'_V',C'',C'ATT',N2}
>>XNC = C'<a><b>1</b><_C>z</_C></a>'
>>XND = {C'O',N1}
>>XNE = {C'O'}
`)
	})
	t.Run("T71", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, o2 := Nil, o3 := Nil, oM := Nil, oS := Nil
P("TB1", {|| o := TBIXMLNode():New("tag", "valor"), o:cXMLString()})
P("TB2", {|| o := TBIXMLNode():New("tag", "valor"), o:cXMLString(.T.)})
P("TB3", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), o:oAddChild(TBIXMLNode():New("f2", 5)), o:cXMLString()})
P("TB4", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), o:oAddChild(TBIXMLNode():New("f2", 5)), {o:nChildCount(), o:oChildByPos(2):cTagName(), o:oChildByName("f1"):cGetValue(), o:oChildByPos(2):nGetValue()}})
P("TB5", {|| o := TBIXMLNode():New("t", 1.5), {o:cGetValue(), o:nGetValue(), o:cTagName()}})
P("TB6", {|| o := TBIXMLNode():New("t", .T.), {o:cGetValue(), o:lGetValue()}})
P("TB8", {|| o := TBIXMLNode():New("t", "a<b&c"), o:cXMLString()})
P("TB9", {|| o := TBIXMLNode():New("t"), o:cXMLString()})
P("TB10", {|| o := TBIXMLNode():New("t", ""), {o:cXMLString(), o:cXMLString(,,.T.)}})
P("TB11", {|| o := TBIXMLNode():New("t", "v", TBIXMLAttrib():New()), o:cXMLString()})
P("TB12", {|| oA := TBIXMLAttrib():New(), oA:lSet("id", "1"), oA:lSet("n", "x"), o := TBIXMLNode():New("t", "v", oA), o:cXMLString()})
P("TB13", {|| o := TBIXMLNode():New("pai"), o2 := o:oAddChild(TBIXMLNode():New("f1", "a")), {ValType(o2), o2:cTagName(), o:oRemoveChild(o2), o:nChildCount()}})
P("TB14", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), o:ClearAllNodes(), {o:nChildCount(), o:cXMLString()}})
P("TB15", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), {ValType(o:oChildByName("zz")), ValType(o:oChildByPos(9))}})
P("TB16", {|| o := TBIXMLNode():New("pai"), o2 := TBIXMLNode():New("f1"), o2:oAddChild(TBIXMLNode():New("n", "1")), o:oAddChild(o2), o:cXMLString(.T., "UTF-8")})
P("TB17", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), ValType(o:oGetXMLObject())})
P("TB18", {|| o := TBIXMLNode():New("pai"), o:NewXMLNode("f9", "q"), o:cXMLString()})
P("TB19", {|| o := TBIXMLNode():New(), o:cXMLString()})
P("TB21", {|| o := TBIXMLNode():New("pai"), o:oAddChild(TBIXMLNode():New("f1", "a")), o:oAddChild(TBIXMLNode():New("f1", "b")), {o:nChildCount(), o:oChildByName("f1"):cGetValue()}})
P("TBA", {|| oA := TBIXMLAttrib():New(), oA:lSet("id", "1"), {oA:cGet("id"), ValType(oA:cGet("zz"))}})
`, `
>>TB1 = X'0d0a3c7461673e76616c6f723c2f7461673e'
>>TB2 = X'3c3f786d6c2076657273696f6e3d22312e30223f3e0d0a3c7461673e76616c6f723c2f7461673e'
>>TB3 = X'0d0a3c7061693e0d0a3c66313e613c2f66313e0d0a3c66323e353c2f66323e0d0a3c2f7061693e'
>>TB4 = {N2,C'f2',C'a',N5}
>>TB5 = {C'1.5',N1.5,C't'}
>>TB6 = {C'T',.T.}
>>TB8 = X'0d0a3c743e61266c743b6226616d703b633c2f743e'
>>TB9 = X'0d0a3c743e3c2f743e'
>>TB10 = {X'0d0a3c743e3c2f743e',X'0d0a3c743e3c2f743e'}
>>TB11 = X'0d0a3c743e763c2f743e'
>>TB12 = X'0d0a3c742069643d223122206e3d2278223e763c2f743e'
>>TB13 = {C'O',C'f1',O,N0}
>>TB14 ERRO argument error in function Len()/1
>>TB15 = {C'U',C'U'}
>>TB16 = X'3c3f786d6c2076657273696f6e3d22312e302220656e636f64696e673d225554462d3822203f3e0d0a3c7061693e0d0a3c66313e0d0a3c6e3e313c2f6e3e0d0a3c2f66313e0d0a3c2f7061693e'
>>TB17 = C'O'
>>TB18 = X'0d0a3c66393e713c2f66393e'
>>TB19 ERRO type mismatch on += /33
>>TB21 = {N2,C'a'}
>>TBA ERRO Cannot find method TBIXMLATTRIB:CGET/13
`)
	})
	t.Run("SemRemote", func(t *testing.T) {
		l10e3Confere(t, `P("SWS", {|| SIGAWSSTART()})
P("PW", {|| PlayWave("x.wav")})
`, `
>>SWS = .T.
>>PW ERRO Function PlayWave() isn't available for this AP Remote version./0
`)
	})
}
