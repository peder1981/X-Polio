// Area de trabalho: append, edicao, navegacao, DbSeek, filtro, exclusao.
User Function T()
    Local i, cS := ""
    If !XpConecta()
        Return
    EndIf
    DbUseArea(.T., "TOPCONN", "ZB1", "ZB1", .T., .F.)
    For i := 1 To 3
        RecLock("ZB1", .T.)
        ZB1->ZB1_FILIAL := "  "
        ZB1->ZB1_COD := StrZero(i, 6)
        ZB1->ZB1_NOME := "Item " + cValToChar(i)
        ZB1->ZB1_VAL := i * 1.5
        MsUnlock()
    Next
    ConOut("reccount=" + cValToChar(RecCount()))
    DbSetOrder(1)
    DbGoTop()
    While !Eof()
        cS += AllTrim(ZB1->ZB1_COD) + ":" + AllTrim(ZB1->ZB1_NOME) + ":" + cValToChar(ZB1->ZB1_VAL) + ";"
        DbSkip()
    EndDo
    ConOut(cS)
    ConOut("seek=" + cValToChar(DbSeek("  000002")) + "|" + AllTrim(ZB1->ZB1_NOME) + "|" + cValToChar(RecNo()))
    RecLock("ZB1", .F.)
    ZB1->ZB1_NOME := "Editado"
    ZB1->ZB1_VAL := 99.25
    MsUnlock()
    ConOut("seek2=" + cValToChar(DbSeek("  999999")) + "|" + cValToChar(Eof()))
    DbSeek("  000002")
    ConOut("lido=" + AllTrim(ZB1->ZB1_NOME) + "|" + cValToChar(ZB1->ZB1_VAL))
    DbSetFilter({|| ZB1->ZB1_VAL > 2}, "ZB1_VAL > 2")
    DbGoTop()
    cS := ""
    While !Eof()
        cS += AllTrim(ZB1->ZB1_COD) + ","
        DbSkip()
    EndDo
    ConOut("filtro=" + cS)
    DbClearFilter()
    DbSeek("  000001")
    RecLock("ZB1", .F.)
    DbDelete()
    MsUnlock()
    ConOut("deleted=" + cValToChar(Deleted()))
    DbCloseArea()
    ConOut("sql=" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZB1 WHERE D_E_L_E_T_ = ' '")[1]:N) + "|" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZB1 WHERE D_E_L_E_T_ = '*'")[1]:N))
    ConOut("nome=" + AllTrim(TCSqlQuery("SELECT ZB1_NOME FROM ZB1 WHERE ZB1_COD = '000002'")[1]:ZB1_NOME))
Return
