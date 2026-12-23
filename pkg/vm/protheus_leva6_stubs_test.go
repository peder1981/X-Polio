package vm

import (
	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/compiler"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// l6stDic cria SX2 (modos medidos no Protheus 99/01, leiaute FF) e SM0.
const l6stDic = `
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_MODOEMP TEXT, X2_MODOUN TEXT, X2_MODO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_MODOEMP,X2_MODOUN,X2_MODO) VALUES ('ZB1','C','C','E'), ('ABS','E','C','C'), ('A00','E','E','C'), ('A11','E','E','E'), ('SA1','C','C','C')")
    TCSqlExec("CREATE TABLE SM0 (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_LEIAUTE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SM0 (M0_CODIGO,M0_CODFIL,M0_LEIAUTE) VALUES ('99','01','FF')")
`

// Medido no Protheus (99/01, leiaute FF, filial de 2): xFilial segue o
// X2_MODO da tabela; tabela fora do SX2 (ou alias com caixa/espaço
// diferente) é compartilhada; cFil vazio usa cFilAnt; cFil é ajustado ao
// tamanho da filial.
func TestL6stXFilialPeloSX2(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Private cFilAnt := "01"
    Private cEmpAnt := "99"
`+l6stDic+`
    ConOut("[" + xFilial("ZB1") + "][" + xFilial("ABS") + "][" + xFilial("A00") + "][" + xFilial("A11") + "][" + xFilial("SA1") + "]")
    ConOut("[" + xFilial("ZB1", "02") + "][" + xFilial("SA1", "02") + "][" + xFilial("A11", "XYZ") + "][" + xFilial("A11", "1") + "][" + xFilial("A11", "") + "]")
    ConOut("[" + xFilial("ZZZ") + "][" + xFilial("") + "][" + xFilial() + "][" + xFilial("a11") + "][" + xFilial(" A11 ") + "]")
    TCSqlExec("CREATE TABLE A11 (A11_FILIAL TEXT)")
    DbSelectArea("A11")
    ConOut("[" + xFilial() + "][" + FWxFilial() + "]")
Return
`)
	want := "[01][  ][  ][01][  ]\n[02][  ][XY][1 ][01]\n[  ][  ][  ][  ][  ]\n[01][01]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FWxFilial dá o mesmo que xFilial, aceita os modos no lugar do SX2 e, sem
// alias, vale exclusiva (medido FWxFilial("") = "01").
func TestL6stFWxFilial(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Private cFilAnt := "01"
    Private cEmpAnt := "99"
`+l6stDic+`
    ConOut("[" + FWxFilial("ZB1") + "][" + FWxFilial("ABS") + "][" + FWxFilial("A11", "02") + "][" + FWxFilial("ZZZ") + "]")
    ConOut("[" + FWxFilial("SA1", "02", "E", "E", "E") + "][" + FWxFilial("A11", "02", "C", "C", "C") + "][" + FWxFilial("") + "][" + FWxFilial() + "]")
Return
`)
	want := "[01][  ][02][  ]\n[02][  ][01][01]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// Leiaute com empresa e unidade: cada parte do código fica ou vira branco
// conforme o modo do nível (X2_MODOEMP, X2_MODOUN, X2_MODO).
func TestL6stXFilialLeiauteMisto(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Private cFilAnt := "AABBCC"
    Private cEmpAnt := "99"
    TCSqlExec("CREATE TABLE SX3 (X3_CAMPO TEXT, X3_TAMANHO REAL, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX3 (X3_CAMPO,X3_TAMANHO) VALUES ('A1_FILIAL',6)")
`+l6stDic+`
    TCSqlExec("UPDATE SM0 SET M0_LEIAUTE = 'EEUUFF', M0_CODFIL = 'AABBCC'")
    ConOut("[" + xFilial("ZB1") + "][" + xFilial("ABS") + "][" + xFilial("A00") + "][" + xFilial("A11") + "][" + xFilial("SA1") + "]")
Return
`)
	want := "[    CC][AA    ][AABB  ][AABBCC][      ]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FWModeAccess(cAlias, nNivel): 1 empresa, 2 unidade, 3 (padrão) filial.
// Medido: alias fora do SX2 "C"; alias vazio C/C/E; sem alias "E"; nível
// inválido "".
func TestL6stFWModeAccess(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
`+l6stDic+`
    ConOut(FWModeAccess("ZB1", 1) + FWModeAccess("ZB1", 2) + FWModeAccess("ZB1", 3) + FWModeAccess("ZB1") + "|" + FWModeAccess("ABS", 1) + FWModeAccess("ABS", 2) + FWModeAccess("ABS"))
    ConOut(FWModeAccess("ZZZ", 3) + "|" + FWModeAccess("", 1) + FWModeAccess("", 2) + FWModeAccess("", 3) + "|" + FWModeAccess() + "|" + FWModeAccess("SA1", 4) + "|")
Return
`)
	want := "CCEE|ECC\nC|CCE|E||"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// Select(cAlias): número da área do alias aberto (0 fechado), sem caixa e
// sem aparar espaços; Select() e Select("") a área corrente; Select(NIL) 0.
// DbCloseArea fecha a área: Select dá 0 e Alias() fica vazio. Número livre
// é reaproveitado (medido: a área da query fechada foi dada à SA1). Os
// números do Protheus começam depois das áreas do dicionário (72); aqui
// começam em 1.
func TestL6stSelect(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cQ := GetNextAlias()
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT)")
    TCSqlExec("CREATE TABLE SB1 (B1_COD TEXT)")
    ConOut(cValToChar(Select("SA1")) + "|" + cValToChar(Select()))
    DbUseArea(.T., "TOPCONN", TCGenQry(,, "SELECT A1_COD FROM SA1"), cQ, .F., .T.)
    ConOut(cValToChar(Select(cQ)))
    (cQ)->(DbCloseArea())
    ConOut(cValToChar(Select(cQ)) + "|" + Alias())
    DbSelectArea("SA1")
    ConOut(cValToChar(Select("SA1")) + "|" + cValToChar(Select()))
    DbSelectArea("SB1")
    ConOut(cValToChar(Select("SB1")) + "|" + cValToChar(Select()) + "|" + cValToChar(Select("sa1")) + "|" + cValToChar(Select(" SA1 ")) + "|" + cValToChar(Select("ZZZ")) + "|" + cValToChar(Select("")) + "|" + cValToChar(Select(NIL)))
    ConOut(Alias(Select("SA1")) + "|" + Alias(2) + "|" + Alias(99) + "|")
    DbSelectArea("SA1")
    DbCloseArea()
    ConOut(cValToChar(Select("SA1")) + "|" + cValToChar(Select()) + "|" + Alias() + "|" + cValToChar(Used()) + "|" + cValToChar(Select("SB1")))
    DbCloseAll()
    ConOut(cValToChar(Select("SB1")))
Return
`)
	want := "0|0\n1\n0|\n1|1\n2|2|1|0|0|2|0\nSA1|SB1||\n0|0||.F.|2\n0"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// ProcName(n)/ProcLine(n): nome e linha da função n níveis acima (0 a
// corrente). Medido: User Function com "U_", Static Function em maiúsculas,
// acima do topo "" e 0, nível negativo vale 0, bloco de código conta um nível.
func TestL6stProcName(t *testing.T) {
	out := rodaComBanco(t, `
User Function XPTO()
    ConOut(ProcName() + "|" + ProcName(0) + "|" + ProcName(1) + "|" + ProcName(-1) + "|" + cValToChar(ProcLine()) + "|" + cValToChar(ProcLine(1)))
    Sub1()
    ConOut(Eval({|| ProcName(1) + "|" + cValToChar(ProcLine(1)) }))
Return

Static Function Sub1()
    ConOut(ProcName() + "|" + ProcName(1) + "|" + ProcName(2) + "|" + ProcName(50) + "|" + cValToChar(ProcLine(0)) + "|" + cValToChar(ProcLine(1)) + "|" + cValToChar(ProcLine(50)))
Return
`)
	want := "U_XPTO|U_XPTO||U_XPTO|3|0\nSUB1|U_XPTO|||9|4|0\nU_XPTO|5"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FreeObj/FWFreeObj/FWFreeArray/FWFreeVar devolvem Nil e a variável vira
// Nil (medido com e sem @). Aqui, sem @, o array é esvaziado (a VM não
// alcança a variável do chamador).
func TestL6stFreeObj(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local o := JsonObject():New()
    Local a := {1, {2}}
    Local x := "abc"
    Local r := 1
    r := FreeObj(@o)
    ConOut(ValType(r) + ValType(o))
    o := JsonObject():New()
    FWFreeObj(@o)
    FWFreeArray(@a)
    FWFreeVar(@x)
    ConOut(ValType(o) + ValType(a) + ValType(x))
    a := {1, 2}
    r := FWFreeArray(a)
    ConOut(ValType(r) + cValToChar(Len(a)) + ValType(FreeObj(1)) + ValType(FWFreeArray(NIL)) + ValType(FWFreeArray("x")))
Return
`)
	want := "UU\nUUU\nU0UUU"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FWGetArea é o GetArea (medido: mesmo array {alias, ordem, recno}) e
