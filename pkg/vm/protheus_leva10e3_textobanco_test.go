package vm

import "testing"

// Ponto de entrada de teste para RetExecBlock (o medido devolvia "PE:A").
const l10e3PE = `
User Function XA3PE()
Return "PE:A"
`

func TestLeva10e3TextoBanco(t *testing.T) {
	t.Run("A1", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, n := 0, c := "", nH := 0
Private cFilAnt := "01"
DicE3()
DicE3b()
P("AdvplToSql1", {|| AdvplToSql("A1_COD == '001' .AND. A1_LOJA <> '01'")})
P("AdvplToSql7", {|| AdvplToSql()})
P("DecodSoma1c", {|| DecodSoma1(5)})
`, `
>>AdvplToSql1 ERRO type mismatch on AliasSelect (char expected on left side )/33
>>AdvplToSql7 ERRO type mismatch on AliasSelect (char expected on left side )/33
>>DecodSoma1c ERRO argument error in function Len()/1
`, l10e3DicSrc, l10e3DicSrcB, l10e3PE)
	})
	t.Run("A2", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, n := 0, c := "", nH := 0
Private cFilAnt := "01"
DicE3()
DicE3b()
P("DS1", {|| {DecodSoma1("1"),DecodSoma1("9"),DecodSoma1("A"),DecodSoma1("Z"),DecodSoma1("01"),DecodSoma1("A0"),DecodSoma1("ZZ"),DecodSoma1(" "),DecodSoma1(""),DecodSoma1("a")}})
P("DS2", {|| {DecodSoma1("10"),DecodSoma1("99"),DecodSoma1("9A"),DecodSoma1("AA"),DecodSoma1("B"),DecodSoma1("001"),DecodSoma1("1A"),DecodSoma1("100"),DecodSoma1("ZZZ")}})
P("DS3", {|| DecodSoma1("A", 5)})
`, `
>>DS1 = {N1,N9,N10,N35,N1,N126,N1061,N0,N0,N0}
>>DS2 = {N10,N99,N100,N136,N11,N1,N1,N100,N35657}
>>DS3 = N10
`, l10e3DicSrc, l10e3DicSrcB, l10e3PE)
	})
	t.Run("A3", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, n := 0, c := "", nH := 0
Private cFilAnt := "01"
DicE3()
DicE3b()
P("ATS1", {|| AdvplToSql("A1_COD == '001' .AND. A1_LOJA <> '01'")})
P("ATS11", {|| AdvplToSql("A1_COD == 'x'", "SA1")})
P("INC", {|| Incremental()})
P("REB1", {|| RetExecBlock("ZZXPNAOEXISTE", {1,2}, "A", {9})})
P("REB2", {|| RetExecBlock("ZZXPNAOEXISTE", {1,2}, "C", "def")})
P("REB3", {|| RetExecBlock("ZZXPNAOEXISTE")})
P("REB4", {|| RetExecBlock("ZZXPNAOEXISTE", {1}, "N")})
P("REB5", {|| RetExecBlock("XA3PE", {1,2}, "C", "def")})
P("REB6", {|| RetExecBlock("XA3PE", {1,2}, "N", 7)})
P("REB7", {|| RetExecBlock("XA3PE", {1,2})})
P("MW2", {|| MsWrite(-1, "abc")})
P("MW3", {|| MsWrite()})
P("QA2", {|| QryArray("SELECT 1 AS N, 'a' AS C FROM " + RetSqlName("SX5") + " WHERE R_E_C_N_O_ = 1")})
P("QA3", {|| QryArray("SELECT X5_TABELA, X5_CHAVE FROM " + RetSqlName("SX5") + " WHERE R_E_C_N_O_ <= 2 ORDER BY R_E_C_N_O_")})
P("QA5", {|| QryArray()})
`, `
>>ATS1 ERRO type mismatch on AliasSelect (char expected on left side )/33
>>ATS11 = C'A1_COD = 'x''
>>INC ERRO variable does not exist NSEQ/14
>>REB1 = {N9}
>>REB2 = C'def'
>>REB3 = U
>>REB4 = U
>>REB5 = C'PE:A'
>>REB6 = N7
>>REB7 = U
>>MW2 ERRO array out of bounds [1] of [0] /2
>>MW3 ERRO array out of bounds [1] of [0] /2
>>QA2 = {{N1,C'A'}}
>>QA3 = {{C'00',C'01    '},{C'00',C'02    '}}
>>QA5 ERRO argument error in function Len()/1
`, l10e3DicSrc, l10e3DicSrcB, l10e3PE)
	})
	t.Run("B1", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, n := 0, c := "", nH := 0
Private cFilAnt := "01"
DicE3()
DicE3b()
P("MW3", {|| x := MsWrite("abc"), x})
P("MW5", {|| x := MsWrite({"abc"}), x})
`, `
>>MW3 ERRO argument #0 error, expected N->C,  function str/1
>>MW5 ERRO argument #0 error, expected N->A,  function str/1
`, l10e3DicSrc, l10e3DicSrcB, l10e3PE)
	})
	t.Run("T21", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, n := 0, c := "", nH := 0
Private cFilAnt := "01"
DicE3()
DicE3b()
P("DC1", {|| {DecodSoma1("A01"),DecodSoma1("AB1"),DecodSoma1("1A"),DecodSoma1("19A"),DecodSoma1("a"),DecodSoma1("aa"),DecodSoma1("A0a"),DecodSoma1("999A"),DecodSoma1("A000"),DecodSoma1("ZZZZ"),DecodSoma1(" A"),DecodSoma1("A "), DecodSoma1("*")}})
P("DC2", {|| {DecodSoma1("1A", 2), DecodSoma1("A", 1), DecodSoma1("01", 3)}})
P("QR1", {|| QryArray("select 'a' as x from " + RetSqlName("SX5") + " where r_e_c_n_o_ = 1")})
P("QR2", {|| QryArray("SELECT X5_TABELA FROM " + RetSqlName("SX5") + " WHERE X5_TABELA = 'zz'")})
P("QR3", {|| QryArray("SELECT X5_TABELA, R_E_C_N_O_ FROM " + RetSqlName("SX5") + " WHERE R_E_C_N_O_ = 1")})
P("MWR", {|| MsWrite(nH, "abc")})
P("ATS1", {|| AdvplToSql("A1_COD == '001' .AND. A1_LOJA <> '01'", "SA1")})
P("ATS2", {|| AdvplToSql("A1_COD = '001' .OR. !(A1_EST $ 'SP/RJ')", "SA1")})
P("ATS3", {|| AdvplToSql("A1_VALOR >= 10 .and. A1_X != 2 .And. DTOS(A1_DT) > '20240101'", "SA1")})
P("ATS4", {|| AdvplToSql("Alltrim(A1_COD)=='1' .And. A1_OK # 'X' .And. Empty(A1_Y)", "SA1")})
P("ATS5", {|| AdvplToSql("A1_L == .T. .or. A1_M = .F.", "SA1")})
P("ATS6", {|| AdvplToSql("", "SA1")})
P("ATS8", {|| AdvplToSql("'A' $ A1_COD", "SA1")})
P("ATS9", {|| AdvplToSql('SUBSTR(A1_COD,1,2) == "AB" .AND. UPPER(A1_N) == "X"', "SA1")})
P("ATS10", {|| AdvplToSql("A1_COD >= '1' .AND. A1_COD <= '2'", "SA1")})
P("ATS12", {|| AdvplToSql("A1_EMISSAO >= CTOD('01/01/24')", "SA1")})
P("ATS13", {|| AdvplToSql("A1_COD < '5' .AND. A1_VAL > 3 .AND. A1_V2 <= 3", "SA1")})
P("ATS15", {|| AdvplToSql("DTOS(A1_DT) == '20240101' .And. A1_FILIAL == xFilial('SA1')", "SA1")})
P("ATS16", {|| AdvplToSql("A1_COD == '1'", "ZZZ")})
P("ATS17", {|| AdvplToSql("A1_COD == '1'", "")})
P("ATS18", {|| AdvplToSql("A1_NOME == 'x' .AND. A1_COD = '1'", "SA1")})
P("ATS19", {|| AdvplToSql("A1_COD == 'x'", "sa1")})
P("ATS20", {|| AdvplToSql("A1_COD == 'a b'", "SA1")})
P("ATS21", {|| AdvplToSql("A1_COD == 'x' .AND. (A1_LOJA == '1' .OR. A1_LOJA == '2')", "SA1")})
P("ATS22", {|| AdvplToSql('A1_COD=="x"', "SA1")})
P("ATS23", {|| AdvplToSql("A1_COD == 'x'", "SA1", .T.)})
`, `
>>DC1 = {N1963,N2359,N1,N19,N0,N0,N1961,N10000,N44658,N1257713,N0,N125,N0}
>>DC2 = {N1,N10,N1}
>>QR1 = {{C'A'}}
>>QR2 = {}
>>QR3 = {{C'00',N1}}
>>MWR ERRO array out of bounds [1] of [0] /2
>>ATS1 = C'A1_COD = '001' AND A1_LOJA <> '01''
>>ATS2 = C'( A1_COD = '001' ) OR (  NOT ( ( position( rpad ( A1_EST,2)  in ( 'SP/RJ' ))>0 ) ) )'
>>ATS3 = C''
>>ATS4 = C''
>>ATS5 = C''
>>ATS6 = C''
>>ATS8 = C'position(( 'A' ) in ( A1_COD ))>0'
>>ATS9 = C''
>>ATS10 = C'A1_COD >= '1' AND A1_COD <= '2''
>>ATS12 = C''
>>ATS13 = C''
>>ATS15 = C''
>>ATS16 ERRO Alias does not exist ZZZ/15
>>ATS17 ERRO Alias does not exist /15
>>ATS18 = C'A1_NOME = 'x' AND A1_COD = '1''
>>ATS19 = C'A1_COD = 'x''
>>ATS20 = C'A1_COD = 'a b''
>>ATS21 = C'A1_COD = 'x' AND ( ( A1_LOJA = '1' ) OR ( A1_LOJA = '2' ) )'
>>ATS22 = C'A1_COD = 'x''
>>ATS23 = C'A1_COD = 'x''
`, l10e3DicSrc, l10e3DicSrcB, l10e3PE)
	})
	t.Run("SemFilial", func(t *testing.T) {
		l10e3Confere(t, `P("DS", {|| DecodSoma1("1")})
`, `
>>DS ERRO variable does not exist CFILANT/14
`)
	})
	t.Run("Incremental", func(t *testing.T) {
		l10e3Confere(t, `Private nSeq := 5
P("INC", {|| Incremental()})
nSeq := 1
P("INC2", {|| {Incremental(), nSeq}})
`, `
>>INC = N6
>>INC2 = {N2,N1}
`)
	})
}
