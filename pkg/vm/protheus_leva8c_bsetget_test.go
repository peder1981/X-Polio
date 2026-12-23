package vm

import "testing"

// bSETGET(x) é resolvido pelo compilador do Protheus como
// {|u| If(PCount()==0, x, x := u)}: sem argumento lê, com argumento grava
// no próprio x (Local por referência, Private, campo, elemento, ::prop).
func TestLeva8cBSetGetLocalPrivate(t *testing.T) {
	out, err := rodaFonte8c(t, `
User Function Main()
  Local x := 1
  Local b := bSETGET(x)
  Private cP := "a"
  ConOut(Eval(b))
  Eval(b, 5)
  ConOut(x)
  Eval(b, Nil)
  ConOut(ValType(x))
  Muda(bSETGET(cP))
  ConOut(cP)
Return

Static Function Muda(bSet)
  ConOut(Eval(bSet))
  Eval(bSet, "b")
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "1\n5\nU\na\nb"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
}

func TestLeva8cBSetGetElementoPropriedade(t *testing.T) {
	out, err := rodaFonte8c(t, `
Class Caixa
  Data nValor
  Method New()
  Method Bloco()
EndClass

Method New() Class Caixa
  ::nValor := 10
Return Self

Method Bloco() Class Caixa
Return bSETGET(::nValor)

User Function Main()
  Local a := {1, {2, 3}}
  Local n := 2
  Local b := bSETGET(a[2][n])
  Local o := Caixa():New()
  Local bp := o:Bloco()
  ConOut(Eval(b))
  Eval(b, 30)
  ConOut(a[2][2])
  ConOut(Eval(bp))
  Eval(bp, 11)
  ConOut(o:nValor)
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "3\n30\n10\n11"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
}

func TestLeva8cBSetGetCampo(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
  Local b
  TCSqlExec("CREATE TABLE ZZ1 (ZZ1_COD CHAR(3), ZZ1_NOME CHAR(10), D_E_L_E_T_ CHAR(1), R_E_C_N_O_ INTEGER)")
  TCSqlExec("INSERT INTO ZZ1 VALUES ('001','ANTES',' ',1)")
  DbUseArea(.T., "TOPCONN", "ZZ1", "ZZ1", .T., .F.)
  ZZ1->(DbGoTop())
  b := bSETGET(ZZ1->ZZ1_NOME)
  ConOut(AllTrim(Eval(b)))
  RecLock("ZZ1", .F.)
  Eval(b, "DEPOIS")
  MsUnlock()
  ConOut(AllTrim(ZZ1->ZZ1_NOME))
Return
`)
	if want := "ANTES\nDEPOIS"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
}