// FWRestArea o RestArea (devolve Nil e volta à área).
func TestL6stFWGetArea(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aA := {}
    Local aG := {}
    Local r := 1
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT)")
    TCSqlExec("CREATE TABLE SB1 (B1_COD TEXT)")
    DbSelectArea("SA1")
    aA := FWGetArea()
    aG := GetArea()
    ConOut(ValType(aA) + cValToChar(Len(aA) == Len(aG)) + aA[1])
    DbSelectArea("SB1")
    r := FWRestArea(aA)
    ConOut(ValType(r) + Alias())
Return
`)
	want := "A.T.SA1\nUSA1"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// Set(nSet[, xNovo]): devolve o valor (o anterior, ao trocar). Medido no
// Protheus: 1 _SET_EXACT .F., 4 _SET_DATEFORMAT, 5 _SET_EPOCH 1950,
// 11 _SET_DELETED .T., 3 _SET_DECIMALS 2, 2 _SET_FIXED .F., 9 _SET_SOFTSEEK
// .F.; "ON"/"OFF" valem lógico; número desconhecido Nil. O formato de data
// é o que o DToC do X-Polio usa (dd/mm/yyyy).
func TestL6stSet(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(Set(1)) + "|" + Set(4) + "|" + cValToChar(Set(5)) + "|" + cValToChar(Set(11)) + "|" + cValToChar(Set(3)) + "|" + cValToChar(Set(2)) + "|" + cValToChar(Set(9)))
    ConOut(Set(4, "yyyy-mm-dd") + "|" + Set(4) + "|" + Set(4, "dd/mm/yyyy"))
    ConOut(cValToChar(Set(11, .F.)) + "|" + cValToChar(Set(11)) + "|" + cValToChar(Set(11, "ON")) + "|" + cValToChar(Set(11)) + "|" + cValToChar(Set(1, .T.)) + "|" + cValToChar(Set(1)))
    ConOut(ValType(Set(999)) + ValType(Set(0)))
Return
`)
	want := ".F.|dd/mm/yyyy|1950|.T.|2|.F.|.F.\ndd/mm/yyyy|yyyy-mm-dd|yyyy-mm-dd\n.T.|.F.|.F.|.T.|.F.|.T.\nUU"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// MakeDir(cDir): 0 criou; 5 já existe (FError 159); 3 pai inexistente ou
