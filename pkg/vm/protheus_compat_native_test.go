package vm

import "testing"

// Leva 1 de compatibilidade Protheus (funções mais usadas nos fontes reais).
func TestProtheusCompatLeva1(t *testing.T) {
	out := rodaComBanco(t, `
User Function Q()
    Local cA := ""
    Local aA := {}
    TCSqlExec("CREATE TABLE t (a TEXT, b INTEGER)")
    TCSqlExec("INSERT INTO t VALUES ('x', 1), ('y', 2)")
    cA := MPSysOpenQuery("SELECT a, b FROM t ORDER BY b")
    While !(cA)->(Eof())
        ConOut((cA)->A + cValToChar((cA)->B))
        (cA)->(DbSkip())
    EndDo
    (cA)->(DbCloseArea())
    ConOut(cValToChar(MPSysOpenQuery("SELECT a FROM t", "QQQ") == "QQQ"))
    QQQ->(DbCloseArea())
    ConOut(cValToChar(MPSysExecScalar("SELECT COUNT(*) AS N FROM t", "N")))
    ConOut(RetSqlTab("SB1") + "|" + RetSqlDel("SB1") + "|" + Left(RetSqlFil("ZZ1"), 16))
    ConOut(AllToChar(Nil) + AllToChar(12) + AllToChar(.T.) + AllToChar(5, "@E 99.99"))
    ConOut(Subs("abcdef", 2, 3) + Repl("-", 2) + cValToChar(FWIsInCallStack("U_Q")) + cValToChar(IsInCallStack("U_NAOHA")))
    MsgRun("m", "t", {|| aA := {1}})
    FWMsgRun(, {|oSay| AAdd(aA, 2)}, "t", "m")
    MsAguarde({|| AAdd(aA, 3)}, "t", "a")
    ConOut(cValToChar(Len(aA)))
Return
`)
	want := "x1\ny2\n.T.\n2\nSB1 SB1|SB1.D_E_L_E_T_ = ' ' |ZZ1.ZZ1_FILIAL =\n12.T. 5,00\nbcd--.T..F.\n[MSGRUN] m\n[MSGRUN] m\n[AGUARDE] a\n3"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
