package vm

import "testing"

// ALIAS->CAMPO lê/grava na área do alias sem trocar a área corrente; nome
// de campo sem qualificação (e sem variável de mesmo nome) é o campo da
// área corrente; DbSetOrder+DbSeek seguem o SIX.
func TestAreasAliasCampoESeek(t *testing.T) {
	out := rodaComBanco(t, `
User Function Q()
    Local oErr
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('BB','1','B_COD')")
    TCSqlExec("CREATE TABLE AA (A_X TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("CREATE TABLE BB (B_COD TEXT, B_X TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO AA (A_X) VALUES ('a1'),('a2')")
    TCSqlExec("INSERT INTO BB (B_COD, B_X) VALUES ('2','b2'),('1','b1')")
    DbSelectArea("BB")
    DbSetOrder(1)
    DbSeek("1")
    DbSelectArea("AA")
    DbSkip()
    ConOut(A_X + "|" + BB->B_X + "|" + Alias() + "|" + A_X + "|" + AA->A_X)
    Try
        BB->B_X := "x"
    Catch oErr
        ConOut(oErr:Description)
    EndTry
    DbSelectArea("BB")
    RecLock("BB", .F.)
    BB->B_X := "novo"
    MsUnlock()
    DbSelectArea("AA")
    ConOut(BB->B_X + BB->B_COD)
Return
`)
	if out != "a2|b1|AA|a2|a2\nBB->B_X: gravação em área que não é a corrente (selecione BB antes do RecLock)\nnovo1" {
		t.Fatalf("saida:\n%s", out)
	}
}