// nome vazio (FError 161). Não cria a árvore (medido).
func TestL6stMakeDir(t *testing.T) {
	base := filepath.ToSlash(t.TempDir())
	out := rodaComBanco(t, strings.ReplaceAll(`
User Function T()
    Local cD := "BASE/novo"
    ConOut(cValToChar(MakeDir(cD)) + "|" + cValToChar(FError()) + "|" + cValToChar(ExistDir(cD)))
    ConOut(cValToChar(MakeDir(cD)) + "|" + cValToChar(FError()))
    ConOut(cValToChar(MakeDir("BASE/nao/sub")) + "|" + cValToChar(FError()) + "|" + cValToChar(MakeDir("")))
Return
`, "BASE", base))
	want := "0|0|.T.\n5|159\n3|161|3"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
	if _, err := os.Stat(filepath.Join(base, "nao")); err == nil {
		t.Fatal("MakeDir criou o pai")
	}
}

// WSAdvValue(oXml, cNo, ...): o nó filho do XML (medido: :Text "Ana",
// :RealName "NOME"); nó ausente Nil. GetResources() devolve Nil (medido).
func TestL6stWSAdvValue(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cE := ""
    Local cW := ""
    Local oX := XmlParser("<R><NOME>Ana</NOME><SUB><X>1</X></SUB></R>", "_", @cE, @cW)
    ConOut(WSAdvValue(oX:_R, "_NOME", "string", NIL, NIL, NIL, "S", NIL, NIL):Text)
    ConOut(WSAdvValue(oX:_R, "_SUB", "SCHEMA", NIL, NIL, NIL, "O", NIL, NIL):_X:Text)
    ConOut(ValType(WSAdvValue(oX:_R, "_NAOHA", "string", NIL, NIL, NIL, "S", NIL, NIL)) + ValType(WSAdvValue(NIL, "_NOME")) + ValType(GetResources()))
Return
`)
	want := "Ana\n1\nUUU"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FWGetSX5(cTabela[, cChave]): {X5_FILIAL, X5_TABELA, X5_CHAVE (6), X5_DESCRI
// sem brancos} por chave; tabela sem itens {} (medido). FWX3Titulo(cCampo):
// X3_TITULO em 12 posições; campo em minúsculas ou inexistente "" (medido).
func TestL6stFWGetSX5X3Titulo(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aR := {}
    TCSqlExec("CREATE TABLE SX5 (X5_FILIAL TEXT, X5_TABELA TEXT, X5_CHAVE TEXT, X5_DESCRI TEXT, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI) VALUES ('  ','12','SP','SAO PAULO   '), ('  ','12','RJ','RIO'), ('  ','01','1','000001')")
    TCSqlExec("INSERT INTO SX5 (X5_FILIAL,X5_TABELA,X5_CHAVE,X5_DESCRI,D_E_L_E_T_) VALUES ('  ','12','MG','APAGADO','*')")
    TCSqlExec("CREATE TABLE SX3 (X3_CAMPO TEXT, X3_TITULO TEXT, X3_TAMANHO REAL, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX3 (X3_CAMPO,X3_TITULO,X3_TAMANHO) VALUES ('A1_COD','Codigo',6), ('A1_FILIAL','Filial',2)")
    aR := FWGetSX5("12")
    ConOut(cValToChar(Len(aR)) + "|[" + aR[1][1] + "][" + aR[1][2] + "][" + aR[1][3] + "][" + aR[1][4] + "]|" + aR[2][3])
    aR := FWGetSX5("12", "SP")
    ConOut(cValToChar(Len(aR)) + "|" + aR[1][4] + "|" + cValToChar(Len(FWGetSX5("ZZ"))))
    ConOut("[" + FWX3Titulo("A1_COD") + "][" + FWX3Titulo("a1_cod") + "][" + FWX3Titulo("ZZ_X") + "]")
Return
`)
	want := "2|[  ][12][RJ    ][RIO]|SP    \n1|SAO PAULO|0\n[Codigo      ][][]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// MenuDef/ViewDef do fonte resolvem antes das nativas (que só valem sem
