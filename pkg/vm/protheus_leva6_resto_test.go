package vm

import (
	"strings"
	"testing"
)

func TestLeva6RestoStatementFixQuery(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oS := FWExecStatement():New("SELECT A FROM T WHERE X = ? AND Y = ? AND Z = ?")
    oS:SetString(1, "O'Brien")
    oS:SetNumeric(2, 12.50)
    oS:SetDate(3, SToD("20240131"))
    ConOut(oS:GetFixQuery())
    oS := FWExecStatement():New("SELECT A FROM T WHERE X = ? AND Y = ? AND Z = ?")
    oS:SetString(1, "a"+Chr(34)+"b\c%d;--")
    oS:SetNumeric(2, -3)
    oS:SetNumeric(3, 1234567.891)
    ConOut(oS:GetFixQuery())
    oS := FWPreparedStatement():New("SELECT A FROM T WHERE X IN (?) AND Y = ?")
    oS:SetIn(1, {"A","B'C","D"})
    oS:SetString(2, "")
    ConOut(oS:GetFixQuery())
    oS := FWExecStatement():New("SELECT '?' AS A FROM T WHERE X = ?")
    oS:SetString(1, "q")
    ConOut(oS:GetFixQuery())
Return
`)
	esperado := []string{
		"SELECT A FROM T WHERE X = 'O''Brien' AND Y = 12.5 AND Z = '20240131'",
		"SELECT A FROM T WHERE X = 'a\"b\\c%d;--' AND Y = -3 AND Z = 1234567.891",
		"SELECT A FROM T WHERE X IN ('A','B''C','D') AND Y = ' '",
		"SELECT '?' AS A FROM T WHERE X = 'q'",
	}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva6RestoStatementOpenAlias(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oS := FWExecStatement():New("SELECT 1 AS X, ? AS Y")
    Local cA := GetNextAlias()
    oS:SetString(1, "abc")
    oS:OpenAlias(cA)
    ConOut(cValToChar((cA)->X) + "|" + AllTrim((cA)->Y))
    (cA)->(DbCloseArea())
    oS := FWExecStatement():New("SELECT 7 AS X")
    ConOut(cValToChar(oS:ExecScalar("X")))
Return
`)
	if strings.TrimSpace(out) != "1|abc\n7" {
		t.Fatalf("saída: %q", out)
	}
}

func TestLeva6RestoNativas(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local b
    Private XP6V := 5
    ConOut(cValToChar(InTransaction()))
    Begin Transaction
        ConOut(cValToChar(InTransaction()))
    End Transaction
    b := MemVarBlock("XP6V")
    ConOut(cValToChar(Eval(b)))
    Eval(b, 9)
    ConOut(cValToChar(XP6V))
    ConOut(cValToChar(FT_FRecno()))
Return
`)
	if strings.TrimSpace(out) != ".F.\n.T.\n5\n9\n0" {
		t.Fatalf("saída: %q", out)
	}
}

func TestLeva6RestoZapPack(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_COD, D_E_L_E_T_) VALUES ('1',' '), ('2','*'), ('3',' ')")
    DbSelectArea("SA1")
    __DbPack()
    ConOut(cValToChar(TCSqlExec("DELETE FROM SA1 WHERE A1_COD = 'x'")))
    DbSelectArea("SA1")
    ConOut(cValToChar(RecCount()))
    __DbZap()
    DbSelectArea("SA1")
    ConOut(cValToChar(RecCount()))
Return
`)
	if got := strings.TrimSpace(out); got != ".T.\n2\n0" {
		t.Fatalf("saída: %q", got)
	}
}
