package vm

import "testing"

// Medido no Protheus (Docker, 22/12/2026): nome de função vale pelos 10
// primeiros caracteres (U_XP6NOMELOXX chama U_XP6NOMELONGO; GetSx3CachXYZ
// chama GetSx3Cache; FindFunction("DBSELECTAREAZZ") = .T.) e algumas
// internas aceitam abreviação própria (Spac, StrZ, Uppe, Recn, Tran, Repli,
// DbClearInd, FT_FLastre, MakeSqlExp), mas não todas (AllT, Empt, StrT).
func TestLeva6NomeDezCaracteres(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(U_XP6NOMELOXX())
    ConOut(U_XP6NOMELO())
    ConOut(cValToChar(FindFunction("U_XP6NOMEL")))
    ConOut(cValToChar(FindFunction("DBSELECTAREAZZ")))
    ConOut(cValToChar(FindFunction("ALLT")))
    ConOut(cValToChar(&("U_XP6NOMELOZZ()")))
Return

User Function XP6NOMELONGO()
Return "longo"
`)
	if out != "longo\nlongo\n.T.\n.T.\n.F.\nlongo" {
		t.Fatalf("obtido %q", out)
	}
}

func TestLeva6NomeAbreviacoes(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut("[" + Spac(3) + "]")
    ConOut(StrZ(1, 3))
    ConOut(Uppe("a"))
    ConOut(Tran(1, "9"))
    ConOut(Repli("a", 3))
    ConOut(cValToChar(FindFunction("SPAC")))
Return
`)
	if out != "[   ]\n001\nA\n1\naaa\n.T." {
		t.Fatalf("obtido %q", out)
	}
}

// Função inexistente: no Protheus o erro é capturável e diz
// "InterFunctionCall: cannot find function X in AppMap" (medido).
func TestLeva6FuncaoInexistenteCapturavel(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oE
    Local bOld := ErrorBlock({|e| Break(e)})
    Begin Sequence
        NaoExisteXyz(1)
    Recover Using oE
        ConOut("A " + oE:Description)
    End Sequence
    Try
        &("NaoExisteAbc()")
    Catch oE
        ConOut("B " + oE:Description)
    EndTry
Return
`)
	want := "A InterFunctionCall: cannot find function NAOEXISTEXYZ in AppMap\nB InterFunctionCall: cannot find function NAOEXISTEABC in AppMap"
	if out != want {
		t.Fatalf("obtido %q", out)
	}
}

// Uma função do fonte com o mesmo prefixo de 10 letras não pode capturar a
// chamada a uma nativa de nome exato (GetNextAlias), nem uma User Function
// ser alcançada sem U_ pelo nome truncado.
func TestLeva6NomeDezNaoSequestraNativa(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(Left(GetNextAlias(), 3) + "|" + U_GETNEXTALIAS9())
Return

User Function GetNextAliasZ()
Return "HIJACK"

Static Function GetNextAliasX()
Return "HIJACK2"
`)
	if out != "XPA|HIJACK" {
		t.Fatalf("obtido %q", out)
	}
}
