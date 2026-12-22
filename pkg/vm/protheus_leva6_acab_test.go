package vm

import (
	"strings"
	"testing"
)

// Área usada só por ALIAS-> (campo ou expressão) ganha número no Select, como
// no Protheus (sonda XP6SEL): SA2->A2_COD abre a SA2 sem mudar a área
// corrente; SB1->(RecNo()) idem; ALIAS->(DbCloseArea()) de outra área volta
// para a corrente; (cA)->(DbCloseArea()) da própria área corrente deixa
// Alias() vazio; SA6->(Select()) dá o número da SA6.
func TestL6acSelectPorAliasSeta(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local x
    Local cA := "SA2"
    TCSqlExec("CREATE TABLE SA2 (A2_COD TEXT)")
    TCSqlExec("CREATE TABLE SB1 (B1_COD TEXT)")
    TCSqlExec("CREATE TABLE SA6 (A6_COD TEXT)")
    TCSqlExec("INSERT INTO SA2 (A2_COD) VALUES ('F1')")
    ConOut("[" + Alias() + "]" + cValToChar(Select("SA2")) + cValToChar(Select("SB1")))
    x := SA2->A2_COD
    ConOut("[" + Alias() + "]" + cValToChar(Select("SA2") > 0))
    x := SB1->(RecNo())
    ConOut("[" + Alias() + "]" + cValToChar(Select("SB1") > 0) + Alias(Select("SB1")))
    DbSelectArea("SB1")
    SA2->(DbCloseArea())
    ConOut("[" + Alias() + "]" + cValToChar(Select("SA2")) + cValToChar(Select("SB1") > 0))
    (cA)->(DbGoTop())
    ConOut("[" + Alias() + "]" + cValToChar(Select("SA2") > 0))
    DbSelectArea("SA2")
    (cA)->(DbCloseArea())
    ConOut("[" + Alias() + "]" + cValToChar(Select("SA2")) + cValToChar(Select()))
    DbSelectArea("SB1")
    x := SA6->(Select())
    ConOut("[" + Alias() + "]" + cValToChar(x == Select("SA6") .And. x > 0))
Return
`)
	want := "[]00\n[].T.\n[].T.SB1\n[SB1]0.T.\n[SB1].T.\n[]00\n[SB1].T."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// l6acRoda: roda o programa sem banco e falha no erro.
func l6acRoda(t *testing.T, src string) string {
	t.Helper()
	_, out, err := rodaPrg(t, src)
	if err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out)
	}
	return strings.TrimSpace(out)
}

func l6acConfere(t *testing.T, out, want string) {
	t.Helper()
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// Estado de SET CENTURY / Set(_SET_DATEFORMAT) / Set(_SET_EPOCH), medido no
// Protheus (sondas XP6DAT1..XP6DAT6). Sem ambiente o X-Polio parte de
// "dd/mm/yyyy", século ligado e época 1950 (o Protheus sem RpcSetEnv dá
// "mm/dd/yy", desligado e 1900 — divergência deliberada: os projetos usam
// DToC esperando 4 dígitos). __SetCentury("ON"/"OFF") devolve o estado
// anterior e troca "yy" <-> "yyyy" no formato; só "ON" (qualquer caixa,
// sem espaços) liga, outro texto desliga, Nil só consulta. Set(4) muda o
// formato sem mexer no estado do século. DToC/Transform/cValToChar seguem o
// formato; data vazia vira brancos no lugar dos dígitos.
func TestL6acSetCentury(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local d := SToD("20240315")
    Local dV := SToD("")
    Local x
    ConOut(Set(4) + "|" + cValToChar(__SetCentury()) + "|" + cValToChar(Set(5)) + "|" + DToC(d) + "|" + DToC(dV) + "|")
    x := __SetCentury("OFF")
    ConOut(cValToChar(x) + "|" + cValToChar(__SetCentury()) + "|" + Set(4) + "|" + DToC(d) + "|" + DToC(dV) + "|" + cValToChar(d) + "|" + Transform(d, "@D") + "|" + Transform(d, "99/99/9999") + "|" + Transform(d, "") + "|" + AllToChar(d))
    x := __SetCentury("on")
    ConOut(cValToChar(x) + "|" + cValToChar(__SetCentury()) + "|" + Set(4))
    x := __SetCentury("XX")
    ConOut(cValToChar(x) + "|" + cValToChar(__SetCentury()) + "|" + Set(4))
    x := __SetCentury(" ON ")
    ConOut(cValToChar(x) + "|" + cValToChar(__SetCentury()) + "|" + Set(4))
    x := __SetCentury(Nil)
    ConOut(cValToChar(x) + "|" + cValToChar(__SetCentury()))
    x := Set(4, "mm/dd/yyyy")
    ConOut(x + "|" + cValToChar(__SetCentury()) + "|" + DToC(d) + "|" + DToS(CToD("03/15/2024")) + "|" + DToS(CToD("15/03/2024")))
    x := Set(4, "yy.mm.dd")
    ConOut(x + "|" + DToC(d) + "|" + DToC(dV) + "|" + DToS(CToD("24.03.15")))
    Set(4, "yyyy-mm-dd")
    ConOut(DToC(d) + "|" + DToC(dV) + "|" + DToS(CToD("2024-03-15")))
    __SetCentury("OFF")
    ConOut(Set(4) + "|" + DToC(d))
    __SetCentury("ON")
    ConOut(Set(4) + "|" + DToC(d))
    Set(4, "DD/MM/YYYY")
    ConOut(Set(4) + "|" + DToC(d))
    Set(4, "dd mm yyyy")
    ConOut(DToC(d) + "|" + DToS(CToD("15 03 2024")))
    Set(4, "dd/mm/yyyy")
    ConOut(DToC(SToD("09991231")))
Return
`)
	l6acConfere(t, out, strings.Join([]string{
		"dd/mm/yyyy|.T.|1950|15/03/2024|  /  /    |",
		".T.|.F.|dd/mm/yy|15/03/24|  /  /  |15/03/24|15/03/24|15/03/24|15/03/24|15/03/24",
		".F.|.T.|dd/mm/yyyy",
		".T.|.F.|dd/mm/yy",
		".F.|.F.|dd/mm/yy",
		".F.|.F.",
		"dd/mm/yy|.F.|03/15/2024|20240315|        ",
		"mm/dd/yyyy|24.03.15|  .  .  |20240315",
		"2024-03-15|    -  -  |20240315",
		"yy-mm-dd|24-03-15",
		"yyyy-mm-dd|2024-03-15",
		"DD/MM/YYYY|15/03/2024",
		"15 03 2024|20240315",
		"31/12/0999",
	}, "\n"))
}

