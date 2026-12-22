package vm

import "testing"

// Valores esperados medidos no Protheus real (sondas XP6DS1..XP6DSA).

func TestLeva6bDicsisPswEncript(t *testing.T) {
	out := rodaComBanco(t, `
Static Function Hx(c)
    Local cR := ""
    Local nI := 0
    For nI := 1 To Len(c)
        cR += cValToChar(Asc(SubStr(c,nI,1))) + "."
    Next
Return cR
User Function T()
    ConOut(Hx(PswEncript("abc",0)))
    ConOut(Hx(PswEncript("abc",1)))
    ConOut(Hx(PswEncript("abc")))
    ConOut(Hx(PswEncript("abc",0.5)))
    ConOut(Hx(PswEncript("senha123",1)))
    ConOut(Hx(PswEncript(PswEncript("abc",1),0)))
    ConOut(Hx(PswEncript(Chr(1)+Chr(13)+Chr(14)+Chr(15),0)))
    ConOut("[" + PswEncript("",1) + "]")
Return
`)
	want := "219.218.217.\n221.220.219.\n219.218.217.\n221.220.219.\n173.172.171.219.226.232.223.237.\n97.98.99.\n" +
		"135.134.13.1.\n[]"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}

func TestLeva6bDicsisSimples(t *testing.T) {
	out := rodaComBanco(t, `
Static Function Sh(x)
    Local cT := ValType(x)
Return If(cT=="C","["+x+"]",If(cT=="A","A"+cValToChar(Len(x)),If(cT=="U","NIL",cValToChar(x))))
User Function T()
    ConOut(Sh(Zero(5,3)) + Sh(Zero()) + Sh(FWHasMVC()) + Sh(SetAPilha()) + Sh(GetMarkBrow()) + Sh(MakeAdvplExpr("A1_COD")))
    ConOut(Sh({__Ap5NoMV(.T.),__Ap5NoMV(.T.),__Ap5NoMV(),__Ap5NoMV(.F.),__Ap5NoMV(),__Ap5NoMV(.T.),__Ap5NoMV(Nil),__Ap5NoMV(1),__Ap5NoMV()}[9]))
    ConOut(Sh(ThisMark()) + Sh(ThisMark("ab")) + Sh(ThisMark(Nil)) + Sh(ThisMark(1)) + Sh(ThisInv("x")))
    ConOut(Sh(EasyEntryPoint("")) + Sh(EasyEntryPoint("ZZNAOEXISTE")) + Sh(EasyEntryPoint("T")) + Sh(EasyEntryPoint(" t ")))
    ConOut(Sh(Len(AConfig())) + Sh(AConfig()[1]) + Sh(Len(AConfig()[14])) + Sh(AConfig()[16]))
    ConOut(Sh(Ap5GetHelp("A1_NOME")) + Sh(Ap5GetHelp()))
    ConOut(Sh(FWLoadBrw("XNAOEXISTE")))
Return
`)
	want := "0" + "0" + ".T." + "NIL" + "NIL" + "NIL" +
		"\n1\n[][ab][ab][]NIL\n.T..F..T..T.\n29[********************]5.T.\n[][]\nNIL"
	want = "00.T.NILNILNIL\n1\n[][ab][ab][]NIL\n.T..F..T..T.\n29[********************]5.T.\n[][]\nNIL"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}

func TestLeva6bDicsisFilNameAdmin(t *testing.T) {
	out := rodaComBanco(t, leva6UsuarioBase+`
User Function T()
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Base6U()
    ConOut("[" + FWFilName("99","01") + "][" + FWFilName("99","") + "][" + FWFilName("99","0") + "][" + FWFilName("99","02") + "][" + FWFilName("9","01") + "][" + FWFilName("99"," 1") + "]")
    ConOut(cValToChar(PswAdmin(,,"000000")) + cValToChar(PswAdmin(,,"000002")) + cValToChar(PswAdmin(,,"000005")) + cValToChar(PswAdmin(,,"zzzzzz")) + cValToChar(PswAdmin("peder")))
Return
`)
	want := "[MATRIZ][MATRIZ][MATRIZ][][][]\n00120" // 000005 sem grupo: não administrador (1); inexistente 2; login sem senha 2
	want = "[MATRIZ][MATRIZ][MATRIZ][][][]\n00122"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}

func TestLeva6bDicsisSixX1(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, DESCRICAO TEXT, DESCSPA TEXT, DESCENG TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX VALUES ('SA1','1','Codigo + Loja','Codigo + Tienda','Code + Branch',1)")
    TCSqlExec("CREATE TABLE SX1 (X1_GRUPO TEXT, X1_ORDEM TEXT, X1_PERGUNT TEXT, X1_PERSPA TEXT, X1_PERENG TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX1 VALUES ('G','01','Item 001 ?','Item 001 ?','Item 001 ?',1)")
    dbUseArea(.T.,"TOPCONN","SIX","SIX",.T.)
    dbUseArea(.T.,"TOPCONN","SX1","SX1",.T.)
    SIX->(DbGoTop())
    SX1->(DbGoTop())
    ConOut("[" + SIXDescricao() + "]" + cValToChar(Len(SIXDescricao())))
    ConOut("[" + X1Pergunt() + "]" + cValToChar(Len(X1Pergunt())))
Return
`)
	want := "[Codigo + Loja" + "                                                         ]70\n[Item 001 ?                    ]30"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}
