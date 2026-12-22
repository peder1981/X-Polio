package vm

import "testing"

// LockByName: mutex nomeado por servidor (o Protheus trava por AppServer;
// no X-Polio, por processo). A mesma execução retrava; outra não.
func TestLeva5LockByName(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    ConOut(cValToChar(LockByName("ROTINA", .F., .F., .T.)) + cValToChar(LockByName("ROTINA", .F., .F., .T.)))
    UnLockByName("ROTINA", .F., .F., .T.)
    ConOut(cValToChar(LockByName("ROTINA", .F., .F.)))
    UnLockByName("ROTINA", .F., .F.)
Return
`)
	if out != ".T..T.\n.T." {
		t.Fatalf("saida %q", out)
	}
	a, b := new(int), new(int)
	if !tryNameLock("K", a) || tryNameLock("K", b) || !tryNameLock("K", a) {
		t.Fatal("outro dono não pode pegar a trava")
	}
	releaseNameLock("K", b) // quem não é dono não solta
	if tryNameLock("K", b) {
		t.Fatal("soltou a trava de outro dono")
	}
	releaseNameLock("K", a)
	if !tryNameLock("K", b) {
		t.Fatal("trava livre deveria ser pega")
	}
	releaseNameLock("K", b)
}

// MSMM grava o memo no SYP em pedaços, guarda a chave no campo e lê de volta.
func TestLeva5MSMM(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cTxt := "primeira linha do memo" + Chr(13) + Chr(10) + "segunda"
    Local cChave := ""
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SYP','YP_CHAVE','C',6,0), ('SA1','A1_COD','C',6,0)")
    TCSqlExec("CREATE TABLE SYP (YP_FILIAL TEXT, YP_CHAVE TEXT, YP_SEQ TEXT, YP_TEXTO TEXT, YP_CAMPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY, R_E_C_D_E_L_ INTEGER DEFAULT 0)")
    TCSqlExec("CREATE TABLE ZZM (ZZ_COD TEXT, ZZ_MEMO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZM (ZZ_COD, ZZ_MEMO) VALUES ('1', '      ')")
    DbUseArea(.T., "TOPCONN", "ZZM", "ZZM", .T., .F.)
    MSMM(, 10, , cTxt, 1, , , "ZZM", "ZZ_MEMO")
    cChave := ZZM->ZZ_MEMO
    ConOut(cValToChar(!Empty(cChave)) + cValToChar(MSMM(cChave) == cTxt) + cValToChar(MSMM(cChave, , , , 3) == cTxt))
    ConOut(MSMM(cChave, 10, 2))
    MSMM(cChave, 10, , "novo", 1)
    ConOut(MSMM(cChave))
    MSMM(cChave, , , , 2)
    ConOut("[" + MSMM(cChave) + "]")
Return
`)
	if out != ".T..T..T.\nlinha do  \nnovo\n[]" {
		t.Fatalf("saida %q", out)
	}
}

// GetSX8Num é o mesmo controle do GetSXENum.
func TestLeva5GetSX8Num(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local c1, c2
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SYP','YP_CHAVE','C',6,0), ('SA1','A1_COD','C',6,0)")
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    c1 := GetSX8Num("SA1", "A1_COD")
    ConfirmSX8()
    c2 := GetSX8Num("SA1", "A1_COD")
    ConfirmSX8()
    ConOut(ValType(c1) + cValToChar(c1 != c2))
Return
`)
	if out != "C.T." {
		t.Fatalf("saida %q", out)
	}
}

// MultLock: .T. só se todas as chaves existem.
func TestLeva5MultLock(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE ZZL (ZZ_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZL (ZZ_COD) VALUES ('A'), ('B')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('ZZL','1','ZZ_COD')")
    DbUseArea(.T., "TOPCONN", "ZZL", "ZZL", .T., .F.)
    ConOut(cValToChar(MultLock("ZZL", {"A", "B"}, 1)))
    ZZL->(MsUnlock())
    ConOut(cValToChar(MultLock("ZZL", {"A", "X"}, 1)))
Return
`)
	if out != ".T.\n.F." {
		t.Fatalf("saida %q", out)
	}
}

// Filial em branco: no Oracle RTRIM('  ') é NULL, então a comparação não
// pode ser RTRIM(col) = ”.
func TestLeva5SqlEqTrimBranco(t *testing.T) {
	c, a := sqlEqTrim("B1_FILIAL", "  ")
	if c != "(RTRIM(B1_FILIAL) IS NULL OR RTRIM(B1_FILIAL) = '')" || len(a) != 0 {
		t.Fatalf("%q %v", c, a)
	}
	c, a = sqlEqTrim("B1_COD", " P1 ")
	if c != "RTRIM(B1_COD) = ?" || a[0] != "P1" {
		t.Fatalf("%q %v", c, a)
	}
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE SRA (RA_FILIAL TEXT, RA_MAT TEXT, RA_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SRA (RA_FILIAL, RA_MAT, RA_NOME) VALUES ('  ', '000001', 'FULANO   ')")
    ConOut(DescFun("000001", "  ") + "|" + DescFun("000001  ", ""))
Return
`)
	if out != "FULANO|FULANO" {
		t.Fatalf("saida %q", out)
	}
}
