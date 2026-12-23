package vm

import "testing"

func TestLeva10e3Texto(t *testing.T) {
	t.Run("A1", func(t *testing.T) {
		l10e3Confere(t, `Local nS := 0, x := Nil, a := {}, n := 0
P("ArrayToStr1", {|| ArrayToStr({"a","b","c"})})
P("ArrayToStr2", {|| ArrayToStr({1,"b",.T.,Date()})})
P("ArrayToStr3", {|| ArrayToStr({})})
P("ArrayToStr4", {|| ArrayToStr({"a",{"b","c"}})})
P("ArrayToStr5", {|| ArrayToStr({"a","b"}, ";")})
P("ArrayToStr6", {|| ArrayToStr("x")})
P("ArrToJson1", {|| ArrToJson({{"a",1},{"b","x"}})})
P("ArrToJson2", {|| ArrToJson({1,2,"x",.T.})})
P("ArrToJson3", {|| ArrToJson({})})
P("ArrToJson4", {|| ArrToJson({{"a",{1,2}},{"b",{{"c",3}}}})})
P("ArrToJson5", {|| ArrToJson({"a","b"})})
P("AsString1", {|| AsString({"a","b"})})
P("AsString2", {|| AsString(12.5)})
P("AsString3", {|| AsString("x")})
P("AsString4", {|| AsString(.T.)})
P("AsString6", {|| AsString(Nil)})
P("AsString7", {|| AsString({1,{2,"a"}})})
P("AsString8", {|| AsString({|| 1})})
P("Soma1Old1", {|| {Soma1Old("1"),Soma1Old("9"),Soma1Old("A"),Soma1Old("Z"),Soma1Old("09"),Soma1Old("99"),Soma1Old("ZZ"),Soma1Old("A9"),Soma1Old(" "),Soma1Old(""),Soma1Old("a"),Soma1Old("0Z")}})
P("Soma1Old3", {|| Soma1Old("001", 3)})
P("Soma1Old4", {|| Soma1Old(5)})
P("SomaVal1", {|| SomaVal1()})
P("SomaVal1b", {|| SomaVal1()})
P("Encript3", {|| Encript(Encript("ABC", 0), 1)})
P("Encript6", {|| Encript("", 0)})
P("Encript8", {|| {Asc(Encript("A",0)),Asc(Encript("B",0)),Asc(Encript("C",0)),Asc(Encript(Chr(0),0)),Asc(Encript(Chr(255),0))}})
P("HexEncript1", {|| HexEncript("ABC", 0)})
P("HexEncript3", {|| HexEncript(HexEncript("ABC", 0), 1)})
P("HexEncript4", {|| HexEncript("Hello World 123", 0)})
P("HexEncript5", {|| HexEncript("ABC")})
P("HexEncript6", {|| {HexEncript("A",0),HexEncript("B",0),HexEncript("AA",0),HexEncript("",0)}})
P("PoliEncript2", {|| PoliEncript(PoliEncript("ABC", "KEY", 0), "KEY", 1)})
`, `
>>ArrayToStr1 = C'a;b;c'
>>ArrayToStr2 = C'b;'
>>ArrayToStr3 = C''
>>ArrayToStr4 = C'a;'
>>ArrayToStr5 = C'a;b'
>>ArrayToStr6 = C''
>>ArrToJson1 = C'{"a":               1,"b": "x"}'
>>ArrToJson2 ERRO variable is not array - Type [N]/33
>>ArrToJson3 = C'{}'
>>ArrToJson4 ERRO argument #0 error, expected N->A,  function str/1
>>ArrToJson5 ERRO variable is not array - Type [C]/33
>>AsString1 = C'{a,b}'
>>AsString2 = C'12.5'
>>AsString3 = C'x'
>>AsString4 = C'.T.'
>>AsString6 = C''
>>AsString7 = C'{1,{2,a}}'
>>AsString8 = C'1'
>>Soma1Old1 = {C'2',C'A',C'B',C'0',C'10',C'A0',C'00',C'AA',C'1',C'0000000001',C'b',C'10'}
>>Soma1Old3 = C'002'
>>Soma1Old4 ERRO argument error in function Len()/1
>>SomaVal1 = N0
>>SomaVal1b = N0
>>Encript3 = C'ABC'
>>Encript6 = C''
>>Encript8 = {N131,N53,N170,N216,N42}
>>HexEncript1 = C'241242243'
>>HexEncript3 = C'ABC'
>>HexEncript4 = C'24826526C26C26F22025726F27226C264220231232233'
>>HexEncript5 = C''
>>HexEncript6 = {C'241',C'242',C'241241',C''}
>>PoliEncript2 = C'ABC'
`)
	})
	t.Run("A2", func(t *testing.T) {
		l10e3Confere(t, `Local n := 0, c := "", a := {}, nS := 0
c := ""
For n := 0 To 255
  c += Chr(n)
Next
P("EncT2", {|| Encript(Replicate("A", 300), 0)})
P("EncRT", {|| Encript(Encript(c,0),1) == c})
P("EncX", {|| {Encript("AB",0),Encript("BB",0),Encript("CB",0),Encript("ABCD",0),Encript("XBCD",0)}})
P("EncN", {|| Encript(123, 0)})
P("HexT2", {|| HexEncript(Replicate("A", 40), 0)})
P("HexD1", {|| {HexEncript("241242", 1), HexEncript("241", 1), HexEncript("24", 1), HexEncript("2412", 1), HexEncript("041", 1), HexEncript("341",1), HexEncript("FFF",1), HexEncript("zz9",1)}})
P("Hex2", {|| HexEncript("ABC", 2)})
P("PolT3", {|| PoliEncript(Replicate("A",40), "SolutionProvider", 0)})
P("PolT4", {|| PoliEncript(Replicate(Chr(0),40), "SolutionProvider", 0)})
P("PolRT", {|| PoliEncript(PoliEncript(c,"KEY",0),"KEY",1) == c})
P("PolDef", {|| {PoliEncript("ABC","KEY"), PoliEncript("ABC","KEY",2), PoliEncript("ABC","",0), PoliEncript("ABC")}})
P("SO1", {|| {Soma1Old("999"),Soma1Old("99Z"),Soma1Old("9Z"),Soma1Old("Z9"),Soma1Old("ZZZ"),Soma1Old("A"),Soma1Old("AZ"),Soma1Old("1Z9"),Soma1Old(" 1"),Soma1Old("1 "),Soma1Old("a9"),Soma1Old("*")}})
P("SO2", {|| {Soma1Old("1",3), Soma1Old("001",5), Soma1Old("A", 1), Soma1Old("", 2), Soma1Old("99", 2), Soma1Old("99", 3)}})
P("SO3", {|| {Soma1Old("1",,.T.), Soma1Old("Z",,.T.), Soma1Old("9",,.T.), Soma1Old("9",,.F.), Soma1Old("ZZ",,.F.), Soma1Old("9",,,.T.)}})
P("SV", {|| {SomaVal1(), SomaVal1(1), SomaVal1("A"), SomaVal1("001")}})
P("ATS", {|| {ArrayToStr({"a",1}), ArrayToStr({1,"a"}), ArrayToStr({"a","",""}), ArrayToStr({"a","b"},"|"), ArrayToStr({" a "})}})
P("ATJ", {|| ArrToJson({{"a",1.5},{"b",.T.},{"c",Date()},{"d",Nil},{"e",-3},{"f",123456789012}})})
P("ATJ2", {|| ArrToJson({{"a",1}})})
P("ATJ3", {|| ArrToJson({{"a","x","y"}})})
P("ATJ4", {|| ArrToJson({{1,"x"}})})
P("ATJ5", {|| ArrToJson({{"a"}})})
P("AS", {|| {AsString({|| "x"}), AsString(1/3), AsString(1000000), AsString(-1.50), AsString({}), AsString({.T.,Nil})}})
P("AS2", {|| AsString(JsonObject():New())})
`, `
>>EncT2 = X'8335aad38b24587bf8b4905e8238b766813b77a14354c44fd68f2325f29834b6dd33e9a4f7614ce848f9642be39f3f5551cf86ee2c37c27556bb6c849732af59adb8687c45b59630e526e29d9353c621739c67f6b25f99ab8c6ecb5b7f74b0a74de13ac3a8d18928872e76c579e644b15d9e3e36ca8029bd5ace85da2dcdd2f45c22f13957b97a4af0ac6b723c6d46d9aeb360df7d94e7a29a8ea552d8ba6ad7c1d5eaeba392edd4befbf371e09b91bcccc042c7efc8ecfadba6de3d63882a6f208d31c97e414b69784edc952ff54050708a27a94762d0bfe4a049658335aad38b24587bf8b4905e8238b766813b77a14354c44fd68f2325f29834b6dd33e9a4f7614ce848f9642be39f3f5551cf86ee2c37c27556bb6c849732af59adb8687c45b59630e526e29d9353c621'
>>EncRT = .F.
>>EncX = {X'83aa',X'35aa',X'aaaa',X'83aa8b58',X'4faa8b58'}
>>EncN ERRO argument error in function Len()/1
>>HexT2 = C'241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241241'
>>HexD1 = {C'AB',C'A',C'@',X'4100',X'00',C'',X'000000',X'000000'}
>>Hex2 = C''
>>PolT3 = X'93afacb5b4a9afae90b2afb6a9a4a5b293afacb5b4a9afae90b2afb6a9a4a5b293afacb5b4a9afae'
>>PolT4 = C'RnktshnmOqnuhcdqRnktshnmOqnuhcdqRnktshnm'
>>PolRT = .F.
>>PolDef ERRO array out of bounds [1] of [0] /2
>>SO1 = {C'A00',C'A00',C'A0',C'ZA',C'000',C'B',C'B0',C'1ZA',C' 2',C'2 ',C'aA',C'*'}
>>SO2 = {C'2',C'002',C'B',C'0000000001',C'A0',C'A0'}
>>SO3 = {C'2',C'a',C'A',C'A',C'00',C'A'}
>>SV = {N0,N0,N0,N0}
>>ATS = {C'a;',C'a',C'a;;',C'a;b',C' a '}
>>ATJ ERRO argument #0 error, expected N->L,  function str/1
>>ATJ2 = C'{"a":               1}'
>>ATJ3 = C'{"a": "x"}'
>>ATJ4 ERRO argument #0 error, expected C->N,  function lower/1
>>ATJ5 ERRO array out of bounds ( 2 of 1 ) /2
>>AS = {C'x',C'0.33333333',C'1000000',C'-1.5',C'{}',C'{.T.,}'}
>>AS2 = C''
`)
	})
	t.Run("A3", func(t *testing.T) {
		l10e3Confere(t, `Local n := 0, c := "", a := {}, nS := 0, x := Nil, cV := "abc", nH := 0
Private cPriv := "PRIV", nPriv := 10
a := {}
For n := 0 To 255
  AAdd(a, Encript(Chr(n),0))
Next
P("E219", {|| Right(Encript(Replicate("A",219)+"B",0),3)})
P("E220", {|| Right(Encript(Replicate("A",220)+"B",0),3)})
P("ELen", {|| {Len(Encript(Replicate(Chr(0),20),0)), Len(Encript(Replicate(Chr(13),20),0)), Len(Encript(Replicate(Chr(10),20),0)), Len(Encript(Replicate(Chr(26),20),0))}})
P("E3", {|| Encript(Replicate(Chr(13),20),0)})
P("Ex", {|| {Encript("ABC", 5), Encript("ABC", -1), Encript("ABC", .T.)}})
P("HD", {|| {HexEncript("0",1), HexEncript("11",1), HexEncript("1F",1), HexEncript("1f",1), HexEncript("2FF",1), HexEncript("2fF",1), HexEncript("100",1), HexEncript("0241",1), HexEncript("1",1), HexEncript("",1), HexEncript("A",1),HexEncript("G",1),HexEncript("9123456789",1), HexEncript("3123",1), HexEncript("21G",1), HexEncript(" 41",1)}})
P("HE", {|| {HexEncript(Chr(0)+"A",0), HexEncript("A", 5), HexEncript("A", -1), HexEncript(5, 0)}})
P("PE1", {|| PoliEncript("ABC","",0)})
P("PE2", {|| PoliEncript("ABC")})
P("PE3", {|| {PoliEncript("ABC","KEY",2), PoliEncript("ABC","KEY",-1), PoliEncript("","KEY",0), PoliEncript(Chr(0),Chr(1),0), PoliEncript(Chr(255),Chr(255),0), PoliEncript(Chr(1),Chr(1),1), PoliEncript(Chr(1),Chr(2),1), PoliEncript(Chr(0),Chr(1),1)}})
P("PE4", {|| PoliEncript(5,"K",0)})
P("PE5", {|| PoliEncript("A",5,0)})
P("EM1", {|| EvalMacro("1+2")})
P("EM2", {|| EvalMacro("cPriv")})
P("EM3", {|| EvalMacro("")})
P("EM4", {|| EvalMacro("Upper('ab')")})
P("EM5", {|| EvalMacro("1+")})
P("EM6", {|| EvalMacro(5)})
P("EM7", {|| EvalMacro("nPriv := 11"), nPriv})
P("XM1", {|| __ExecMacro("1+2")})
P("XM2", {|| __ExecMacro("cPriv")})
P("XM3", {|| __ExecMacro("")})
P("XM4", {|| __ExecMacro("1+")})
P("XM5", {|| __ExecMacro(5)})
P("FS1", {|| FormatStr("a %c b", "X")})
P("FS2", {|| FormatStr("a %c b %c", "X", "Y")})
P("FS3", {|| FormatStr("a %n b", 5)})
P("FS4", {|| FormatStr("a %d b", 5)})
P("FS5", {|| FormatStr("a %s b", "X")})
P("FS6", {|| FormatStr("a %c b", 5)})
P("FS7", {|| FormatStr("a %c %c b", "X")})
P("FS8", {|| FormatStr("a b", "X")})
P("FS9", {|| FormatStr("a %c b", {"X"})})
P("FS10", {|| FormatStr("%c%c", "X", "Y", "Z")})
P("FS11", {|| FormatStr("100%% %c", "X")})
P("FS12", {|| FormatStr("a %1 b %2", "X", "Y")})
P("FS14", {|| FormatStr("a %c b", Date())})
P("FS15", {|| FormatStr("a %c b", 1.5)})
P("FS16", {|| FormatStr("a %C b %x %c", "X", "Y")})
P("GV", {|| {GetValType("C"),GetValType("N"),GetValType("D"),GetValType("L"),GetValType("M"),GetValType("A"),GetValType("X"),GetValType(""),GetValType("c")}})
P("GV2", {|| GetValType()})
P("GV3", {|| GetValType("C", 5)})
P("GV4", {|| GetValType(5)})
P("IND", {|| {IsNumDot("1"),IsNumDot("1.5"),IsNumDot("1,5"),IsNumDot("a"),IsNumDot(""),IsNumDot(" 1"),IsNumDot("1.2.3"),IsNumDot("-1"),IsNumDot("+1"),IsNumDot(".5"),IsNumDot("5.")}})
P("IND2", {|| IsNumDot(5)})
P("IWL", {|| {IwLenNum(0),IwLenNum(5),IwLenNum(12),IwLenNum(123.45),IwLenNum(-12),IwLenNum(1000000),IwLenNum(0.5),IwLenNum("123"),IwLenNum("12.5"),IwLenNum(1.25)}})
P("IWL2", {|| IwLenNum()})
P("NTOC", {|| {NToC(10),NToC(10,10),NToC(255,16),NToC(5,2),NToC(5,2,8),NToC(5,2,8,"0"),NToC(-5),NToC(1.5),NToC(0),NToC(35,36),NToC(10,16,4)}})
P("NTOC2", {|| NToC("5")})
P("NTOC3", {|| NToC()})
P("UK", {|| UniqueKey()})
P("UK2", {|| UniqueKey("SA1")})
P("UK3", {|| UniqueKey({"A1_COD"})})
P("UC2", {|| UpCase(5)})
P("UD", {|| {UrlDecode("a%20b"), UrlDecode("a+b"), UrlDecode("%41%42"), UrlDecode("%zz"), UrlDecode("%4"), UrlDecode(""), UrlDecode("%C3%A7"), UrlDecode("100%")}})
P("UD2", {|| UrlDecode(5)})
`, `
>>E219 = X'a04983'
>>E220 = C'Ie5'
>>ELen = {N20,N20,N20,N20}
>>E3 = X'fbf371e09b91bcccc042c7efc8ecfadba6de3d3d'
>>Ex ERRO type mismatch on compare /33
>>HD = {X'00',X'01',X'0f',C'/',X'ff',C'',X'0000',X'0041',X'00',C'',X'00',X'00',C'',C'',C' ',X'00'}
>>HE ERRO argument error in function Len()/1
>>PE1 ERRO array out of bounds [1] of [0] /2
>>PE2 ERRO argument error in function Len()/1
>>PE3 = {X'f6fdea',X'f6fdea',C'',X'00',X'fe',X'01',X'ff',X'ff'}
>>PE4 ERRO argument error in function Len()/1
>>PE5 ERRO argument error in function Len()/1
>>EM1 = N3
>>EM2 = C'PRIV'
>>EM3 = U
>>EM4 = C'AB'
>>EM5 ERRO invalid macro source (SSYacc0105e: Error token failed, no valid token):(1+)/55
>>EM6 ERRO invalid expression type on macro/33
>>EM7 = N11
>>XM1 = N3
>>XM2 = C'PRIV'
>>XM3 = U
>>XM4 ERRO invalid macro source (SSYacc0105e: Error token failed, no valid token):(1+)/55
>>XM5 ERRO argument #0 error, expected C->N,  function __ExecMacro/1
>>FS1 = C'a X b'
>>FS2 = C'a X b %c'
>>FS3 = C'a               5 b'
>>FS4 = C'a %d b'
>>FS5 = C'a %s b'
>>FS6 = C'a %c b'
>>FS7 = C'a X %c b'
>>FS8 = C'a b'
>>FS9 = C'a X b'
>>FS10 = C'X%c'
>>FS11 = C'100% %'
>>FS12 = C'a %1 b %2'
>>FS14 = C'a %c b'
>>FS15 = C'a %c b'
>>FS16 = C'a C b %  %'
>>GV = {C'',N0,D        ,.F.,C'',{},U,U,C''}
>>GV2 = U
>>GV3 = C'     '
>>GV4 = N0
>>IND = {.T.,.T.,.F.,.F.,.F.,.F.,.T.,.F.,.F.,.T.,.T.}
>>IND2 ERRO argument error in function Len()/1
>>IWL ERRO argument #0 error, expected N->C,  function int/1
>>IWL2 ERRO argument #0 error, expected N->U,  function int/1
>>NTOC ERRO argument #0 error, expected N->U,  function str/1
>>NTOC2 ERRO argument #0 error, expected N->U,  function str/1
>>NTOC3 ERRO argument #0 error, expected N->U,  function str/1
>>UK = .T.
>>UK2 = .T.
>>UK3 = .T.
>>UC2 ERRO argument #0 error, expected C->N,  function upper/1
>>UD = {C'a b',C'a+b',C'AB',C'',X'04',C'',X'c3a7',C'100'}
>>UD2 ERRO argument #0 error, expected C->N,  function left/1
`)
	})
	t.Run("B1", func(t *testing.T) {
		l10e3Confere(t, `Local n := 0, c := "", a := {}, nS := 0, x := Nil, d := Date(), h := "", nH := 0
Private nSeq := 5
P("ERT", {|| Encript(Encript(Replicate("zA~", 100),0),1) == Replicate("zA~", 100)})
P("ERT2", {|| Encript(Encript(Replicate(Chr(251), 30),0),1)})
P("HDX", {|| {HexEncript("ABC",1), HexEncript(" ",1), HexEncript("-1",1), HexEncript("2-1",1), HexEncript("2 1",1), HexEncript("2.1",1)}})
P("HE1", {|| HexEncript(Chr(0)+"A",0)})
P("HE2", {|| HexEncript("A", 5)})
P("HE3", {|| HexEncript("A", -1)})
P("HE4", {|| HexEncript(5, 0)})
P("HE5", {|| HexEncript("A", "0")})
P("IWL", {|| {IwLenNum(0),IwLenNum(5),IwLenNum(12),IwLenNum(123.45),IwLenNum(-12),IwLenNum(1000000),IwLenNum(0.5),IwLenNum(1.25)}})
P("IWL2", {|| IwLenNum("123")})
P("NT", {|| {NToC(10,10),NToC(255,16),NToC(5,2),NToC(5,2,8),NToC(5,2,8,"0"),NToC(-5,10),NToC(1.5,10),NToC(0,10),NToC(35,36),NToC(10,16,4)}})
P("NT2", {|| NToC(10)})
P("NT3", {|| {NToC(10,10,5), NToC(123,10,2), NToC(10,1), NToC(10, 37), NToC(10,0)}})
P("NT4", {|| NToC(10, "10")})
`, `
>>ERT = .T.
>>ERT2 = X'fb1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f'
>>HDX = {X'000000',X'00',X'0000',X'01',X'01',X'01'}
>>HE1 = C'0241'
>>HE2 = C''
>>HE3 = C''
>>HE4 ERRO argument error in function Len()/1
>>HE5 ERRO type mismatch on compare /33
>>IWL = {N0,N1,N2,N6,N0,N7,N2,N4}
>>IWL2 ERRO argument #0 error, expected N->C,  function int/1
>>NT = {C'10',C'FF',C'101',C'00000101',C'00000101',C'W',C'1',C'0',C'Z',C'000A'}
>>NT2 ERRO argument #0 error, expected N->U,  function str/1
>>NT3 ERRO [APWEXERR_0027] INVALID NTOC BASE [  1]/56
>>NT4 ERRO type mismatch on compare /33
`)
	})
	t.Run("T21", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, c := "", n := 0, nH := 0
P("EN1", {|| {Encript("Hello World 123"), Encript("Hello World 123", 1)}})
P("EN2", {|| Encript("ABC", Nil)})
P("EN3", {|| Encript("ABC", 5)})
P("EN4", {|| Encript("ABC", -1)})
P("EN5", {|| Encript("ABC", "0")})
P("HX1", {|| HexEncript("ABC", Nil)})
P("HX2", {|| HexEncript("abc", 1)})
P("PO1", {|| PoliEncript("ABC", "", 0)})
P("PO2", {|| PoliEncript("ABC", Nil, 0)})
P("PO3", {|| PoliEncript("ABC", "K", Nil)})
P("PO4", {|| PoliEncript("ABC", "K", "0")})
P("PO5", {|| PoliEncript("", "", 0)})
P("ATJ1", {|| ArrToJson({{"a",1.5}})})
P("ATJ2", {|| ArrToJson({{"a",-3}})})
P("ATJ3", {|| ArrToJson({{"a",123456789012}})})
P("ATJ4", {|| ArrToJson({{"a",.T.}})})
P("ATJ5", {|| ArrToJson({{"a",Nil}})})
P("ATJ6", {|| ArrToJson({{"a",Date()}})})
P("ATJ7", {|| ArrToJson({{"a",{{"b",1}}}})})
P("ATJ8", {|| ArrToJson({{"a",""},{"b","x y"},{"c",'q"t'}})})
P("ATJ9", {|| ArrToJson({{"A","1"}})})
P("ATJ10", {|| ArrToJson()})
P("ATJ11", {|| ArrToJson({{"a",1,2}})})
P("ATJ12", {|| ArrToJson({{"a",0.123456}})})
P("FS1", {|| FormatStr("%C", "X")})
P("FS2", {|| FormatStr("%x", "X")})
P("FS3", {|| FormatStr("%%", "X")})
P("FS4", {|| FormatStr("a%cb%cc", {"X","Y"})})
P("FS5", {|| FormatStr("a %n b", 1.5)})
P("FS6", {|| FormatStr("a %n b", "X")})
P("FS7", {|| FormatStr("a %c b %n", "X", 5)})
P("FS8", {|| FormatStr("a %n b %c", 5, "X")})
P("FS9", {|| FormatStr("a %c b %n", {"X", 5})})
P("FS10", {|| FormatStr("%")})
P("FS11", {|| FormatStr("x%")})
P("FS12", {|| FormatStr("a %c", "")})
P("FS14", {|| FormatStr("a %n", -2)})
P("FS15", {|| FormatStr("a %d %c", "X")})
P("FS16", {|| FormatStr()})
P("FS17", {|| FormatStr("abc")})
P("FS18", {|| FormatStr("%c %c %c", {"A","B"})})
P("FS19", {|| FormatStr("%l", .T.)})
P("FS20", {|| FormatStr("%t", Date())})
P("IW1", {|| {IwLenNum(1.123456789), IwLenNum(0.1+0.2), IwLenNum(-1.5), IwLenNum(99.999), IwLenNum(10), IwLenNum(100.5), IwLenNum(-0.5), IwLenNum(1/3)}})
P("NT1", {|| {NToC(-15,10), NToC(-1,10), NToC(-36,10), NToC(123,10,2), NToC(10,10,5), NToC(255,16,1), NToC(5,2,3,"x"), NToC(5,2,8," ")}})
P("NT2", {|| NToC(10, 1)})
P("NT3", {|| NToC(10, 37)})
P("NT4", {|| NToC(10, 0)})
P("NT5", {|| NToC(10, 36)})
P("UD1", {|| {UrlDecode("%c3%a7"), UrlDecode("%2f"), UrlDecode("a%2"), UrlDecode("%"), UrlDecode("%%41"), UrlDecode("%G1")}})
P("SO1", {|| {Soma1Old("z"), Soma1Old("z",,.T.), Soma1Old("Zz",,.T.), Soma1Old("a",,.T.), Soma1Old("9 "), Soma1Old("  "), Soma1Old("A*"), Soma1Old("*9"), Soma1Old("-1"), Soma1Old("1-")}})
P("AS1", {|| {AsString(1/3), cValToChar(1/3), AsString(2/3), AsString(1.123456789)}})
`, `
>>EN1 = {X'693f79782020bf1dc472611a1b7154',X'693f79782020bf1dc472611a1b7154'}
>>EN2 = X'2af253'
>>EN3 = X'2af253'
>>EN4 = X'2af253'
>>EN5 ERRO type mismatch on compare /33
>>HX1 = C''
>>HX2 = X'000000'
>>PO1 ERRO array out of bounds [1] of [0] /2
>>PO2 ERRO argument error in function Len()/1
>>PO3 = X'f6f7f8'
>>PO4 ERRO type mismatch on compare /33
>>PO5 = C''
>>ATJ1 = C'{"a":               1.5}'
>>ATJ2 = C'{"a":              -3}'
>>ATJ3 = C'{"a":               123456789012}'
>>ATJ4 ERRO argument #0 error, expected N->L,  function str/1
>>ATJ5 ERRO argument #0 error, expected N->U,  function str/1
>>ATJ6 ERRO argument #0 error, expected N->D,  function str/1
>>ATJ7 ERRO argument #0 error, expected N->A,  function str/1
>>ATJ8 = C'{"a": "","b": "x y","c": "q"t"}'
>>ATJ9 = C'{"a": "1"}'
>>ATJ10 ERRO argument error in function Len()/1
>>ATJ11 = C'{"a":               1}'
>>ATJ12 = C'{"a":              0.123456}'
>>FS1 = C'%C'
>>FS2 = C'%x'
>>FS3 = C'%%'
>>FS4 = C'aXbYc'
>>FS5 = C'a               1.5 b'
>>FS6 = C'a %n b'
>>FS7 = C'a X b %n'
>>FS8 = C'a               5 b %c'
>>FS9 = C'a X b               5'
>>FS10 = C'%'
>>FS11 = C'x%'
>>FS12 = C'a '
>>FS14 = C'a              -2'
>>FS15 = C'a d %'
>>FS16 = U
>>FS17 = C'abc'
>>FS18 = C'A B %c'
>>FS19 = C'.T.'
>>FS20 = C'%t'
>>IW1 = {N10,N2,N13,N6,N2,N5,N13,N9}
>>NT1 = {C'M',C'0',C'1',C'23',C'00010',C'F',C'101',C'00000101'}
>>NT2 ERRO [APWEXERR_0027] INVALID NTOC BASE [  1]/56
>>NT3 ERRO [APWEXERR_0027] INVALID NTOC BASE [ 37]/56
>>NT4 ERRO [APWEXERR_0027] INVALID NTOC BASE [  0]/56
>>NT5 = C'A'
>>UD1 = {X'c3a7',C'/',X'6102',C'',C'1',C''}
>>SO1 = {C'*',C'*',C'a0',C'b',C'10',C'01',C'A+',C'+0',C'-2',C'1.'}
>>AS1 = {C'0.33333333',C'0.33333333',C'0.66666667',C'1.12345679'}
`)
	})
	t.Run("T31", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, o := Nil, h := 0, c := "", n := 0, nH := 0
Private nSeq := 1
a := {}
For n := 0 To 255
  AAdd(a, X3Reserv(Chr(n)))
Next
P("FX0", {|| FormatStr("%d", "X")})
P("FX1", {|| FormatStr("a%dX", "X")})
P("FX2", {|| FormatStr("%d%c", "X")})
P("FX3", {|| FormatStr("%c%d", "X")})
P("FX4", {|| FormatStr("%d %c", "X")})
P("FX5", {|| FormatStr("%x%c", "X")})
P("FX6", {|| FormatStr("%c%x", "X")})
P("FX7", {|| FormatStr("%%%c", "X")})
P("FX8", {|| FormatStr("%%c", "X")})
P("FX9", {|| FormatStr("%n %c", "X")})
P("FX10", {|| FormatStr("a%", "X")})
P("FX11", {|| FormatStr("%l %c", "X")})
P("FX12", {|| FormatStr("%c%%", "X")})
P("FX13", {|| FormatStr("%C%c", "X")})
P("FX14", {|| FormatStr("x%cy%cz", "X")})
P("FN1", {|| FormatStr("%c %n", 5)})
P("FN2", {|| FormatStr("%n%c", 5)})
P("FN3", {|| FormatStr("%c", 5)})
P("FN4", {|| FormatStr("%d %n", 5)})
P("FN5", {|| FormatStr("%l", "X")})
P("FN6", {|| FormatStr("%c %l", .F.)})
P("FN7", {|| FormatStr("%c %c", {"X", 5})})
P("FN8", {|| FormatStr("%c %c", {5, "X"})})
P("FN9", {|| FormatStr("%c", {})})
P("FN10", {|| FormatStr("%c", Nil)})
P("FN11", {|| FormatStr(5, "X")})
P("IWN", {|| {IwLenNum(-0.25), IwLenNum(-2.75), IwLenNum(-0.123456789), IwLenNum(-100.5), IwLenNum(-1), IwLenNum(0.000001), IwLenNum(12345678901.5)}})
`, `
>>FX0 = C'%d'
>>FX1 = C'a%dX'
>>FX2 = C'd%'
>>FX3 = C'X%d'
>>FX4 = C'd %'
>>FX5 = C' %'
>>FX6 = C'X%x'
>>FX7 = C'%%'
>>FX8 = C'%'
>>FX9 = C'  %'
>>FX10 = C'a%'
>>FX11 = C'l %'
>>FX12 = C'X%%'
>>FX13 = C'C%'
>>FX14 = C'xXy%cz'
>>FN1 = C'c %'
>>FN2 = C'              5%c'
>>FN3 = C'%c'
>>FN4 = C'd %'
>>FN5 = C'%l'
>>FN6 = C'.F.'
>>FN7 = C'X %c'
>>FN8 = C'X %c'
>>FN9 = C'%c'
>>FN10 = C'%c'
>>FN11 ERRO argument #1 error, expected C->N,  function at/1
>>IWN = {N13,N13,N13,N13,N0,N7,N13}
`)
	})
	t.Run("T51", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, n := 0
P("GV0", {|| __GV2Str()})
`, `
>>GV0 ERRO argument #0 error, expected C->U,  function __GV2STR/1
`)
	})
	t.Run("T52", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, n := 0
P("PV0", {|| __PV2Str()})
P("PV1", {|| __PV2Str("SA1", {}, {}, {}, {})})
`, `
>>PV0 = X'0000000000'
>>PV1 = X'050000004353413100410000000041000000004100000000410000000000'
`)
	})
	t.Run("T61", func(t *testing.T) {
		l10e3Confere(t, `Local x := Nil, a := {}, c := "", o := Nil, n := 0, b := Nil, d := Nil, e := Nil
P("PV2", {|| __PV2Str(1, 1.5, -2, 0)})
P("PV3", {|| __PV2Str(.T., .F., Nil, SToD("20240102"), SToD(""))})
P("PV4", {|| __PV2Str({"a", {1, .T.}}, "", "ab")})
P("PV5", {|| __PV2Str(123456789, 0.1, 1000000000000)})
P("PV6", {|| __PV2Str({|| 1})})
P("PV7", {|| __PV2Str(JsonObject():New())})
P("GV2", {|| c := __PV2Str("SA1", {1,"x"}, .T., 2.5), x := __GV2Str(c, @a, @b, @d, @e), {x, a, b, d, e}})
P("GV3", {|| c := __PV2Str("SA1"), x := __GV2Str(c, @a, @b), {x, a, b}})
P("GV4", {|| c := __PV2Str("SA1", "b", "c"), x := __GV2Str(c, @a), {x, a}})
P("GV5", {|| c := __PV2Str(SToD("20240102"), Nil), x := __GV2Str(c, @a, @b), {x, a, b}})
`, `
>>PV2 = X'040000004e000000000000f03f4e000000000000f83f4e00000000000000c04e000000000000000000'
>>PV3 = X'050000004c014c00554400000000a01de64044000000000000000000'
>>PV4 = X'03000000410200000043610041020000004e000000000000f03f4c0143004361620000'
>>PV5 = X'030000004e00000054346f9d414e9a9999999999b93f4e000000a2941a6d4200'
>>PV6 = X'010000004200'
>>PV7 = X'010000004a020000007b7d00'
>>GV2 = {.T.,C'SA1',{N1,C'x'},.T.,N2.5}
>>GV3 = {.T.,C'SA1',{N1,C'x'}}
>>GV4 = {.T.,C'SA1'}
>>GV5 = {.T.,D20240102,U}
`)
	})
}