// definição no fonte e devolvem Nil).
func TestL6stMenuDefDoFonte(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(Len(MenuDef())) + ViewDef())
Return

Static Function MenuDef()
Return {{"Incluir", "VIEWDEF.T", 0, 3, 0, NIL}}

Static Function ViewDef()
Return "V"
`)
	if out != "1V" {
		t.Fatalf("saida %q", out)
	}
}

// FieldBlock(cCampo)/FieldWBlock(cCampo, nArea): bloco que lê (sem
// argumento) e grava (com argumento) o campo (medido: ValType "B", Eval dá
// o valor do campo). OrdDescend() .F., RestInter() .T., FWRetIdiom()
// "pt-br", FWGetUserName(cId) o nome completo do usuário (medido).
func TestL6stFieldBlockEConstantes(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local bB := NIL
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, A1_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("CREATE TABLE SB1 (B1_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_COD, A1_NOME) VALUES ('000001', 'ANA')")
    DbSelectArea("SA1")
    DbGoTop()
    bB := FieldBlock("A1_NOME")
    ConOut(ValType(bB) + Eval(bB))
    DbSelectArea("SB1")
    bB := FieldWBlock("A1_COD", Select("SA1"))
    ConOut(ValType(bB) + Eval(bB) + Alias())
    ConOut(cValToChar(OrdDescend()) + cValToChar(RestInter()) + FWRetIdiom())
Return
`)
	want := "BANA\nB000001SB1\n.F..T.pt-br"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// FWX2Unico(cAlias): X2_UNICO sem brancos; alias fora do SX2 "" (medido).
