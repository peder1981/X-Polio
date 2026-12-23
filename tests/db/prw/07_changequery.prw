// ChangeQuery: o T-SQL do fonte é traduzido para o banco conectado e executa.
User Function T()
    Local cQ, aR
    If !XpConecta()
        Return
    EndIf
    TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000001', 'abc', 1, ' ', 1, 0)")
    cQ := ChangeQuery("SELECT ISNULL(ZB1_NOME, 'x') AS A, LEN(RTRIM(ZB1_NOME)) AS L, SUBSTRING(ZB1_COD, 1, 3) AS S, ZB1_COD + '-' + ZB1_NOME AS C FROM ZB1 WITH (NOLOCK) WHERE ZB1_COD = '000001'")
    aR := TCSqlQuery(cQ)
    ConOut("A=" + AllTrim(aR[1]:A) + "|L=" + cValToChar(aR[1]:L) + "|S=" + aR[1]:S + "|C=" + AllTrim(aR[1]:C))
Return
