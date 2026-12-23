package vm

import "testing"

// SX6 com as datas do ambiente medido e um segundo registro na tabela 00 do
// SX5, para FwLoadByAlias ler dois registros.
const l10e3DicSrcB = `
Static Function DicE3b()
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX6 (X6_FIL,X6_VAR,X6_TIPO,X6_CONTEUD) VALUES ('  ','MV_DATADE ','D','20010101'), ('  ','MV_DATAATE','D','20020531')")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI) VALUES ('  ','00','02    ','SEGUNDA')")
Return
`

func TestLeva10e3MiscMVC(t *testing.T) {
	l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, oM := Nil, oS := Nil
DicE3()
DicE3b()
P("DI", {|| {DataInicio(), DataFinal()}})
P("DI1", {|| DataInicio()})
P("DI2", {|| DataInicio(CToD("15/05/24"))})
P("DI3", {|| DataInicio(2024, 5)})
P("DI4", {|| DataInicio("202405")})
P("DF1", {|| DataFinal()})
P("DF2", {|| DataFinal(CToD("15/05/24"))})
P("DF3", {|| DataFinal(2024, 5)})
P("DF4", {|| DataFinal("202405")})
P("FLA", {|| FwLoadByAlias()})
P("FCS", {|| FWCalcStruct()})
P("MV1", {|| oM := MPFormModel():New("XT3MV"), oS := FWFormModelStruct():New(), oS:AddTable("SX5", {"X5_TABELA"}, "t"), oS:AddField("Tab", "Tab", "X5_TABELA", "C", 2, 0), oS:AddField("Ch", "Ch", "X5_CHAVE", "C", 6, 0), oM:AddFields("MSX5", , oS), oM:AddGrid("GSX5", "MSX5", oS), oM:SetPrimaryKey({}), ValType(oM)})
P("FLA1", {|| c := GetNextAlias(), MPSysOpenQuery("SELECT X5_TABELA, X5_CHAVE, R_E_C_N_O_ RECNO FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = '00' AND R_E_C_N_O_ <= 2 ORDER BY R_E_C_N_O_", c), x := FwLoadByAlias(oM:GetModel("GSX5"), c, "SX5", "RECNO", , .T.), (c)->(DbCloseArea()), x})
P("FLA2", {|| c := GetNextAlias(), MPSysOpenQuery("SELECT X5_TABELA, X5_CHAVE, R_E_C_N_O_ RECNO FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = '00' AND R_E_C_N_O_ <= 2 ORDER BY R_E_C_N_O_", c), x := FwLoadByAlias(oM:GetModel("GSX5"), c, "SX5", "RECNO", .T., .T.), (c)->(DbCloseArea()), x})
P("FLA3", {|| c := GetNextAlias(), MPSysOpenQuery("SELECT X5_CHAVE, R_E_C_N_O_ RECNO FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = '00' AND R_E_C_N_O_ <= 2 ORDER BY R_E_C_N_O_", c), x := FwLoadByAlias(oM:GetModel("GSX5"), c), (c)->(DbCloseArea()), x})
P("FLA4", {|| c := GetNextAlias(), MPSysOpenQuery("SELECT X5_TABELA, X5_CHAVE FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = 'zz'", c), x := FwLoadByAlias(oM:GetModel("GSX5"), c, "SX5", "RECNO"), (c)->(DbCloseArea()), x})
P("FLA5", {|| c := GetNextAlias(), MPSysOpenQuery("SELECT X5_TABELA, X5_CHAVE, R_E_C_N_O_ RECNO FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = '00' AND R_E_C_N_O_ <= 1", c), x := FwLoadByAlias(oM:GetModel("MSX5"), c, "SX5", "RECNO"), (c)->(DbCloseArea()), x})
P("FLA6", {|| FwLoadByAlias(oM:GetModel("GSX5"))})
P("FCS2", {|| FWCalcStruct(oM:GetModel("GSX5")):ClassName()})`, `
>>DI = {{D20010101,D20010101,D20010101,D20010101,D20010101},{D20020531,D20020531,D20020531,D20020531,D20020531}}
>>DI1 = {D20010101,D20010101,D20010101,D20010101,D20010101}
>>DI2 = {D20010101,D20010101,D20010101,D20010101,D20010101}
>>DI3 = {D20010101,D20010101,D20010101,D20010101,D20010101}
>>DI4 = {D20010101,D20010101,D20010101,D20010101,D20010101}
>>DF1 = {D20020531,D20020531,D20020531,D20020531,D20020531}
>>DF2 = {D20020531,D20020531,D20020531,D20020531,D20020531}
>>DF3 = {D20020531,D20020531,D20020531,D20020531,D20020531}
>>DF4 = {D20020531,D20020531,D20020531,D20020531,D20020531}
>>FLA ERRO argumento #0 , parâmetro oObj erro, previsto O->U/56
>>FCS ERRO argumento #0 , parâmetro oModelCalc erro, previsto O->U/56
>>MV1 = C'O'
>>FLA1 = {{N1,{C'00',C'01    '}},{N2,{C'00',C'02    '}}}
>>FLA2 = {{N1,{C'00',C'01    '}},{N2,{C'00',C'02    '}}}
>>FLA3 = {{N1,{C'  ',C'01    '}},{N2,{C'  ',C'02    '}}}
>>FLA4 = {}
>>FLA5 = {{C'00',C'01    '},N1}
>>FLA6 = {}
>>FCS2 ERRO argumento #0, parâmetrooModelCalcerro, classe prevista FWFORMCALC/56
`, l10e3DicSrc, l10e3DicSrcB)
}
