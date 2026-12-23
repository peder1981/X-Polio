// BeginSql/EndSql, TCQuery e MPSysOpenQuery com parametros e texto com aspas.
User Function T()
    Local cCod := "000002", nMin := 2, cS := ""
    Local cTxt := "O'Brien \ x"
    If !XpConecta()
        Return
    EndIf
    GravaLinha("000001", "um", 1)
    GravaLinha("000002", "dois", 2)
    GravaLinha("000003", cTxt, 3)
    BeginSql Alias "QRY"
        SELECT ZB1_COD, ZB1_NOME, ZB1_VAL FROM %table:ZB1% ZB1
        WHERE ZB1_FILIAL = %xFilial:ZB1% AND ZB1_VAL >= %Exp:nMin% AND %notDel%
        ORDER BY ZB1_COD
    EndSql
    While !QRY->(Eof())
        cS += AllTrim(QRY->ZB1_COD) + "=" + AllTrim(QRY->ZB1_NOME) + "/" + cValToChar(QRY->ZB1_VAL) + ";"
        QRY->(DbSkip())
    EndDo
    QRY->(DbCloseArea())
    ConOut(cS)
    BeginSql Alias "QRY"
        SELECT COUNT(*) AS N FROM %table:ZB1% WHERE ZB1_COD = %Exp:cCod% AND %notDel%
    EndSql
    ConOut("n=" + cValToChar(QRY->N))
    QRY->(DbCloseArea())
    BeginSql Alias "QRY"
        SELECT ZB1_COD FROM %table:ZB1% WHERE ZB1_NOME = %Exp:cTxt% AND %notDel%
    EndSql
    ConOut("aspas=" + AllTrim(QRY->ZB1_COD))
    QRY->(DbCloseArea())
    ConOut("conta=" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM " + RetSqlName("ZB1"))[1]:N))
Return

Static Function GravaLinha(cCod, cNome, nVal)
    Local oS := FWExecStatement():New("INSERT INTO ZB1 (ZB1_FILIAL, ZB1_COD, ZB1_NOME, ZB1_VAL, D_E_L_E_T_, R_E_C_N_O_, R_E_C_D_E_L_) VALUES ('  ', ?, ?, ?, ' ', ?, 0)")
    oS:SetString(1, cCod)
    oS:SetString(2, cNome)
    oS:SetNumeric(3, nVal)
    oS:SetNumeric(4, nVal)
    If TCSqlExec(oS:GetFixQuery()) < 0
        ConOut("ERRO " + TCSqlError())
    EndIf
Return
