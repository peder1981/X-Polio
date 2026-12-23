package vm

import "testing"

// Valores medidos no Protheus (AppServer 7.00.210324P, base P12 do Docker).
func TestLeva7FuncoesMedidas(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aIM := {"R$", "r$", "R$ ", "M1", "TB", "CH", "1", "", "$"}
    Local cS := ""
    Local nI := 0
    Local aF := {}
    Local aStru := {{"ZC_COD", "C", 3, 0}, {"ZC_VAL", "N", 10, 2}, {"ZC_DT", "D", 8, 0}}
    For nI := 1 To Len(aIM)
        cS += cValToChar(IsMoney(aIM[nI]))
    Next
    ConOut(cS)
    ConOut(FWCutOff("a" + Chr(13) + Chr(10) + "b", .T.) + "|" + FWCutOff("a" + Chr(10) + "b" + Chr(9) + "c") + "|" + FWCutOff("  a  ") + "|" + cValToChar(Len(FWCutOff(Replicate("x", 300), .T.))))
    TCSqlExec("CREATE TABLE SM0 (M0_CODIGO TEXT, M0_CODFIL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SM0 (M0_CODIGO, M0_CODFIL) VALUES ('99','01'), ('99','02'), ('98','01'), ('99','03')")
    aF := GetFilRecnos("99", Space(2), "ZZ")
    ConOut(cValToChar(Len(aF)) + "|" + aF[1][1] + "/" + cValToChar(aF[1][2]) + "|" + aF[3][1] + "/" + cValToChar(aF[3][2]))
    aF := GetFilRecnos("99", "02", "02")
    ConOut(cValToChar(Len(aF)) + "|" + aF[1][1] + "/" + cValToChar(aF[1][2]))
    TCSqlExec("CREATE TABLE ZZC (ZC_COD TEXT, ZC_VAL REAL, ZC_DT TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZC (ZC_COD, ZC_VAL, ZC_DT) VALUES ('A', 1.5, '20261222'), ('B', 2, '20270101')")
    DbCreate("TRBZ", aStru, "TOPCONN")
    DbUseArea(.T., "TOPCONN", "TRBZ", "TRBZ", .F., .F.)
    ConOut(ValType(SQLToTrb("SELECT ZC_COD, ZC_VAL, ZC_DT FROM ZZC WHERE D_E_L_E_T_ = ' ' ORDER BY ZC_COD", aStru, "TRBZ")))
    SQLToTrb("SELECT ZC_COD, ZC_VAL, ZC_DT FROM ZZC WHERE D_E_L_E_T_ = ' ' ORDER BY ZC_COD", aStru, "TRBZ")
    TRBZ->(DbGoTop())
    ConOut(cValToChar(TRBZ->(RecCount())) + "|" + TRBZ->ZC_COD + "|" + cValToChar(TRBZ->ZC_VAL) + "|" + DToS(TRBZ->ZC_DT))
Return
`)
	want := ".T..T..T..F..F..F..F..F..F.\nab|abc|  a  |300\n3|01/1|03/4\n1|02/2\nU\n4|A|1.5|20261222"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}