// __SetCentury com lógico: erro "argument #0 error, expected C->L" (medido).
func TestL6acSetCenturyLogico(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local bOld := ErrorBlock({|e| Break(e)})
    Local xR
    Begin Sequence
        __SetCentury(.T.)
    Recover Using xR
        ConOut(xR:Description)
    End Sequence
    ErrorBlock(bOld)
Return
`)
	l6acConfere(t, out, "argument #0 error, expected C->L,  function __SetCentury")
}

// CToD lê dia, mês e ano na ordem do formato; qualquer não-dígito separa,
// o que vem depois do ano é ignorado, os dígitos não são limitados pelo
// formato ("124" é o ano 124). Ano < 100 (inclusive "0024" e ano ausente)
// usa a época: soma o século da época e +100 se ficar antes dela. Dia ou
// mês inválido dá data vazia (medido com épocas 1900, 1950 e 1980).
func TestL6acCToDEpoca(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local x
    Set(4, "dd/mm/yy")
    x := Set(5, 1980)
    ConOut(cValToChar(x) + "|" + cValToChar(Set(5)) + "|" + DToS(CToD("15/03/79")) + "|" + DToS(CToD("15/03/80")) + "|" + DToS(CToD("15/03/00")) + "|" + DToC(SToD("19790315")))
    Set(5, 1900)
    ConOut(DToS(CToD("15/03/24")) + "|" + DToS(CToD("15/03/124")) + "|" + DToS(CToD("15/03/0024")) + "|" + DToS(CToD("15/03/2024")) + "|" + DToS(CToD(" 15/03/24")) + "|" + DToS(CToD("15/03/24 ")) + "|" + DToS(CToD("15/03/24xx")))
    ConOut(DToS(CToD("15-03-24")) + "|" + DToS(CToD("150324")) + "|" + DToS(CToD("31/02/24")) + "|" + DToS(CToD("15/03")) + "|" + DToS(CToD("15/03/")) + "|" + DToS(CToD("  /  /  ")) + "|" + DToS(CToD("00/00/00")))
    ConOut(ValType(CToD("")) + "|" + DToS(CToD("1/1/1")) + "|" + DToS(CToD("29/02/24")) + "|" + DToS(CToD("29/02/23")))
    Set(5, 1950)
    ConOut(DToS(CToD("15/03/24")) + "|" + DToS(CToD("15/03/50")) + "|" + DToS(CToD("15/03/49")))
    Set(4, "mm/dd/yy")
    ConOut(DToS(CToD("5/3/24")) + "|" + DToS(CToD("15/03/24")) + "|" + DToS(CToD("03/15/24")))
Return
`)
	l6acConfere(t, out, strings.Join([]string{
		"1950|1980|20790315|19800315|20000315|15/03/79",
		"19240315|01240315|19240315|20240315|19240315|19240315|19240315",
		"19240315|        |        |19000315|19000315|        |        ",
		"D|19010101|19240229|        ",
		"20240315|19500315|20490315",
		"20240503|        |20240315",
	}, "\n"))
}

