// Transação: confirma, desfaz com DisarmTransaction e erro dentro dela.
User Function T()
    If !XpConecta()
        Return
    EndIf
    Begin Transaction
        TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000001', 'ok', 1, ' ', 1, 0)")
    End Transaction
    ConOut("commit=" + Cnt())
    Begin Transaction
        TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000002', 'desfeito', 2, ' ', 2, 0)")
        TCSqlExec("UPDATE ZB1 SET ZB1_NOME = 'mudou' WHERE ZB1_COD = '000001'")
        DisarmTransaction()
    End Transaction
    ConOut("rollback=" + Cnt() + "|" + Nome("000001"))
    Begin Transaction
        TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000003', 'a', 3, ' ', 3, 0)")
        // chave duplicada de R_E_C_N_O_: o banco recusa e a transação é desfeita
        If TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000004', 'dup', 4, ' ', 3, 0)") < 0
            DisarmTransaction()
        EndIf
    End Transaction
    ConOut("dup=" + Cnt() + "|" + cValToChar(InTransact()))
Return

Static Function Cnt()
Return cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZB1")[1]:N)

Static Function Nome(cCod)
Return AllTrim(TCSqlQuery("SELECT ZB1_NOME FROM ZB1 WHERE ZB1_COD = '" + cCod + "'")[1]:ZB1_NOME)
