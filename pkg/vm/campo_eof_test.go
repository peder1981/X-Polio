package vm

import "testing"

// Medido no Protheus: no EOF o campo devolve o branco do seu tipo (C com
// espaços no tamanho, N 0, D vazia, L .F.), não Nil; DbSeek(x, .F.) vence
// o SET SOFTSEEK ON.
func TestCampoNoEofEhBranco(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oT := FWTemporaryTable():New("XPE"), cA
    oT:SetFields({{"COD", "C", 3, 0}, {"VAL", "N", 5, 2}, {"DT", "D", 8, 0}, {"OK", "L", 1, 0}})
    oT:AddIndex("1", {"COD"})
    oT:Create()
    cA := oT:GetAlias()
    RecLock(cA, .T.)
    (cA)->COD := "100"
    (cA)->(MsUnlock())
    RecLock(cA, .T.)
    (cA)->COD := "300"
    (cA)->(MsUnlock())
    (cA)->(DbSetOrder(1))
    ConOut(cValToChar((cA)->(DbSeek("200"))) + cValToChar((cA)->(Eof())) + "[" + (cA)->COD + "]" + ValType((cA)->VAL) + cValToChar((cA)->VAL) + ValType((cA)->DT) + "[" + DToS((cA)->DT) + "]" + ValType((cA)->OK) + cValToChar((cA)->OK) + "[" + (cA)->(FieldGet(1)) + "]")
    SET SOFTSEEK ON
    ConOut(cValToChar((cA)->(DbSeek("200"))) + "[" + (cA)->COD + "]")
    ConOut(cValToChar((cA)->(DbSeek("200", .F.))) + cValToChar((cA)->(Eof())) + "[" + (cA)->COD + "]")
    SET SOFTSEEK OFF
    oT:Delete()
Return
`)
	want := ".F..T.[   ]N0D[        ]L.F.[   ]\n.F.[300]\n.F..T.[   ]"
	if out != want {
		t.Fatalf("saída %q, quero %q", out, want)
	}
}

// Medido: R_E_C_N_O_ e D_E_L_E_T_ não aparecem em FCount/FieldName/
// FieldPos/DbStruct da tabela; numa query, R_E_C_N_O_ selecionado aparece
// e D_E_L_E_T_ não.
func TestCamposDeControleOcultos(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oT := FWTemporaryTable():New("XPF"), cA, cQ := GetNextAlias()
    oT:SetFields({{"COD", "C", 3, 0}, {"VAL", "N", 5, 2}})
    oT:AddIndex("1", {"COD"})
    oT:Create()
    cA := oT:GetAlias()
    RecLock(cA, .T.)
    (cA)->COD := "100"
    (cA)->(MsUnlock())
    ConOut("F fcount=" + cValToChar((cA)->(FCount())) + " n1=" + (cA)->(FieldName(1)) + " pos=" + cValToChar((cA)->(FieldPos("COD"))) + " posrec=" + cValToChar((cA)->(FieldPos("R_E_C_N_O_"))) + " g1=[" + cValToChar((cA)->(FieldGet(1))) + "] st=" + cValToChar(Len((cA)->(DbStruct()))))
    (cA)->(DbSkip())
    ConOut("F eof=" + cValToChar((cA)->(Eof())) + " g1=[" + cValToChar((cA)->(FieldGet(1))) + "] g2=" + cValToChar((cA)->(FieldGet(2))))
    DbUseArea(.T., "TOPCONN", TCGenQry(,, "SELECT COD, R_E_C_N_O_, D_E_L_E_T_ FROM " + oT:GetRealName()), cQ, .F., .T.)
    ConOut("Q fcount=" + cValToChar((cQ)->(FCount())) + " n2=" + (cQ)->(FieldName(2)) + " posrec=" + cValToChar((cQ)->(FieldPos("R_E_C_N_O_"))) + " rec=" + cValToChar((cQ)->R_E_C_N_O_) + " st=" + cValToChar(Len((cQ)->(DbStruct()))))
    (cQ)->(DbCloseArea())
    oT:Delete()
Return
`)
	want := "F fcount=2 n1=COD pos=1 posrec=0 g1=[100] st=2\nF eof=.T. g1=[   ] g2=0\nQ fcount=2 n2=R_E_C_N_O_ posrec=2 rec=1 st=2"
	if out != want {
		t.Fatalf("saída\n%s\nquero\n%s", out, want)
	}
}
