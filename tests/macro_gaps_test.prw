// Fixture de regressão pros gaps encontrados na varredura de 2026-07-23 no
// corpus real (811R4 + 12.1.2510): BEGIN REPORT QUERY, macro-eval em
// runtime (&expr), composição de nome via ident&macro, e NamedParam fora de
// lista de argumentos. Ver CHANGELOG [Não lançado].
User Function MacroGapsTest()
    Local cProcesso := "1"
    Local cPeriodo := "2"
    Local cMyAlias := GetNextAlias()
    Local cIdx := "42"
    Local nVal := &cIdx
    Local cSuf := "A"
    Local nx
    Local aArr
    Local oSecFil

    ConOut("macro_eval=" + cValToChar(nVal))

    Private K2A
    K2A := 99
    nx := K2&cSuf
    ConOut("ident_macro=" + cValToChar(nx))

    // NamedParam fora de call args: elemento de array via `nome := valor`
    aArr := { 1, nx := 100, 3 }
    ConOut("named_param=" + cValToChar(nx))

    // A consulta do BEGIN REPORT QUERY roda de verdade: seção real e tabela.
    oSecFil := TRSection():New(TReport():New("MACROGAP", "Gaps"), "RFT")
    TCSqlExec("CREATE TABLE RFT (A VARCHAR(1), B VARCHAR(1), RFT_PROCES VARCHAR(1), RFT_PERIOD VARCHAR(1), D_E_L_E_T_ VARCHAR(1) DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    BEGIN REPORT QUERY oSecFil
        BeginSql alias cMyAlias
            SELECT A, B
            FROM %table:RFT% RFT
            WHERE RFT_PROCES = %exp:cProcesso% AND RFT_PERIOD = %exp:cPeriodo%
        EndSql
    END REPORT QUERY oSecFil PARAM cProcesso, cPeriodo
    ConOut("report_query=OK")
Return
