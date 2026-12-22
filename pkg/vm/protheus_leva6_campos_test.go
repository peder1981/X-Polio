package vm

import "testing"

// FieldGet/FieldPut/FieldName/Used pela posição do campo na área corrente
// (eram stubs que devolviam vazio).
func TestLeva6FieldGetPutNamePos(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut("antes " + cValToChar(Used()))
    TCSqlExec("CREATE TABLE ZZF (ZZ_COD TEXT, ZZ_VAL REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO ZZF VALUES ('X', 1, ' ', 1)")
    DbUseArea(.T., "TOPCONN", "ZZF", "ZZF", .T., .F.)
    ConOut("lido " + FieldGet(1) + "|" + cValToChar(FieldGet(2)) + "|" + FieldName(1) + "|" + FieldName(2) + "|" + cValToChar(Used()) + "|" + ValType(FieldGet(99)) + "|" + FieldName(99) + "|")
    RecLock("ZZF", .F.)
    FieldPut(1, "ABC")
    FieldPut(FieldPos("ZZ_VAL"), 12.5)
    MsUnlock()
    ConOut("gravado " + ZZF->ZZ_COD + "|" + cValToChar(ZZF->ZZ_VAL))
Return
`)
	want := "antes .F.\nlido X|1|ZZ_COD|ZZ_VAL|.T.|U||\ngravado ABC|12.5"
	if out != want {
		t.Fatalf("obtido %q\nesperado %q", out, want)
	}
}

// ALIAS->(&cCampo) := v compila para FieldPut(FieldPos(cCampo), v).
func TestLeva6AtribuicaoCampoMacro(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cCmp := "ZZ_COD"
    TCSqlExec("CREATE TABLE ZZF (ZZ_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO ZZF VALUES ('X', ' ', 1)")
    DbUseArea(.T., "TOPCONN", "ZZF", "ZZF", .T., .F.)
    RecLock("ZZF", .F.)
    ZZF->(&cCmp) := "MAC"
    MsUnlock()
    ConOut(ZZF->ZZ_COD)
Return
`)
	if out != "MAC" {
		t.Fatalf("obtido %q", out)
	}
}

// GetArea guarda {alias, ordem, recno} e RestArea volta à área, à ordem e
// ao registro salvos (antes guardava só o alias).
func TestLeva6GetAreaRestauraRegistro(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aA
    TCSqlExec("CREATE TABLE ZZF (ZZ_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO ZZF VALUES ('A', ' ', 1), ('B', ' ', 2), ('C', ' ', 3)")
    TCSqlExec("CREATE TABLE ZZG (ZZ_X TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO ZZG VALUES ('Q', ' ', 1)")
    DbUseArea(.T., "TOPCONN", "ZZF", "ZZF", .T., .F.)
    DbGoTo(2)
    aA := GetArea()
    DbGoTop()
    DbUseArea(.T., "TOPCONN", "ZZG", "ZZG", .T., .F.)
    RestArea(aA)
    ConOut(cValToChar(Len(aA)) + "|" + aA[1] + "|" + cValToChar(aA[3]) + "|" + Alias() + "|" + cValToChar(Recno()) + "|" + ZZF->ZZ_COD)
Return
`)
	if out != "3|ZZF|2|ZZF|2|B" {
		t.Fatalf("obtido %q", out)
	}
}
