// FWTemporaryTable: criacao, indice, gravacao, navegacao e remocao.
User Function T()
    Local oTmp, cS := "", cReal
    If !XpConecta()
        Return
    EndIf
    oTmp := FWTemporaryTable():New("TRB")
    oTmp:SetFields({{"TR_COD", "C", 6, 0}, {"TR_VAL", "N", 10, 2}, {"TR_OBS", "M", 10, 0}})
    oTmp:AddIndex("1", {"TR_COD"})
    oTmp:Create()
    Grava("B", 3)
    Grava("C", 1.5)
    Grava("A", 2)
    DbSelectArea("TRB")
    DbSetOrder(1)
    DbGoTop()
    While !Eof()
        cS += AllTrim(TRB->TR_COD) + "=" + cValToChar(TRB->TR_VAL) + ";"
        DbSkip()
    EndDo
    ConOut(cS)
    ConOut("seek=" + cValToChar(DbSeek("B")) + "|" + cValToChar(TRB->TR_VAL))
    cReal := oTmp:GetRealName()
    ConOut("sql=" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM " + cReal)[1]:N) + "|" + cValToChar(cReal <> "TRB"))
    oTmp:Delete()
Return

Static Function Grava(cCod, nVal)
    DbSelectArea("TRB")
    RecLock("TRB", .T.)
    TRB->TR_COD := cCod
    TRB->TR_VAL := nVal
    MsUnlock()
Return
