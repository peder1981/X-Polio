package vm

import "testing"

// ALIAS->&(expr) / ALIAS->&cVar: o nome do campo vem de uma macro. Antes a
// macro era descartada pelo parser: a leitura dava NIL e a gravação se perdia.
func TestLeva8a3CampoPorMacroLeituraGravacao(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Local cCampo := "ZA_NOME"
    Local cAlias := "ZZA"
    Local aStru := {{"ZA_QTD", "N"}}
    Local nY := 1
    Prep()
    DbGoTo(2)
    ConOut(ZZA->&(cCampo))
    ConOut((cAlias)->&(cCampo))
    ConOut(ZZA->&cCampo.)
    ConOut((cAlias)->&("ZA_" + "COD"))
    RecLock("ZZA", .F.)
    ZZA->&(aStru[nY][1]) := 77
    (cAlias)->&(cCampo) := "novo"
    MsUnlock()
    ConOut(cValToChar(ZZA->ZA_QTD) + ZZA->ZA_NOME)
    REPLACE (cAlias)->&(cCampo) WITH "rep"
    ConOut(ZZA->ZA_NOME)
    REPLACE ZZA->&cCampo WITH "rep2"
    ConOut(ZZA->ZA_NOME)
    ConOut(&(cAlias + "->" + cCampo))
    &(cAlias + "->" + cCampo) := "mac"
    ConOut(ZZA->ZA_NOME)
    FieldPut(FieldPos(cCampo), "fp")
    ConOut(FieldGet(FieldPos(cCampo)))
Return
`+l8aPrep, "dois\ndois\ndois\nB\n77novo\nrep\nrep2\nrep2\nmac\nfp")
}

// M->&(cVar) e &cVar := x gravam na variável de memória.
func TestLeva8a3MemvarPorMacro(t *testing.T) {
	saida := rodaComBanco(t, `
User Function T()
    Local cVar := "XPV_A"
    Private XPV_A := 1
    M->&(cVar) := 5
    ConOut(cValToChar(XPV_A))
    ConOut(cValToChar(M->&(cVar)))
    &cVar := 6
    ConOut(cValToChar(XPV_A))
    &(cVar) += 1
    ConOut(cValToChar(M->&cVar.))
Return
`)
	if saida != "5\n5\n6\n7" {
		t.Fatalf("obtido %q", saida)
	}
}

// DbSeek(k) sem sucesso deixa a área em EOF (Found() .F.), com ou sem índice
// conhecido, como o comando SEEK.
func TestLeva8a3DbSeekMissEOF(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbGoTo(2)
    ConOut(cValToChar(DbSeek("ZZZ")) + cValToChar(Eof()) + cValToChar(Found()))
    DbGoTo(2)
    INDEX ON ZA_COD TO tmpidx
    DbGoTo(2)
    ConOut(cValToChar(DbSeek("Q")) + cValToChar(Eof()))
    ConOut(cValToChar(DbSeek("C")) + ZZA->ZA_COD + cValToChar(Eof()))
    ConOut(cValToChar(ZZA->(DbSeek("X"))) + cValToChar(ZZA->(Eof())))
Return
`+l8aPrep, ".F..T..F.\n.F..T.\n.T.C.F.\n.F..T.")
}
