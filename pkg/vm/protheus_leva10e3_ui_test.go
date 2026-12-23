package vm

import "testing"

// SA1 com o cliente 000001 do ambiente medido, para VTExistCpo.
const l10e3SA1 = `
Static Function SA1E3()
    TCSqlExec("CREATE TABLE SA1 (A1_FILIAL TEXT, A1_COD TEXT, A1_LOJA TEXT, A1_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_FILIAL,A1_COD,A1_LOJA,A1_NOME) VALUES ('  ','000001','01','CLIENTE')")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SA1','1','A1_FILIAL+A1_COD+A1_LOJA')")
Return
`

func TestLeva10e3Interface(t *testing.T) {
	t.Run("I1", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, o := Nil, b := Nil, c := ""
Private aRotina := {}, cCadastro := "Teste", aHeader := {}, aCols := {}, n := 1, INCLUI := .T., ALTERA := .F.
P("ACM", {|| AddColMark()})
P("ACM2", {|| AddColMark(Nil, "WKMARCA")})
P("ACR", {|| AddCSSRule()})
P("ACR2", {|| x := Nil, AddCSSRule(@x)})
P("AOB", {|| AlignObject()})
P("AOB2", {|| AlignObject(Nil, {}, 1)})
P("APX", {|| ApExcel()})
P("APX2", {|| ApExcel("\x.xls")})
P("ABR", {|| ArrayBrowse()})
P("BG1", {|| BarGauge1Set(10)})
P("BG1b", {|| BarGauge1Set()})
P("BG2", {|| BarGauge2Set(10)})
P("BOF", {|| ButtonOff()})
P("BOF2", {|| ButtonOff({})})
`, `
>>ACM = U
>>ACM2 = U
>>ACR ERRO argument #0 error, expected C->U,  function AddCssRule/1
>>ACR2 ERRO argument #0 error, expected C->U,  function AddCssRule/1
>>AOB ERRO argument error in function Len()/1
>>AOB2 ERRO variable is not an object /57
>>APX ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>APX2 ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>ABR ERRO DBSeek - data type is not valid/33
>>BG1 ERRO variable is not an object /57
>>BG1b ERRO variable is not an object /57
>>BG2 ERRO variable is not an object /57
>>BOF = .T.
>>BOF2 ERRO argument #1 error, expected B->A,  function SetKey/1
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("I2", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, o := Nil, b := Nil, c := ""
Private aRotina := {}, cCadastro := "Teste", aHeader := {}, aCols := {}, n := 1, INCLUI := .T., ALTERA := .F.
P("CP1b", {|| ConPad1()})
P("CDA", {|| CSSDictAdd()})
`, `
>>CP1b ERRO argument #0 error, expected C->U,  function rtrim/1
>>CDA ERRO argument #0 error, expected C->U,  function CSSDictAdd/1
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("I3", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, o := Nil, b := Nil, c := ""
Private aRotina := {}, cCadastro := "Teste", aHeader := {}, aCols := {}, n := 1, INCLUI := .T., ALTERA := .F.
P("ENA", {|| EnchAuto("SA1", {{"A1_COD","000001",Nil}}, {|| .T.}, 3)})
P("ENA2", {|| EnchAuto()})
P("FAE", {|| FWAlertExitPage()})
P("FAE2", {|| FWAlertExitPage("msg")})
P("FCT", {|| FWCreateTransparent(.F.)})
P("FCT2", {|| FWCreateTransparent()})
P("FDT", {|| FWDestroyTransparent(Nil)})
P("FDT2", {|| FWDestroyTransparent()})
`, `
>>ENA = .T.
>>ENA2 ERRO type mismatch on + /33
>>FAE ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>FAE2 ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>FCT = U
>>FCT2 = U
>>FDT = U
>>FDT2 = U
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("I4", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, o := Nil, b := Nil, c := ""
Private aRotina := {}, cCadastro := "Teste", aHeader := {}, aCols := {}, n := 1, INCLUI := .T., ALTERA := .F.
P("FEM2", {|| FWExecModalView()})
P("GCK", {|| GdCheckKey({"A1_COD"}, 4)})
P("GCK2", {|| aHeader := {{"Cod","A1_COD","@!",6,0,"","","C","",""}}, aCols := {{"001",.F.},{"001",.F.}}, n := 2, GdCheckKey({"A1_COD"}, 4)})
P("GCK3", {|| aHeader := {{"Cod","A1_COD","@!",6,0,"","","C","",""}}, aCols := {{"001",.F.},{"002",.F.}}, n := 2, GdCheckKey({"A1_COD"}, 4)})
P("GCK4", {|| GdCheckKey()})
P("GSK", {|| GdSeek()})
P("GSK2", {|| GdSeek(Nil, "Pesq")})
P("GMB", {|| GetMBrowse()})
P("GMN", {|| GetMenuBmp()})
P("GOB", {|| GetObjBrow()})
P("LLB", {|| LineLstBox()})
P("LLB2", {|| LineLstBox(Nil, .T.)})
P("LBA", {|| ListBoxAll()})
P("MBA", {|| MBrowseAuto(3, {{"A1_COD","000001",Nil}}, "SA1")})
P("MBA2", {|| MBrowseAuto()})
P("MSB", {|| MessageBox("texto", "titulo", 0)})
P("MSB2", {|| MessageBox()})
P("MSC", {|| MSCalculator()})
P("MSF", {|| MsFilter("A1_COD = '1'")})
P("MSF2", {|| MsFilter()})
P("MRC", {|| MsgRetryCancel("msg")})
P("MRC2", {|| MsgRetryCancel()})
P("OFE", {|| OfficeEvents()})
P("PDL", {|| PosDlg()})
P("PDL2", {|| PosDlg(Nil)})
P("P2B", {|| Proc2BarGauge({|| x := 5}, "titulo")})
P("P2B2", {|| Proc2BarGauge()})
P("RCB", {|| ReCreateBrow("SA1", Nil)})
P("RCB2", {|| ReCreateBrow()})
P("RSI", {|| ResetInvert()})
P("RMC", {|| ResetMbrwCtrls()})
P("SOE", {|| SendOfficeEvent("9000", {"x"}, .F.)})
P("SOE2", {|| SendOfficeEvent()})
P("SBS", {|| __SetBmpStretch()})
P("SBS2", {|| __SetBmpStretch(.T.)})
P("SCA", {|| SetBrwChgAll()})
P("SCA2", {|| SetBrwChgAll(.T.)})
P("SSA", {|| SetBrwSeeAll()})
P("SSA2", {|| SetBrwSeeAll(.T.)})
P("SDF", {|| SetDefFont()})
P("SFC", {|| SetFlatControls(.T.)})
P("SFC2", {|| SetFlatControls()})
P("SID", {|| SetImgDict()})
P("SIV", {|| SetInvert()})
P("SKB", {|| SetKeyBlock({|| .T.})})
P("SKB2", {|| SetKeyBlock()})
P("SMT", {|| SetMBTopFilter("SA1", "")})
P("SMT2", {|| SetMBTopFilter()})
P("SOX", {|| SetOnExit()})
P("SOX2", {|| SetOnExit({|| .T.})})
P("SSD", {|| SetsDefaults()})
P("SHB", {|| ShowBitmap(Nil, "x.bmp", "")})
P("SHB2", {|| ShowBitmap()})
P("SNO", {|| SimNao("Confirma ?")})
P("SNO2", {|| SimNao()})
P("TBT", {|| TranslateBottom(.F., 28)})
P("TBT2", {|| {TranslateBottom(.T., 28), TranslateBottom(.F., 10), TranslateBottom(.T., 0), TranslateBottom()}})
`, `
>>FEM2 ERRO argumento #1 , parâmetro cPrograma erro, previsto C->U/56
>>GCK = .T.
>>GCK2 = .F.
>>GCK3 = .T.
>>GCK4 ERRO argument error in function Len()/1
>>GSK = U
>>GSK2 = U
>>GMB = U
>>GMN = C'PROJETOAP'
>>GOB = U
>>LLB ERRO variable is not an object /57
>>LLB2 ERRO variable is not an object /57
>>LBA ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>MBA = U
>>MBA2 = U
>>MSB = N0
>>MSB2 ERRO argument #2 error, expected N->U,  function MessageBox/1
>>MSC = U
>>MSF ERRO variable does not exist A1_COD/14
>>MSF2 = U
>>MRC = .F.
>>MRC2 = .F.
>>OFE ERRO invalid function name/12
>>PDL ERRO variable is not an object /57
>>PDL2 ERRO variable is not an object /57
>>P2B ERRO variable does not exist NTOTCALFUNC/14
>>P2B2 ERRO variable does not exist NTOTCALFUNC/14
>>RCB ERRO variable is not an object /57
>>RCB2 ERRO argument #0 error, expected C->U,  function substr/1
>>RSI = U
>>RMC = U
>>SOE = U
>>SOE2 = U
>>SBS = .F.
>>SBS2 = .F.
>>SCA = .F.
>>SCA2 = .F.
>>SSA = .T.
>>SSA2 = .F.
>>SDF = U
>>SFC = U
>>SFC2 ERRO argument #0 error, expected L->U,  function SetFlatControls/1
>>SID ERRO argument #0 error, expected C->U,  function SetImgDict/1
>>SIV = U
>>SKB = U
>>SKB2 = U
>>SMT = U
>>SMT2 ERRO type mismatch on AliasSelect (char expected on left side )/33
>>SOX = .F.
>>SOX2 = .F.
>>SSD = U
>>SHB = U
>>SHB2 = U
>>SNO ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>SNO2 ERRO JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30
>>TBT ERRO variable is not an object /57
>>TBT2 ERRO variable is not an object /57
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T41", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil
P("TNT", {|| TerNumTer()})
P("TIQ", {|| TerIsQuit()})
P("TES", {|| TerEsc()})
P("TCB", {|| TerCBuffer()})
P("TBP", {|| TerBeep(1)})
P("TIK", {|| TerInkey(1)})
P("TGR", {|| TerGetRead()})
P("TCL", {|| TerCls()})
P("TSY", {|| TerSay(1, 1, "x")})
P("TPB", {|| TerPBegin()})
P("TPR", {|| TerPrint("x")})
P("TPE", {|| TerPEnd()})
P("TMG", {|| TermGo()})
P("TMG2", {|| TermGo("", "", "", "", {})})
`, `
>>TNT = U
>>TIQ ERRO argument #0 error, expected N or F->U,  function strzero/1
>>TES = U
>>TCB = U
>>TBP = U
>>TIK = X'00'
>>TGR ERRO argument #0 error, expected N or F->U,  function strzero/1
>>TCL = .T.
>>TSY = .T.
>>TPB = U
>>TPR = .T.
>>TPE = U
>>TMG ERRO argument error in function Len()/1
>>TMG2 = U
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T42", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil
P("VNR", {|| VTNumRF()})
`, `
>>VNR = C''
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T43", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil
P("VEC2", {|| VTExistCpo("SA1", "000001", 1, "nao existe", .F.)})
`, `
>>VEC2 = .T.
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T44", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil
P("VPG", {|| VTPergunte("MTA010", .F.)})
`, `
>>VPG = .T.
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T52", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, c := "", o := Nil, n := 0
P("TIQ2", {|| TerIsQuit(1)})
P("TGR2", {|| c := "abc", TerGetRead(0, 5, @c, "XXX", {|| .T.}, {|| .T.})})
P("TSY2", {|| TerSay()})
P("TPR2", {|| TerPrint()})
P("TIK2", {|| TerInkey()})
P("TBP2", {|| TerBeep()})
P("TCL2", {|| TerCls(1)})
P("TNT2", {|| TerNumTer(1)})
P("VNR2", {|| VTNumRF(1)})
P("VPG2", {|| VTPergunte("ZZZZZZ", .F.)})
P("VPG3", {|| VTPergunte()})
P("VPG4", {|| VTPergunte("MTA010", .F.), {MV_PAR01, MV_PAR02}})
P("VEC3", {|| VTExistCpo("SA1", "000001")})
P("VEC4", {|| VTExistCpo()})
`, `
>>TIQ2 ERRO argument #0 error, expected C->N,  function upper/1
>>TGR2 ERRO argument #0 error, expected N or F->U,  function strzero/1
>>TSY2 = .T.
>>TPR2 = .T.
>>TIK2 = X'00'
>>TBP2 = U
>>TCL2 = .T.
>>TNT2 = U
>>VNR2 = C''
>>VPG2 = .T.
>>VPG3 = U
>>VPG4 = {N1,N2}
>>VEC3 = .T.
>>VEC4 ERRO type mismatch on AliasSelect (char expected on left side )/33
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T61", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, c := "", o := Nil, n := 0, b := Nil, d := Nil, e := Nil
P("TIQ3", {|| TerIsQuit("x")})
P("TES2", {|| TerEsc(1)})
P("TPB2", {|| TerPBegin(1, "x")})
`, `
>>TIQ3 ERRO argument #0 error, expected N or F->U,  function strzero/1
>>TES2 = U
>>TPB2 = U
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T82", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, c := "", o := Nil
Private aHeader := {}, aCols := {}, n := 1, nTotCalFunc := 0, INCLUI := .T., ALTERA := .F.
P("CP2", {|| ConPad1(, , , "ZZZ")})
`, `
>>CP2 = .F.
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T83", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, c := "", o := Nil
Private aHeader := {}, aCols := {}, n := 1, nTotCalFunc := 0, INCLUI := .T., ALTERA := .F.
P("FEM3", {|| FWExecModalView("Titulo", "ZZXPNAO", 4)})
P("ABR2", {|| ArrayBrowse({{"a"}}, {"A"})})
P("BOF3", {|| ButtonOff(Nil)})
P("SOX3", {|| SetOnExit(), SetOnExit({|| .T.}), SetOnExit()})
P("GSK3", {|| aHeader := {{"Cod","A1_COD","@!",6,0,"","","C","",""}}, aCols := {{"001",.F.},{"002",.F.}}, n := 1, {GdSeek(Nil, "Pesq"), n}})
P("ENA3", {|| EnchAuto("SA1", {{"A1_COD","000001",Nil}}, {|| .F.}, 3)})
P("ENA4", {|| EnchAuto("SA1", {{"A1_COD","000001",Nil}}, {|| .T.}, 3), Type("M->A1_COD")})
P("MSF3", {|| DbSelectArea("SX5"), MsFilter("X5_TABELA == '00'"), x := SX5->(DbFilter()), MsFilter(), {x, SX5->(DbFilter())}})
P("MSB3", {|| {MessageBox("t", "c", 4), MessageBox("t", "c", 1), MessageBox("t", "c", 5)}})
P("P2B3", {|| nTotCalFunc := 0, Proc2BarGauge({|| x := 5}, "titulo"), x})
P("GCK5", {|| aHeader := {{"Cod","A1_COD","@!",6,0,"","","C","",""}}, aCols := {{"001",.T.},{"001",.F.}}, n := 2, GdCheckKey({"A1_COD"}, 4)})
P("GCK6", {|| aHeader := {{"Cod","A1_COD","@!",6,0,"","","C","",""},{"Lj","A1_LOJA","@!",2,0,"","","C","",""}}, aCols := {{"001","01",.F.},{"001","02",.F.}}, n := 2, {GdCheckKey({"A1_COD"}, 4), GdCheckKey({"A1_COD","A1_LOJA"}, 4), GdCheckKey({"A1_COD"}, 3)}})
`, `
>>FEM3 = U
>>ABR2 ERRO DBSeek - data type is not valid/33
>>BOF3 = .T.
>>SOX3 = .F.
>>GSK3 = {U,N1}
>>ENA3 = .F.
>>ENA4 = C'U'
>>MSF3 = {C'X5_TABELA == '00'',C''}
>>MSB3 = {N0,N0,N0}
>>P2B3 ERRO variable does not exist NTOTCALREG/14
>>GCK5 = .T.
>>GCK6 = {.F.,.T.,.F.}
`, l10e3DicSrc, l10e3SA1)
	})
	t.Run("T91", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
DicE3()
SA1E3()
Local x := Nil, a := {}, c := "", o := Nil
Private aHeader := {}, aCols := {}, n := 1, nTotCalFunc := 0, nTotCalReg := 0, INCLUI := .T., ALTERA := .F.
P("P2B4", {|| Proc2BarGauge({|| x := 5}, "titulo"), x})
P("P2B5", {|| Proc2BarGauge({|| x := 6, 7}, "titulo")})
`, `
>>P2B4 ERRO variable does not exist NRECRCHAUX/14
>>P2B5 ERRO variable does not exist NRECRCHAUX/14
`, l10e3DicSrc, l10e3SA1)
	})
}
