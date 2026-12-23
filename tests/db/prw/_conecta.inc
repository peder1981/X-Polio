
// Conexao com o banco de teste, como um programa real faz (DbConnection +
// DBSetDriver). Sem XP_DB_DRIVER fica no SQLite local do proprio X-Polio.
Static Function XpConecta()
    Local cDrv := GetEnv("XP_DB_DRIVER")
    Local oC
    If Empty(cDrv)
        Return .T.
    EndIf
    oC := DbConnection():New(cDrv, GetEnv("XP_DB_HOST"), Val(GetEnv("XP_DB_PORT")), GetEnv("XP_DB_SERVICE"), GetEnv("XP_DB_USER"), GetEnv("XP_DB_PASS"))
    If !oC:Connect()
        ConOut("falha de conexao: " + oC:GetError())
        Return .F.
    EndIf
    DBSetDriver("TOPCONN")
Return .T.