// RpcSetEnv(cEmp, cFil, ...) faz o que o framework do Protheus faz no job
// (medido antes/depois do RpcSetEnv("99","01")): formato "dd/mm/yy", século
// desligado, época 1950, SET DELETED ligado; RpcClearEnv não volta. A forma
// própria do X-Polio RpcSetEnv(cFilial) (um argumento) não mexe nas datas.
func TestL6acRpcSetEnvDatas(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local d := SToD("20240315")
    RpcSetEnv("010101")
    ConOut(Set(4) + "|" + DToC(d))
    Set(5, 1900)
    Set(11, .F.)
    RpcSetEnv("99", "01")
    ConOut(Set(4) + "|" + cValToChar(__SetCentury()) + "|" + cValToChar(Set(5)) + "|" + cValToChar(Set(11)) + "|" + DToC(d) + "|" + DToS(CToD("15/03/24")) + "|" + Transform(d, "@D") + "|" + cValToChar(d) + "|" + cValToChar(Len(DToC(Date()))))
    RpcClearEnv()
    ConOut(Set(4) + "|" + DToC(d))
Return
`)
	l6acConfere(t, out, "dd/mm/yyyy|15/03/2024\ndd/mm/yy|.F.|1950|.T.|15/03/24|20240315|15/03/24|15/03/24|8\ndd/mm/yy|15/03/24")
}

// Comandos SET do stdwin.ch (medido XP6DAT2/XP6DAT4/XP6SET3): SET CENTURY,
// SET DATE <país>/FORMAT, SET EPOCH, SET DELETED; as constantes _SET_* do
// set.ch valem sem #include (o Protheus compila Set(_SET_DELETED) sem
// include nenhum).
func TestL6acComandosSet(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local d := SToD("20240315")
    ConOut(Set(_SET_DATEFORMAT) + "|" + cValToChar(_SET_EPOCH) + "|" + cValToChar(_SET_DELETED) + "|" + cValToChar(_SET_COUNT))
    SET CENTURY OFF
    ConOut(Set(4) + "|" + DToC(d))
    SET DATE AMERICAN
    ConOut(Set(4) + "|" + DToC(d))
    SET CENTURY ON
    ConOut(Set(4) + "|" + DToC(d))
    SET DATE ANSI
    ConOut(Set(4) + "|" + DToC(d))
    SET DATE TO GERMAN
    ConOut(Set(4) + "|" + DToC(d))
    SET DATE ITALIAN
    ConOut(Set(4))
    SET DATE JAPANESE
    ConOut(Set(4))
    SET DATE USA
    ConOut(Set(4))
    SET DATE FRENCH
    ConOut(Set(4))
    SET DATE FORMAT "yyyy/mm/dd"
    ConOut(Set(4) + "|" + DToC(d) + "|" + cValToChar(__SetCentury()))
    SET DATE FORMAT TO "dd-mm-yy"
    ConOut(Set(4) + "|" + DToC(d) + "|" + cValToChar(__SetCentury()))
    SET EPOCH TO 1990
    ConOut(cValToChar(Set(5)) + "|" + DToS(CToD("15-03-89")))
    SET DELETED OFF
    ConOut(cValToChar(Set(11)))
    SET DELETED ON
    ConOut(cValToChar(Set(11)))
    SET CENTURY OFF
    SET DATE BRITISH
    ConOut(Set(4) + "|" + DToC(d))
Return
`)
	l6acConfere(t, out, strings.Join([]string{
		"dd/mm/yyyy|5|11|47",
		"dd/mm/yy|15/03/24",
		"mm/dd/yy|03/15/24",
		"mm/dd/yyyy|03/15/2024",
		"yyyy.mm.dd|2024.03.15",
		"dd.mm.yyyy|15.03.2024",
		"dd-mm-yyyy",
		"yyyy/mm/dd",
		"mm-dd-yyyy",
		"dd/mm/yyyy",
		"yyyy/mm/dd|2024/03/15|.T.",
		"dd-mm-yy|15-03-24|.T.",
		"1990|20890315",
		".F.",
		".T.",
		"dd/mm/yy|15/03/24",
	}, "\n"))
}

