package vm

import "testing"

func TestLeva3dTabelaTemporaria(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oTmp, cReal, cS := "", aStru := {{"TR_COD", "C", 6, 0}, {"TR_VAL", "N", 10, 2}, {"TR_DT", "D", 8, 0}, {"TR_OK", "L", 1, 0}, {"TR_OBS", "M", 10, 0}}
    oTmp := FWTemporaryTable():New("TRB")
    oTmp:SetFields(aStru)
    oTmp:AddIndex("1", {"TR_COD"})
    oTmp:AddIndex("2", {"TR_DT", "TR_COD"})
    oTmp:Create()
    Grava("B", 3, "20260103", .T.)
    Grava("C", 1, "20260101", .F.)
    Grava("A", 2, "20260102", .T.)
    DbSelectArea("TRB")
    DbSetOrder(1)
    DbGoTop()
    While !Eof()
        cS += AllTrim(TRB->TR_COD)
        DbSkip()
    EndDo
    ConOut(cS + "|" + cValToChar(DbSeek("B")) + cValToChar(TRB->TR_VAL) + ValType(TRB->TR_DT) + ValType(TRB->TR_OK) + cValToChar(TRB->TR_OK) + "|" + oTmp:GetAlias())
    DbSetOrder(2)
    DbGoTop()
    cS := ""
    DbEval({|| cS += AllTrim(TR_COD)})
    cReal := oTmp:GetRealName()
    ConOut(cS + "|" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM " + cReal)[1]:N) + "|" + cValToChar(cReal <> "TRB"))
    DbSetFilter({|| TRB->TR_VAL > 1}, "TR_VAL > 1")
    DbGoTop()
    cS := ""
    While !Eof()
        cS += AllTrim(TRB->TR_COD)
        DbSkip()
    EndDo
    ConOut(cS + "|" + DbFilter())
    DbClearFilter()
    IndRegua("TRB", CriaTrab(Nil, .F.), "TR_COD", , "TR_OK")
    DbGoTop()
    cS := ""
    While !Eof()
        cS += AllTrim(TRB->TR_COD)
        DbSkip()
    EndDo
    ConOut(cS)
    oTmp:Delete()
    ConOut(cValToChar(TCSqlExec("SELECT 1 FROM " + cReal) < 0) + cValToChar(SrvDisplay()))
Return

Static Function Grava(cCod, nVal, cDt, lOk)
    RecLock("TRB", .T.)
    TRB->TR_COD := cCod
    TRB->TR_VAL := nVal
    TRB->TR_DT := SToD(cDt)
    TRB->TR_OK := lOk
    TRB->(MsUnlock())
Return
`)
	want := "ABC|.T.3DL.T.|TRB\nCAB|3|.T.\nAB|TR_VAL > 1\nAB\n.T..F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// CriaTrab(aEstrutura, .T.) cria a tabela de trabalho que o DbUseArea
// abre com outro alias; CriaTrab(Nil, .F.) só dá um nome novo.
func TestLeva3dCriaTrab(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local cArq := CriaTrab({{"XX_A", "C", 3, 0}}, .T.)
    DbUseArea(.T., , cArq, "TR2", .F., .F.)
    RecLock("TR2", .T.)
    TR2->XX_A := "abc"
    MsUnlock()
    DbGoTop()
    ConOut(TR2->XX_A + "|" + Alias() + "|" + cValToChar(CriaTrab(Nil, .F.) <> CriaTrab(Nil, .F.)))
Return
`)
	if want := "abc|TR2|.T."; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
}

// TCSqlExec devolve número (0 ok, negativo erro, como no Protheus) quando o
// fonte compara com número ou guarda em variável n*; lógico nos demais
// usos (fontes AdvPP: `If !TCSqlExec(...)`, variável l*).
func TestLeva3dTCSqlExecPeloUso(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local nRet := TCSqlExec("SELECT 1")
    Local lOk := TCSqlExec("SELECT 1")
    Local nErr
    nErr := TCSqlExec("SELECT * FROM NAO_EXISTE_X")
    ConOut(ValType(nRet) + cValToChar(nRet) + ValType(lOk) + cValToChar(nErr < 0))
    ConOut(cValToChar(TCSqlExec("SELECT * FROM NAO_EXISTE_X") < 0) + cValToChar(TCSqlExec("SELECT 1") >= 0))
    ConOut(cValToChar(!TCSqlExec("SELECT * FROM NAO_EXISTE_X")) + ValType(TCSqlExec("SELECT 1")))
Return
`)
	if want := "N0L.T.\n.T..T.\n.T.L"; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
}

// #pragma TCSQLEXEC NUMERIC força o retorno numérico no fonte inteiro.
func TestLeva3dTCSqlExecPragma(t *testing.T) {
	out := rodaComDlg(t, nil, `
#pragma TCSQLEXEC NUMERIC
User Function T()
    Local xRet := TCSqlExec("SELECT 1")
    ConOut(ValType(xRet) + ValType(TCSqlExec("SELECT 1")))
Return
`)
	if want := "NN"; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
}
