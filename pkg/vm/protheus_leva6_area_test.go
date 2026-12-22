package vm

import "testing"

// Valores esperados medidos no Protheus real (empresa 99, filial 01) com
// sondas somente leitura. Ver docs/superpowers/plans/leva6/area.txt.

const leva6AreaTabelas = `
Static Function Area6()
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, A1_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_COD,A1_NOME) VALUES ('000001','ALFA'), ('000002','BETA'), ('000003','GAMA')")
    TCSqlExec("CREATE TABLE SX3 (X3_CAMPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_CAMPO) VALUES ('A1_COD'), ('A1_NOME')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SA1','1','A1_FILIAL+A1_COD'), ('SA1','2','A1_FILIAL+A1_NOME')")
Return
`

// RetOrder/RetOrdem: posição do índice pela chave no SIX; sem achar, 1.
func TestLeva6AreaRetOrder(t *testing.T) {
	out := rodaComBanco(t, leva6AreaTabelas+`
User Function T()
    Area6()
    ConOut(cValToChar(RetOrder("SA1","A1_FILIAL+A1_NOME")) + "|" + cValToChar(RetOrdem("SA1","A1_FILIAL+A1_COD")) + "|" + cValToChar(RetOrdem("SA1","ZZ_NAO")) + "|" + cValToChar(RetOrder("ZZZ","A1_COD")) + "|" + cValToChar(RetOrder("SA1")))
Return
`)
	if want := "2|1|1|1|1"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// ORDEM do SIX em letra (A = 10), CHAVE com espaços à direita (CHAR do
// Oracle) e índice deletado.
func TestLeva6AreaRetOrderLetraEDeletado(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SA1','A','A1_FILIAL+A1_LOJA   '), ('SA1','B','A1_FILIAL+A1_CGC')")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE,D_E_L_E_T_) VALUES ('SA1','3','A1_FILIAL+A1_EMAIL','*')")
    ConOut(cValToChar(RetOrder("SA1","A1_FILIAL+A1_LOJA")) + "|" + cValToChar(RetOrdem("SA1","A1_FILIAL+A1_CGC")) + "|" + cValToChar(RetOrdem("SA1","A1_FILIAL+A1_EMAIL")))
Return
`)
	if want := "10|11|1"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// TcInternal(89) = "CLOB_SUPPORTED"; opção sem valor medido = "".
// MpDicInDB() = .T.; __GetX31Error/__GetX31Trace sem atualização prévia.
func TestLeva6AreaTcInternalEEstadoX31(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(TcInternal(89) + "|" + TcInternal(9999) + "|" + cValToChar(MpDicInDB()))
    ConOut(cValToChar(__GetX31Error()) + "|" + __GetX31Trace() + "|" + cValToChar(__SetX31Mode()))
Return
`)
	if want := "CLOB_SUPPORTED||.T.\n.F.||.T."; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// SaveArea1: área corrente vai por último; alias inexistente é ignorado.
// RestArea1 restaura cada área e deixa a última como corrente.
func TestLeva6AreaSaveRestArea1(t *testing.T) {
	out := rodaComBanco(t, leva6AreaTabelas+`
User Function T()
    Local aA
    Area6()
    DbSelectArea("SA1")
    DbGoto(2)
    DbSelectArea("SX3")
    DbGoto(1)
    aA := SaveArea1({"SA1"})
    ConOut(cValToChar(Len(aA)) + "|" + aA[1][1] + "|" + aA[2][1] + "|" + cValToChar(aA[1][3]) + "|" + cValToChar(aA[2][3]))
    DbSelectArea("SA1")
    DbGoto(3)
    RestArea1(aA)
    ConOut(Alias() + "|" + cValToChar(Recno()))
    aA := SaveArea1({"ZZZ"})
    ConOut(cValToChar(Len(aA)) + "|" + aA[1][1])
    aA := SaveArea1()
    ConOut(cValToChar(Len(aA)))
Return
`)
	if want := "2|SA1|SX3|2|1\nSX3|1\n1|SX3\n1"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// ChkVazio(cAlias): .T. com tabela sem registros, .F. com registros;
// alias inexistente gera erro catchable "Alias does not exist".
func TestLeva6AreaChkVazio(t *testing.T) {
	out := rodaComBanco(t, leva6AreaTabelas+`
User Function T()
    Area6()
    TCSqlExec("DELETE FROM SX3")
    ConOut(cValToChar(ChkVazio("SX3")) + "|" + cValToChar(ChkVazio("SA1")))
    Try
        ChkVazio("ZZZ")
    Catch oErr
        ConOut(oErr:Description)
    EndTry
Return
`)
	if want := ".T.|.F.\nAlias does not exist ZZZ"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// DbClearInd: zera a ordem do índice corrente.
func TestLeva6AreaDbClearInd(t *testing.T) {
	out := rodaComBanco(t, leva6AreaTabelas+`
User Function T()
    Area6()
    DbSelectArea("SA1")
    DbClearInd()
    ConOut(cValToChar(IndexOrd()))
Return
`)
	if want := "0"; out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}