// FreeObj/FWFreeArray/FWFreeVar sem @ (sondas XP6FR1/XP6FR3): FreeObj deixa
// a variável (ou o elemento do array) Nil, também entre parênteses; a outra
// variável que aponta o mesmo objeto continua com ele. FWFreeArray e
// FWFreeVar deixam Nil só se for array (esvaziado: quem aponta o mesmo
// array o vê com 0 elementos). FWFreeObj sem @ não muda a variável (só
// esvazia o array). Parâmetro liberado na função chamada não afeta o
// chamador; com @ tudo vira Nil. Devolve Nil.
func TestL6acFreeObjSemArroba(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local aX := {1, 2}
    Local oX := JsonObject():New()
    Local oY
    Local oZ := JsonObject():New()
    Local aW := {}
    Local cX := "abc"
    Local nX := 5
    Local aN, aV, oA
    Private aP := {3}
    FWFreeArray(aX)
    oY := oX
    FreeObj(oX)
    FWFreeObj(oZ)
    ConOut(ValType(aX) + ValType(oX) + ValType(oY) + ValType(oZ))
    aW := {JsonObject():New(), 7}
    FreeObj(aW[1])
    FWFreeVar(cX)
    FWFreeVar(nX)
    FWFreeArray(aP)
    ConOut(ValType(aW[1]) + cValToChar(Len(aW)) + ValType(cX) + ValType(nX) + ValType(aP))
    aN := {{1}, {2}}
    aX := aN
    FWFreeArray(aN)
    ConOut(ValType(aN) + ValType(aX) + cValToChar(Len(aX)) + ValType(FreeObj(oY)) + ValType(oY))
    oA := JsonObject():New()
    Chama(oA)
    ConOut(ValType(oA))
    FreeObj((oA))
    ConOut(ValType(oA))
    oA := JsonObject():New()
    Eval({|o| FreeObj(o)}, oA)
    ConOut(ValType(oA))
    FWFreeVar(oA)
    aX := {1}
    FWFreeVar(aX)
    aV := {3}
    aN := aV
    FWFreeObj(aV)
    ConOut(ValType(oA) + ValType(aX) + ValType(aV) + cValToChar(Len(aN)))
    FWFreeArray(oA)
    cX := "txt"
    FWFreeArray(cX)
    ConOut(ValType(oA) + ValType(cX))
    FWFreeObj(@oA)
    ConOut(ValType(oA))
Return

Static Function Chama(o)
    FreeObj(o)
    ConOut("dentro " + ValType(o))
Return
`)
	l6acConfere(t, out, "UUJJ\nU2CNU\nUA0UU\ndentro U\nJ\nU\nJ\nJUA0\nJC\nU")
}

// ProcName dentro de bloco dá o texto do bloco, como GetCBSource; o bloco
// conta um nível, Eval/AEval não; a macro não conta nível (sondas XP6FR2 e
// XP6CB).
func TestL6acProcNameBloco(t *testing.T) {
	out := l6acRoda(t, `
User Function XP6FR2()
    Local bB
    bB := {|| ProcName() }
    ConOut("N0 pn=[" + Eval(bB) + "] src=[" + GetCBSource(bB) + "]")
    bB := { | x , y | ProcName( 0 ) + "/" + ProcName(1) + "/" + ProcName(2) }
    ConOut("N1 pn=[" + Eval(bB) + "] src=[" + GetCBSource(bB) + "]")
    ConOut("N2 pn=[" + Avalia(bB) + "]")
    ConOut("N3 pn=[" + Eval({|| Avalia({|| ProcName(0) + "/" + ProcName(1) + "/" + ProcName(2) + "/" + ProcName(3)})}) + "]")
    ConOut("N4 mac=[" + &("ProcName()") + "] mac1=[" + &("ProcName(1)") + "] mac0=[" + &("ProcName(0)") + "]")
    bB := &("{|| ProcName(0) + '/' + ProcName(1) }")
    ConOut("N5 macbloco=[" + Eval(bB) + "] src=[" + GetCBSource(bB) + "]")
    ConOut("N7 aeval=[" + PnAEval() + "]")
    bB := {|| ;
        ProcName() }
    ConOut("N9 src=[" + GetCBSource(bB) + "]")
Return

Static Function Avalia(b)
Return Eval(b)

Static Function PnAEval()
    Local cR := ""
    AEval({1}, {|x| cR := ProcName(0) + "/" + ProcName(1)})
Return cR
`)
	l6acConfere(t, out, strings.Join([]string{
		`N0 pn=[{|| PROCNAME() }] src=[{|| PROCNAME() }]`,
		`N1 pn=[{ | X , Y | PROCNAME( 0 ) + "/" + PROCNAME(1) + "/" + PROCNAME(2) }/U_XP6FR2/] src=[{ | X , Y | PROCNAME( 0 ) + "/" + PROCNAME(1) + "/" + PROCNAME(2) }]`,
		`N2 pn=[{ | X , Y | PROCNAME( 0 ) + "/" + PROCNAME(1) + "/" + PROCNAME(2) }/AVALIA/U_XP6FR2]`,
		`N3 pn=[{|| PROCNAME(0) + "/" + PROCNAME(1) + "/" + PROCNAME(2) + "/" + PROCNAME(3)}/AVALIA/{|| AVALIA({|| PROCNAME(0) + "/" + PROCNAME(1) + "/" + PROCNAME(2) + "/" + PROCNAME(3)})}/U_XP6FR2]`,
		`N4 mac=[U_XP6FR2] mac1=[] mac0=[U_XP6FR2]`,
		`N5 macbloco=[{|| ProcName(0) + '/' + ProcName(1) }/U_XP6FR2] src=[{|| ProcName(0) + '/' + ProcName(1) }]`,
		`N7 aeval=[{|X| CR := PROCNAME(0) + "/" + PROCNAME(1)}/PNAEVAL]`,
		`N9 src=[{|| PROCNAME() }]`,
	}, "\n"))
}

// GetCBSource: texto remontado como o Protheus (sonda XP6CB).
func TestL6acGetCBSource(t *testing.T) {
	out := l6acRoda(t, `
User Function T()
    Local x := 1
    Local lY := .T.
    Local aA := {1}
    ConOut("1=[" + GetCBSource({|x|x+1}) + "]")
    ConOut("2=[" + GetCBSource({|| .t. .and. .f. }) + "]")
    ConOut("3=[" + GetCBSource({||lY:=.T.}) + "]")
    ConOut("4=[" + GetCBSource({|| "Abc" + 'dEf' }) + "]")
    ConOut("5=[" + GetCBSource({|| SA1->A1_COD }) + "]")
    ConOut("6=[" + GetCBSource({|o| o:Metodo(1) }) + "]")
    ConOut("7=[" + GetCBSource({|| x == 1 .Or. !lY }) + "]")
    ConOut("8=[" + GetCBSource({|| x := 1.50 }) + "]")
    ConOut("10=[" + GetCBSource({||   x    }) + "]")
    ConOut("11=[" + GetCBSource({||.T..AND..F.}) + "]")
    ConOut("12=[" + GetCBSource({|| x, lY, aA }) + "]")
    ConOut("13=[" + GetCBSource({|| x <> 1 .and. x != 2 .and. x # 3 }) + "]")
    ConOut("14=[" + GetCBSource({|| Nil }) + "]")
    ConOut("15=[" + GetCBSource({|| {1, "a"} }) + "]")
    ConOut("16=[" + GetCBSource({|| ;
        x + ;
          1 }) + "]")
    ConOut("17=[" + GetCBSource({||;
        x}) + "]")
    ConOut("19=[" + GetCBSource({|| .Not. lY }) + "]")
    ConOut("21=[" + GetCBSource({|| x /* c */ + 1 }) + "]")
    ConOut("23=[" + GetCBSource(&("{|x|x+1}")) + "] 24=[" + GetCBSource(&(" {|| .t. } ")) + "]")
    ConOut("25=[" + GetCBSource({|| If(x > 0, "s", "n") }) + "]")
    ConOut("27=[" + GetCBSource({|| x	+ 1 }) + "]")
Return
`)
	l6acConfere(t, out, strings.Join([]string{
		`1=[{|X|X+1}]`,
		`2=[{|| .T.  .AND.  .F.  }]`,
		`3=[{||LY:= .T. }]`,
		`4=[{|| "ABC" + "DEF" }]`,
		`5=[{|| SA1->A1_COD }]`,
		`6=[{|O| O:METODO(1) }]`,
		`7=[{|| X == 1 .OR.  !LY }]`,
		`8=[{|| X := 1.50 }]`,
		`10=[{||   X    }]`,
		`11=[{|| .T.  .AND.  .F. }]`,
		`12=[{|| X, LY, AA }]`,
		`13=[{|| X <> 1 .AND.  X <> 2 .AND.  X # 3 }]`,
		`14=[{|| NIL }]`,
		`15=[{|| {1, "A"} }]`,
		`16=[{|| X + 1 }]`,
		`17=[{|| X}]`,
		`19=[{|| ! LY }]`,
		`21=[{|| X + 1 }]`,
		`23=[{|x|x+1}] 24=[{|| .t. }]`,
		`25=[{|| IF(X > 0, "S", "N") }]`,
		"27=[{|| X\t+ 1 }]",
	}, "\n"))
}

// ap5mail.ch: IN SERVER oRpcSrv manda a chamada para oRpcSrv:CallProc com o
// nome da função; comandos POP (CONNECT/DISCONNECT POP SERVER, POP MESSAGE
// COUNT, RECEIVE MAIL MESSAGE) na forma local e remota, como no header.
func TestL6acAp5MailInServerEPop(t *testing.T) {
	out := l6acRoda(t, `
Class FakeRpc
    Method New() Constructor
    Method CallProc(cProc, a, b, c, d, e, f, g, h)
EndClass
Method New() Class FakeRpc
Return Self
Method CallProc(cProc, a, b, c, d, e, f, g, h) Class FakeRpc
    ConOut("rpc " + cProc + " " + Fmt(a) + " " + Fmt(b) + " " + Fmt(c) + " " + Fmt(d) + " " + Fmt(e) + " " + Fmt(f) + " " + Fmt(g) + " " + Fmt(h))
    If cProc == "_PopMsgCount"
        Return {7, .T.}
    ElseIf cProc == "_MailReceive"
        Return {"de", "para", "cc", "bcc", "assunto", "corpo", {"a.txt"}, .T.}
    EndIf
Return .T.

User Function T()
    Local o := FakeRpc():New()
    Local lOk := .F.
    Local nQt := 0
    Local cDe := "", cPara := "", cAss := "", cCorpo := ""
    Local aArq := {}
    CONNECT SMTP SERVER "smtp" ACCOUNT "u" PASSWORD "p" IN SERVER o RESULT lOk
    ConOut("r " + cValToChar(lOk))
    SEND MAIL FROM "de" TO "a", "b" SUBJECT "s" BODY "c" FORMAT TEXT IN SERVER o RESULT lOk
    DISCONNECT SMTP SERVER IN SERVER o
    CONNECT POP SERVER "pop" ACCOUNT "u" PASSWORD "p" TIMEOUT 9 IN SERVER o RESULT lOk
    POP MESSAGE COUNT nQt IN SERVER o RESULT lOk
    ConOut("n " + cValToChar(nQt) + " " + cValToChar(lOk))
    RECEIVE MAIL MESSAGE 1 FROM cDe TO cPara SUBJECT cAss BODY cCorpo ATTACHMENT aArq SAVE IN "\tmp\" DELETE IN SERVER o RESULT lOk
    ConOut("m " + cDe + "/" + cPara + "/" + cAss + "/" + cCorpo + "/" + aArq[1] + "/" + cValToChar(lOk))
    DISCONNECT POP SERVER IN SERVER o RESULT lOk
    CONNECT POP SERVER "pop" ACCOUNT "u" PASSWORD "p" RESULT lOk
    POP MESSAGE COUNT nQt RESULT lOk
    ConOut("n " + cValToChar(nQt) + " " + cValToChar(lOk))
    RECEIVE MAIL MESSAGE 2 FROM cDe SUBJECT cAss BODY cCorpo DELETE RESULT lOk
    ConOut("m " + cDe + "/" + cAss + "/" + cCorpo + "/" + cValToChar(lOk))
    DISCONNECT POP SERVER RESULT lOk
    ConOut("off " + cValToChar(lOk))
Return

Static Function MailPopOn(cSrv, cUsr, cPwd, nTO)
    ConOut("popon " + cSrv + " " + cUsr + " " + cPwd + " " + ValType(nTO))
Return .T.

Static Function PopMsgCount(nQt)
    nQt := 3
Return .T.

Static Function MailReceive(nMsg, cFrom, cTo, cCc, cBcc, cSubj, cBody, aFiles, cPath, lDel)
    cFrom := "x@y"
    cSubj := "oi"
    cBody := "msg " + cValToChar(nMsg)
    ConOut("recv " + ValType(cTo) + " " + ValType(aFiles) + " " + ValType(cPath) + " " + cValToChar(lDel))
Return .T.

Static Function MailPopOff()
Return .T.

Static Function Fmt(x)
    If ValType(x) == "A"
        Return "A" + cValToChar(Len(x))
    ElseIf ValType(x) == "U"
        Return "U"
    EndIf
Return cValToChar(x)
`)
	l6acConfere(t, out, strings.Join([]string{
		"rpc MailSmtpOn smtp u p U U U U U",
		"r .T.",
		"rpc MailSend de A2 A0 A0 s c A0 .T.",
		"rpc MailSmtpOff U U U U U U U U",
		"rpc MailPopOn pop u p 9 U U U U",
		"rpc _PopMsgCount U U U U U U U U",
		"n 7 .T.",
		"rpc _MailReceive 1 \\tmp\\ .T. U U U U U",
		"m de/para/assunto/corpo/a.txt/.T.",
		"rpc MailPopOff U U U U U U U U",
		"popon pop u p U",
		"n 3 .T.",
		"recv U U U .T.",
		"m x@y/oi/msg 2/.T.",
		"off .T.",
	}, "\n"))
}
