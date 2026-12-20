package vm

import "testing"

func TestFWFormStructFisicoESX3(t *testing.T) {
	out := rodaComBanco(t, `
User Function S()
    Local oSt, aF
    TCSqlExec("CREATE TABLE ZZ1 (ZZ1_FILIAL TEXT, ZZ1_COD TEXT, ZZ1_QTD NUMERIC, D_E_L_E_T_ TEXT, R_E_C_N_O_ INTEGER)")
    oSt := FWFormStruct(1, "ZZ1")
    aF := oSt:GetFields()
    ConOut(cValToChar(Len(aF)) + aF[3][1] + aF[3][2])
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('ZZ1','02','ZZ1_COD','C',6,0,'Codigo'), ('ZZ1','01','ZZ1_FILIAL','C',2,0,'Filial')")
    oSt := FWFormStruct(1, "ZZ1")
    aF := oSt:GetFields()
    ConOut(cValToChar(Len(aF)) + aF[1][1] + cValToChar(aF[2][3]) + aF[2][5])
    oSt:AddField("V", "V", "ZZ1_VIRT", "C", 5, 0)
    oSt:RemoveField("ZZ1_FILIAL")
    ConOut(cValToChar(oSt:HasField("zz1_virt")) + cValToChar(oSt:HasField("ZZ1_FILIAL")) + cValToChar(Len(oSt:GetFields())))
    oSt := FWFormStruct(2, "ZZ1", {|c| AllTrim(c) != "ZZ1_COD"})
    ConOut(cValToChar(Len(oSt:GetFields())))
Return
`)
	want := "3ZZ1_QTDN\n2ZZ1_FILIAL6Codigo\n.T..F.2\n1"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
