package vm

import "testing"

// Dicionário mínimo com os mesmos dados da base P12 usados nas medições.
const l10e3DicSrc = `
Static Function DicE3()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_ORDEM TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER, X3_TITULO TEXT, X3_DESCRIC TEXT, X3_CBOX TEXT, X3_CONTEXT TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','01','A1_COD','C',6,0,'Codigo      ','Codigo','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','02','A1_LOJA','C',2,0,'Loja        ','Loja','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','03','A1_NOME','C',40,0,'Nome        ','Nome','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','04','A1_PESSOA','C',1,0,'Fisica/Jurid','Pessoa','F=Fisica;J=Juridica','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','05','A1_TIPO','C',1,0,'Tipo        ','Tipo','F=Cons.Final;L=Produtor Rural;R=Revendedor;S=Solidario;X=Exportacao','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SA1','06','A1_EST','C',2,0,'Estado      ','Estado','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SX5','01','X5_FILIAL','C',2,0,'Filial','Filial','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SX5','02','X5_TABELA','C',2,0,'Tabela','Tabela','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SX5','03','X5_CHAVE','C',6,0,'Chave','Chave','','R')")
    TCSqlExec("INSERT INTO SX3 (X3_ARQUIVO,X3_ORDEM,X3_CAMPO,X3_TIPO,X3_TAMANHO,X3_DECIMAL,X3_TITULO,X3_DESCRIC,X3_CBOX,X3_CONTEXT) VALUES ('SX5','04','X5_DESCRI','C',55,0,'Descricao','Descricao','','R')")
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_ARQUIVO TEXT, X2_NOME TEXT, X2_MODO TEXT, X2_UNICO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_ARQUIVO,X2_NOME,X2_MODO,X2_UNICO) VALUES ('SA1','SA1990','Clientes','C',''), ('SX5','SX5990','Tabelas','C','')")
    TCSqlExec("CREATE TABLE SX5 (X5_FILIAL TEXT, X5_TABELA TEXT, X5_CHAVE TEXT, X5_DESCRI TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI) VALUES ('  ','00','01    ','SERIES DE N. FISCAIS                                   ')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SX5','1','X5_FILIAL+X5_TABELA+X5_CHAVE')")
    TCSqlExec("CREATE TABLE SX1 (X1_GRUPO TEXT, X1_ORDEM TEXT, X1_PERGUNT TEXT, X1_TIPO TEXT, X1_TAMANHO INTEGER, X1_DECIMAL INTEGER, X1_PRESEL INTEGER, X1_GSC TEXT, X1_VAR01 TEXT, X1_DEF01 TEXT, X1_DEF02 TEXT, X1_DEF03 TEXT, X1_DEF04 TEXT, X1_DEF05 TEXT, X1_CNT01 TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX1 (X1_GRUPO,X1_ORDEM,X1_PERGUNT,X1_TIPO,X1_TAMANHO,X1_DECIMAL,X1_PRESEL,X1_GSC,X1_VAR01,X1_DEF01,X1_DEF02,X1_DEF03,X1_DEF04,X1_DEF05,X1_CNT01) VALUES ('MTA010    ','01','Descri. Produto X Fornecedor ?','N',1,0,1,'C','MV_PAR01','Atualiza       ','Nao Atualiza   ','               ','               ','               ','')")
    TCSqlExec("INSERT INTO SX1 (X1_GRUPO,X1_ORDEM,X1_PERGUNT,X1_TIPO,X1_TAMANHO,X1_DECIMAL,X1_PRESEL,X1_GSC,X1_VAR01,X1_DEF01,X1_DEF02,X1_DEF03,X1_DEF04,X1_DEF05,X1_CNT01) VALUES ('MTA010    ','02','Prod e Complemento ?','N',1,0,2,'C','MV_PAR02','Sim            ','Nao            ','               ','               ','               ','')")
Return
`

