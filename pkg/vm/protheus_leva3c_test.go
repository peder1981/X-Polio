package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GetMV/SuperGetMV/GetNewPar leem o SX6 (filial da sessão antes da
// compartilhada) e convertem pelo X6_TIPO; PutMV grava.
func TestLeva3cParametrosSX6(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oErr
    ConOut(SuperGetMV("MV_TXT", .F., "semSX6") + cValToChar(GetNewPar("MV_NUM", 3)))
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT)")
    TCSqlExec("INSERT INTO SX6 VALUES ('      ','MV_TXT    ','C','abc   '), ('      ','MV_NUM','N','12.5'), ('010101','MV_NUM','N','7'), ('      ','MV_LOG','L','.T.'), ('      ','MV_DAT','D','20260115')")
    ConOut(SuperGetMV("MV_TXT", .F., "x") + "|" + cValToChar(SuperGetMV("MV_NUM", .F., 0)) + "|" + cValToChar(GetMV("MV_LOG")) + "|" + DToS(GetNewPar("MV_DAT", CToD(""))) + "|" + SuperGetMV("MV_NAOHA", .F., "padrao") + "|" + cValToChar(GetMV("MV_NAOHA", .T.)) + cValToChar(GetMV("MV_TXT", .T.)))
    Try
        GetMV("MV_NAOHA")
    Catch oErr
        ConOut("erro:" + cValToChar("MV_NAOHA" $ oErr:Description))
    EndTry
    RpcSetEnv("010101")
    ConOut(cValToChar(SuperGetMV("MV_NUM", .F., 0)) + "|" + FWCodFil())
    ConOut(cValToChar(PutMV("MV_TXT", "novo")) + GetMV("MV_TXT") + cValToChar(PutMV("MV_NAOHA", 1)))
Return
`)
	want := "semSX63\nabc|12.5|.T.|20260115|padrao|.F..T.\nerro:.T.\n7|010101\n.T.novo.F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva3cDiversos(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "t.txt")
	if err := os.WriteFile(arq, []byte("a\r\nbb\nccc"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodaComDlg(t, nil, `
User Function T()
    Local cS := "", oProc, cDrv := "", cDir := "", cNom := "", cExt := ""
    Private cM := ""
    Processa({|lEnd| cS += "P" + cValToChar(lEnd)}, "Titulo", "Msg")
    RptStatus({|lEnd| cS += "R"}, "Titulo")
    oProc := MsNewProcess():New({|lEnd| Etapas(oProc)}, "Titulo", "Msg", .F.)
    oProc:Activate()
    ProcRegua(2)
    IncProc("um")
    SetRegua(2)
    IncRegua()
    ConOut(cS + cM + "|" + cValToChar(RGB(255, 0, 0)) + "|" + cValToChar(RGB(0, 0, 1)))
    ConOut(Capital("JOAO da silva") + "|" + MemoLine("aaa bbb ccc", 7, 2) + "|" + FWNoAccent("Ação é ótima"))
    ConOut(DToS(LastDay(SToD("20260215"))) + DToS(FirstDate(SToD("20260215"))) + DToS(DataValida(SToD("20261219"))) + DToS(DataValida(SToD("20261219"), .F.)) + DToS(DataValida(SToD("20261218"))))
    ConOut(cValToChar(FWIsAdmin()) + cValToChar(ThreadID() > 0) + cValToChar(!Empty(OrdBagExt())))
    SplitPath("C:\dir\sub\arq.txt", @cDrv, @cDir, @cNom, @cExt)
    ConOut(cDrv + "|" + cDir + "|" + cNom + "|" + cExt)
    SplitPath("/tmp/x/arq", @cDrv, @cDir, @cNom, @cExt)
    ConOut(cDrv + "|" + cDir + "|" + cNom + "|" + cExt)
    FT_FUse("`+arq+`")
    cS := cValToChar(FT_FLastRec()) + ":"
    While !FT_FEof()
        cS += FT_FReadLn() + ","
        FT_FSkip()
    EndDo
    FT_FGoTop()
    ConOut(cS + FT_FReadLn())
    FT_FUse()
    ConOut(cValToChar("aX" $ VarInfo("aX", {1, "b"}, , , .F.)))
Return

Static Function Etapas(oProc)
    oProc:SetRegua1(2)
    oProc:IncRegua1("a")
    oProc:SetRegua2(1)
    oProc:IncRegua2("b")
    cM += "M"
Return
`)
	want := "P.F.RM|255|65536\nJoao Da Silva|ccc    |Acao e otima\n2026022820260201202612212026121820261218\n.T..T..T.\nC:|\\dir\\sub\\|arq|.txt\n|/tmp/x/|arq|\n3:a,bb,ccc,a\n.T."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// CriaVar: valor vazio do tipo e tamanho do SX3; com lIniPad (padrão .T.)
// o X3_RELACAO.
func TestLeva3cCriaVar(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    TCSqlExec("CREATE TABLE SX3 (X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_RELACAO TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ_COD','C',6,0,''), ('ZZ_QTD','N',5,2,''), ('ZZ_DT','D',8,0,''), ('ZZ_INI','C',5,0,'""AB"" + ""C""'), ('ZZ_OK','L',1,0,'')")
    ConOut("[" + CriaVar("ZZ_COD") + "]" + cValToChar(CriaVar("ZZ_QTD")) + ValType(CriaVar("ZZ_DT")) + cValToChar(Empty(CriaVar("ZZ_DT"))) + "[" + CriaVar("ZZ_INI") + "][" + CriaVar("ZZ_INI", .F.) + "]" + cValToChar(CriaVar("ZZ_OK")))
Return
`)
	if want := "[      ]0D.T.[ABC  ][     ].F."; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
	if strings.Contains(out, "erro") {
		t.Fatal(out)
	}
}
