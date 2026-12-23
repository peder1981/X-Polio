// DbCreate: cria a tabela, grava, le e confere a estrutura.
User Function T()
    Local aEst := {{"CR_COD", "C", 6, 0}, {"CR_VAL", "N", 10, 2}, {"CR_QTD", "N", 5, 0}}
    Local aS, i, cS := ""
    If !XpConecta()
        Return
    EndIf
    DbCreate("ZBC", aEst, "TOPCONN")
    DbUseArea(.T., "TOPCONN", "ZBC", "ZBC", .T., .F.)
    RecLock("ZBC", .T.)
    ZBC->CR_COD := "X1"
    ZBC->CR_VAL := 12.5
    ZBC->CR_QTD := 7
    MsUnlock()
    ConOut("n=" + cValToChar(RecCount()) + "|" + AllTrim(ZBC->CR_COD) + "|" + cValToChar(ZBC->CR_VAL) + "|" + cValToChar(ZBC->CR_QTD))
    aS := DbStruct()
    For i := 1 To Len(aS)
        If aS[i][1] $ "CR_COD|CR_VAL|CR_QTD"
            cS += aS[i][1] + ":" + aS[i][2] + ";"
        EndIf
    Next
    ConOut(cS)
    DbCloseArea()
    TCSqlExec("DROP TABLE ZBC")
Return
