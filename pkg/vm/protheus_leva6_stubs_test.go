package vm

import "testing"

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
