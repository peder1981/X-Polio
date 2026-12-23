// TCGenQry/MPSysOpenQuery: colunas na ordem do SELECT (nao a alfabetica) e
// area aberta sobre a consulta, com campo numerico, texto e data.
User Function T()
    Local aR, cAl
    If !XpConecta()
        Return
    EndIf
    TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000001', 'zeta', 7.5, ' ', 1, 0)")
    TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000002', 'alfa', 2.5, ' ', 2, 0)")
    aR := TCGenQry(,, "SELECT ZB1_VAL AS ZZ, ZB1_NOME AS AA, ZB1_COD AS MM FROM ZB1 ORDER BY ZB1_COD")
    ConOut("linhas=" + cValToChar(Len(aR)) + "|cols=" + cValToChar(Len(aR[1])))
    ConOut("l1=" + AllTrim(cValToChar(aR[1][1])) + "," + AllTrim(aR[1][2]) + "," + AllTrim(aR[1][3]))
    cAl := MPSysOpenQuery("SELECT ZB1_COD, ZB1_VAL * 2 AS DOBRO FROM ZB1 ORDER BY ZB1_VAL DESC")
    ConOut("area=" + AllTrim((cAl)->ZB1_COD) + "|" + cValToChar((cAl)->DOBRO))
    (cAl)->(DbSkip())
    ConOut("area2=" + AllTrim((cAl)->ZB1_COD) + "|" + cValToChar((cAl)->DOBRO))
    (cAl)->(DbSkip())
    ConOut("eof=" + cValToChar((cAl)->(Eof())))
    (cAl)->(DbCloseArea())
Return