func TestLeva10e3Dicionario(t *testing.T) {
	l10e3Confere(t, `Local x := Nil, c := "", a := {}, n := 0, cT := "", cMod := ""
Private M->A1_COD := "000001"
DicE3()
P("CHL", {|| CheckHlp("A1_COD")})
P("DCT", {|| DelCriaTrab()})
P("DTT", {|| DelTabTmp("ZZXP")})
P("EXH", {|| ExibeHelp("A1_COD")})
P("FDS", {|| FDelSX1("ZZXPE3", "Teste ?", "01", "01", .T.)})
P("FDS2", {|| FDelSX1()})
P("GUH2", {|| Help(,,"HLPTESTE",,"Problema teste",1,0,,,,,,{"Solucao teste"}), FWGetUltHlp()})
P("FCT", {|| FWCloseTemp("ZZXP")})
P("FOT", {|| FWOpenTemp()})
P("FOT2", {|| FWOpenTemp("ZZXP1", {{"C1","C",10,0}})})
P("FOX", {|| FWOpenXX1()})
P("GMV", {|| GetMemVar("A1_COD")})
P("GMV2", {|| GetMemVar("A1_NAOEX")})
P("SMV", {|| SetMemVar("A1_COD", "X2"), M->A1_COD})
P("SMV2", {|| SetMemVar("A1_NOVO", "N1", .T.), M->A1_NOVO})
P("SMV3", {|| SetMemVar("A1_NOVO2", "N2")})
P("SMV4", {|| SetMemVar("A1_NOVO3", "N3", .F.), Type("M->A1_NOVO3")})
P("SMI", {|| SetMemVar("A1_NOVO9", "N9"), Type("M->A1_NOVO9")})
P("IXE", {|| IndexExt()})
P("MCB", {|| MontaCombo("A1_PESSOA", @cT), {cT}})
P("MCB2", {|| cT := "", {MontaCombo("A1_TIPO", @cT), cT}})
P("MCB3", {|| cT := "", {MontaCombo("A1_COD", @cT), cT}})
P("MCB4", {|| cT := "", {MontaCombo("ZZ_NAO", @cT), cT}})
P("OSE", {|| OpenSX2Excl()})
P("PSA", {|| PosAlias("SX5", "0001", xFilial("SX5"), "X5_DESCRI")})
P("PSA3", {|| PosAlias("SX5", "ZZZZZ", xFilial("SX5"), "X5_DESCRI")})
P("PSA6", {|| PosAlias("SX5", "0001", xFilial("SX5"), {"X5_DESCRI","X5_CHAVE"})})
P("PSA7", {|| PosAlias("SX5", "0001")})
P("REH", {|| RetExtHlp()})
P("RFL", {|| RetField("SX5", 1, xFilial("SX5")+"00"+"01", "X5_DESCRI")})
P("RFL2", {|| RetField("SX5", 1, xFilial("SX5")+"ZZ", "X5_DESCRI")})
P("RFL4", {|| RetField("SX5", 1, xFilial("SX5")+"00", {"X5_DESCRI","X5_CHAVE"})})
P("RFL5", {|| RetField("SX5")})
P("RHF", {|| RetHlpFile()})
P("RPL", {|| a := {}, RetPergLog(a, "MTA010"), a})
P("RPL2", {|| a := {}, RetPergLog(a, "ZZXPNAO"), a})
P("RPL3", {|| RetPergLog()})
P("SIX2", {|| a := {}, x := SearchIDXS("SA1",,,@a), {x, a}})
P("SLP", {|| {SetLastPerg("ZZ"), SetLastPerg(), SetLastPerg("YY")}})
P("SHA", {|| {SetHelpArray({"z"}), SetHelpArray(), SetHelpArray({"y"}), SetHelpArray()}})
P("SXU", {|| SetX3Uso(.T.)})
P("SXU2", {|| SetX3Uso()})
P("SXU3", {|| SetX3Uso(.F.)})
P("SCM", {|| x := Sx2ChkModo("SA1", Nil, .F., @cMod), {x, cMod}})
P("SCM2", {|| cMod := "", x := Sx2ChkModo("ZZZ", Nil, .F., @cMod), {x, cMod}})
P("SCT", {|| {Sx2ChkTable("SA1"), Sx2ChkTable("ZZZ"), Sx2ChkTable("sa1")}})
P("SCT2", {|| Sx2ChkTable()})
P("SBA", {|| Sx3Box2Arr("A1_PESSOA")})
P("SBA2", {|| Sx3Box2Arr("A1_COD")})
P("SBA3", {|| Sx3Box2Arr("A1_TIPO")})
P("SBA4", {|| Sx3Box2Arr()})
P("TX1", {|| TamSX1("MTA010", "01")})
P("TX1b", {|| TamSX1("ZZXPNAO", "01")})
P("TX1c", {|| TamSX1("MTA010")})
P("TSD", {|| TCSetDummy(.T.)})
P("WS2", {|| WriteSX2()})
P("X2M", {|| X2ModAcess()})
P("X2M2", {|| X2ModAcess("SA1")})
P("X2M3", {|| {X2ModAcess("SX5"), X2ModAcess("ZZZ")}})
P("X31D", {|| X31Driver("SA1")})
P("X3R", {|| X3Reserv()})
P("X3R3", {|| {X3Reserv("xxxxxxx"), X3Reserv("  x"), X3Reserv(""), X3Reserv("     xx         ")}})
P("XR2", {|| {X3Reserv("ab"), X3Reserv("  "), X3Reserv("xx"), X3Reserv("abc"), X3Reserv("a"), X3Reserv("0")}})
P("FDB", {|| FWDBCreate("\xt3db", {{"A","C",5,0},{"B","N",5,2}}, "DBFCDXADS", .T.), Select()})
P("FDB3", {|| FWDBCreate()})
P("MOT", {|| c := "XT3MO", x := MSOpenTemp(c, {{"A","C",5,0}}, @c), {x, c, Alias()}})
P("MCT", {|| MSCloseTemp(c, c)})
P("MCT2", {|| MSCloseTemp()})
P("TSE", {|| TCSysExe("SELECT 1")})
P("TSE2", {|| TCSysExe()})
P("XIE2", {|| X31IndErase()})
P("FCS", {|| FWCalcStruct()})`, `
>>CHL = U
>>DCT = U
>>DTT = .T.
>>EXH = .F.
>>FDS = .F.
>>FDS2 ERRO type mismatch on + /33
>>GUH2 = {C'HLPTESTE  ',{C'Problema teste'},{C'Solucao teste'}}
>>FCT = .T.
>>FOT ERRO argument #1 error, expected A->U,  function dbcreate/1
>>FOT2 = C'SC001000'
>>FOX = .T.
>>GMV = C'000001'
>>GMV2 = U
>>SMV = C'X2'
>>SMV2 = C'N1'
>>SMV3 = C'N2'
>>SMV4 = C'U'
>>SMI = C'U'
>>IXE = C''
>>MCB = {C'Fisica/Jurid'}
>>MCB2 = {{{.F.,C'F=Cons.Final',C'F',C'Cons.Final    '},{.F.,C'L=Produtor Rural',C'L',C'Produtor Rural'},{.F.,C'R=Revendedor',C'R',C'Revendedor    '},{.F.,C'S=Solidario',C'S',C'Solidario     '},{.F.,C'X=Exportacao',C'X',C'Exportacao    '},{.F.,C'                ',C' ',C'              '}},C'Tipo        '}
>>MCB3 ERRO array out of bounds ( 1 of 0 ) /2
>>MCB4 ERRO argument #0 error, expected C->U,  function substr/1
>>OSE ERRO type mismatch on += /33
>>PSA = C'SERIES DE N. FISCAIS                                   '
>>PSA3 = C'                                                       '
>>PSA6 = {C'SERIES DE N. FISCAIS                                   ',C'01    '}
>>PSA7 = .T.
>>REH = C'.HLP'
>>RFL = C'SERIES DE N. FISCAIS                                   '
>>RFL2 = C'                                                       '
>>RFL4 ERRO invalid expression type on macro/33
>>RFL5 ERRO DBSeek - data type is not valid/33
>>RHF = C'SIGAHLP.HLP'
>>RPL = {C'Descri. Produto X Fornecedor ? Atualiza',C'Prod e Complemento ?           Nao'}
>>RPL2 = {}
>>RPL3 ERRO DBSeek - data type is not valid/33
>>SIX2 = {U,{}}
>>SLP = {C'',C'ZZ',C'ZZ'}
>>SHA = {{},{C'z'},{C'z'},{C'y'}}
>>SXU = .F.
>>SXU2 = .T.
>>SXU3 = .T.
>>SCM = {.T.,C' '}
>>SCM2 = {.T.,C''}
>>SCT = {.T.,.F.,.T.}
>>SCT2 = .F.
>>SBA = {C'F=Fisica',C'J=Juridica',C'          '}
>>SBA2 = {}
>>SBA3 = {C'F=Cons.Final',C'L=Produtor Rural',C'R=Revendedor',C'S=Solidario',C'X=Exportacao',C'                '}
>>SBA4 ERRO variable is not array - Type [U]/33
>>TX1 = {N1,N0}
>>TX1b = {}
>>TX1c = {}
>>TSD = .T.
>>WS2 = U
>>X2M ERRO type mismatch on + /33
>>X2M2 = C'C'
>>X2M3 ERRO array out of bounds ( 1 of 0 ) /2
>>X31D = C'TOPCONN'
>>X3R ERRO argument error in function Len()/1
>>X3R3 = {C'xxxxxxx',C'  x',C'',C'     xx         '}
>>XR2 = {C'xx    xxx   x ',C' x      x     ',C'xxxx   xxxx   ',C'abc',C'x xx    xx      ',C'x  xx   x       '}
>>FDB ERRO AutoRecno só disponível para driver TOPCONN! cDriver:DBFCDXADS/56
>>FDB3 ERRO argument #0 error, expected C->U,  function dbcreate/1
>>MOT = {.T.,C'XT3MO',C'XT3MO'}
>>MCT = U
>>MCT2 ERRO argument #0 error, expected C->U,  function upper/1
>>TSE = N0
>>TSE2 ERRO argument #0 error, expected C->U,  function TCSysExe/1
>>XIE2 ERRO argument #0 error, expected C->U,  function upper/1
>>FCS ERRO argumento #0 , parâmetro oModelCalc erro, previsto O->U/56`, l10e3DicSrc)
}
