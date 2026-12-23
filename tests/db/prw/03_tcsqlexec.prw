// TCSqlExec: retorno, erro de SQL e efeito no banco.
User Function T()
    Local nRet
    If !XpConecta()
        Return
    EndIf
    nRet := TCSqlExec("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', '000001', 'a', 1, ' ', 1, 0)")
    ConOut("ins=" + cValToChar(nRet))
    nRet := TCSqlExec("UPDATE ZB1 SET ZB1_VAL = ZB1_VAL + 10 WHERE ZB1_COD = '000001'")
    ConOut("upd=" + cValToChar(nRet))
    ConOut("val=" + cValToChar(TCSqlQuery("SELECT ZB1_VAL AS V FROM ZB1 WHERE ZB1_COD = '000001'")[1]:V))
    nRet := TCSqlExec("UPDATE TABELA_QUE_NAO_EXISTE SET X = 1")
    ConOut("erro=" + cValToChar(nRet < 0) + "|" + cValToChar(Len(TCSqlError()) > 0))
    nRet := TCSqlExec("DELETE FROM ZB1 WHERE ZB1_COD = '000001'")
    ConOut("del=" + cValToChar(nRet) + "|" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZB1")[1]:N))
Return
