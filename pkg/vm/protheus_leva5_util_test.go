package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLeva5UtilJsonSerialize(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local o := JsonObject():New()
    o["a"] := 1
    ConOut(FWJsonSerialize({1,"a",.T.,Nil,SToD("20260215")}))
    ConOut(FWJsonSerialize(o))
    ConOut(FWJsonSerialize({2.5, {"x"}}))
Return
`)
	want := "[1,\"a\",true,null,\"Date(1771113600000)\"]\n{\"a\":1}\n[2.5,[\"x\"]]"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva5UtilArquivos(t *testing.T) {
	base := t.TempDir()
	d := filepath.ToSlash(filepath.Join(base, "a", "b", "c"))
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(FWMakeDir("`+d+`")))
    ConOut(cValToChar(MontaDir("`+d+`/d")))
    ConOut(cValToChar(FWFilExist("`+d+`/x.txt")))
    nH := MsFCreate("`+d+`/x.txt")
    FClose(nH)
    ConOut(cValToChar(FWFilExist("`+d+`/x.txt")))
    ConOut(cValToChar(FWFilExist("`+d+`")))
Return
`)
	if out != ".T.\n.T.\n.F.\n.T.\n.F." {
		t.Fatalf("saida %q", out)
	}
	if st, err := os.Stat(filepath.Join(base, "a", "b", "c", "d")); err != nil || !st.IsDir() {
		t.Fatal("pasta nao criada")
	}
}

func TestLeva5UtilAmbiente(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(GetRemoteType()))
    ConOut(cValToChar(LastKey()))
    ConOut(GetVersao(.F.))
    ConOut(Right(GetVersao(), 3))
    ConOut(cValToChar(ExistFunc("STRTRAN")) + cValToChar(ExistFunc("U_XPTO")) + cValToChar(ExistFunc("NAOEXISTE")) + cValToChar(ExistFunc("XPTO")))
    ConOut(cValToChar(MsgNoYes("ok?")))
    ConOut(cValToChar(Len(GetUserInfo())))
Return
User Function XPTO()
Return 1
`)
	want := "-1\n0\n12\nP12\n.T..T..F..T.\n.F.\n1"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

func TestLeva5UtilApMsg(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ApMsgInfo("a")
    ApMsgAlert("b")
    ApMsgStop("c")
Return
`)
	if strings.Contains(out, "erro") {
		t.Fatal(out)
	}
}

func TestLeva5UtilProfString(t *testing.T) {
	t.Setenv("ADVPP_PROFILE_DIR", t.TempDir())
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(FWWriteProfString("SEC", "chave", "valor", "meu.ini")))
    ConOut(FWGetProfString("SEC", "chave", "padrao", "meu.ini"))
    ConOut(FWGetProfString("SEC", "outra", "padrao", "meu.ini"))
Return
`)
	if out != ".T.\nvalor\npadrao" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva5UtilDescFunConvUm(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SRA (RA_FILIAL TEXT, RA_MAT TEXT, RA_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SRA (RA_FILIAL, RA_MAT, RA_NOME) VALUES ('01','000001','MARIA SILVA')")
    TCSqlExec("CREATE TABLE SB1 (B1_FILIAL TEXT, B1_COD TEXT, B1_CONV REAL, B1_TIPCONV TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SB1 (B1_FILIAL, B1_COD, B1_CONV, B1_TIPCONV) VALUES ('" + FWxFilial("SB1") + "','P1',10,'M'), ('" + FWxFilial("SB1") + "','P2',4,'D')")
    ConOut(DescFun("000001", "01"))
    ConOut("[" + DescFun("999999", "01") + "]")
    ConOut(cValToChar(ConvUm("P1", 3, 0, 2)))
    ConOut(cValToChar(ConvUm("P1", 0, 30, 1)))
    ConOut(cValToChar(ConvUm("P2", 8, 0, 2)))
    ConOut(cValToChar(ConvUm("P2", 0, 2, 1)))
    ConOut(cValToChar(ConvUm("NAO", 3, 0, 2)))
Return
`)
	want := "MARIA SILVA\n[** Nao Cadastrado **]\n30\n3\n2\n8\n0"
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}