func TestL6stFWX2Unico(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_MODO TEXT, X2_UNICO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ')")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_MODO,X2_UNICO) VALUES ('SA1','C','A1_FILIAL+A1_COD+A1_LOJA   ')")
    ConOut("[" + FWX2Unico("SA1") + "][" + FWX2Unico("ZZZ") + "]")
Return
`)
	if out != "[A1_FILIAL+A1_COD+A1_LOJA][]" {
		t.Fatalf("saida %q", out)
	}
}

// ProcName de Static Function em projeto (vários fontes) devolve só o nome
// (medido no Protheus: "HELPER"), sem a chave interna STATIC:<arq>:<nome>.
func TestL6stProcNameStaticEmProjeto(t *testing.T) {
	progA := compilarArq(t, "a.prw", `
User Function Main()
	Helper()
	Return Nil

Static Function Helper()
	ConOut(ProcName())
	Return Nil
`)
	progB := compilarArq(t, "b.prw", `
Static Function Helper()
	Return Nil
`)
	bc, err := compiler.CompileProject([]*ast.Program{progA, progB})
	if err != nil {
		t.Fatal(err)
	}
	v := NewVM(bc, false)
	var out strings.Builder
	v.SetOutputWriter(&out)
	if _, err := v.RunFunction("Main", nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "HELPER" {
		t.Fatalf("ProcName = %q, quer HELPER", got)
	}
}

// Sem SX2 (aplicação nativa do X-Polio, como o GEBAN) e sem filial ativa,
// FWxFilial segue a regra do próprio X-Polio, como até a 6.2.0: a filial em
// 6 posições (X2_FILIAL_COMPART), 6 brancos sem filial. A 6.3.0 passou a
// devolver brancos do tamanho de FWSizeFilial e o GEBAN deixou de achar as
// linhas gravadas com 6 brancos. xFilial fica com o tamanho da filial.
func TestL6stXFilialSemDicionarioSemFilial(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE GF3 (GF3_FILIAL TEXT)")
    ConOut("[" + FWxFilial("GF3") + "][" + xFilial("GF3") + "][" + FWxFilial() + "]")
Return
`)
	want := "[      ][  ][      ]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
