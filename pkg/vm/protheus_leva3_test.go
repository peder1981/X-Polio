package vm

import (
	"os"
	"path/filepath"
	"testing"
)

// Begin Transaction / End Transaction / DisarmTransaction, com erro
// capturado fora e dentro do bloco, Return de dentro e aninhamento.
func TestLeva3Transacao(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oErr
    TCSqlExec("CREATE TABLE TT (X TEXT)")
    Begin Transaction
        TCSqlExec("INSERT INTO TT VALUES ('a')")
    End Transaction
    Begin Transaction
        TCSqlExec("INSERT INTO TT VALUES ('b')")
        DisarmTransaction()
    End Transaction
    Try
        Begin Transaction
            TCSqlExec("INSERT INTO TT VALUES ('c')")
            UserException("x")
        End Transaction
    Catch oErr
        ConOut("pegou:" + oErr:Description)
    EndTry
    Begin Transaction
        Grava("d")
    End Transaction
    ComReturn()
    Begin Transaction
        TCSqlExec("INSERT INTO TT VALUES ('f')")
        Try
            UserException("y")
        Catch oErr
        EndTry
    End Transaction
    ConOut(cValToChar(TCSqlQuery("SELECT GROUP_CONCAT(X, '') AS L FROM (SELECT X FROM TT ORDER BY X)")[1]:L))
Return

Static Function Grava(c)
    Begin Transaction
        TCSqlExec("INSERT INTO TT VALUES ('" + c + "')")
    End Transaction
Return

Static Function ComReturn()
    Begin Transaction
        TCSqlExec("INSERT INTO TT VALUES ('e')")
        Return
    End Transaction
Return
`)
	if want := "pegou:x\nadef"; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva3FuncoesSemTela(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(src, []byte("conteudo"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local aS
    Private aHeader := {{"Item", "C6_ITEM", "", 2, 0}, {"Qtd", "C6_QTD", "", 5, 0}}
    Private aCols := {{"01", 3, .F.}, {"02", 7, .F.}}
    Private n := 2
    Prep()
    TCSqlExec("ALTER TABLE SX3 ADD COLUMN X3_PICTURE TEXT")
    TCSqlExec("UPDATE SX3 SET X3_PICTURE = '@E 99,999' WHERE X3_CAMPO = 'ZZ1_QTD'")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)")
    TCSqlExec("INSERT INTO SIX VALUES ('ZZ1','1','ZZ1_FILIAL+ZZ1_COD')")
    DbSelectArea("ZZ1")
    DbSetOrder(1)
    ConOut(cValToChar(MsSeek("  000001")) + cValToChar(ZZ1->ZZ1_QTD) + cValToChar(ZZ1->(MsSeek("  999999"))))
    ConOut(FunName() + "|" + cValToChar(IsBlind()) + "|" + RetCodUsr())
    SetFunName("MATA410")
    ConOut(FunName())
    ConOut(RetTitle("ZZ1_COD") + "|" + GetSx3Cache("ZZ1_QTD", "X3_TIPO") + "|" + PesqPict("ZZ1", "ZZ1_QTD") + "|" + X3Picture("ZZ1_QTD"))
    ConOut(FormatIn("A/B/C", "/") + FormatIn("X", ";"))
    aS := Separa("a;b;;c", ";")
    ConOut(cValToChar(Len(aS)) + aS[3] + "|" + cValToChar(Len(Separa("a;b;;c", ";", .T.))))
    ConOut(cValToChar(__CopyFile("`+src+`", "`+filepath.Join(dir, "b.txt")+`")) + MemoRead("`+filepath.Join(dir, "b.txt")+`") + cValToChar(__CopyFile("`+filepath.Join(dir, "nao.txt")+`", "`+filepath.Join(dir, "c.txt")+`")))
    ConOut(cValToChar(GdFieldPos("C6_QTD")) + "|" + cValToChar(GdFieldGet("C6_QTD")) + "|" + GdFieldGet("C6_ITEM", 1))
    GdFieldPut("C6_QTD", 9, 1)
    ConOut(cValToChar(aCols[1][2]) + "|" + cValToChar(GdFieldPos("NAOHA")))
    aS := MsAdvSize()
    ConOut(cValToChar(Len(aS) >= 7 .And. aS[5] > aS[3] .And. aS[6] > aS[4]))
    RpcSetType(3)
    ConOut(cValToChar(RpcClearEnv()))
    ConOut(Soma1("000009") + Soma1("0099") + Soma1("1"))
Return
`)
	want := ".T.5.F.\nU_T|.T.|000000\nMATA410\nCodigo|N|@E 99,999|@E 99,999\n('A','B','C')('X')\n3c|4\n.T.conteudo.F.\n2|7|01\n9|0\n.T.\n.T.\n0000100100" + "2"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// MsExecAuto: o bloco roda com os argumentos; Help() em modo automático vai
// para o log (GetAutoGrLog/MostraErro) e liga lMsErroAuto.
func TestLeva3MsExecAuto(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aLog, cLog
    Private lMsErroAuto := .F.
    MsExecAuto({|a, n| Rotina(a, n)}, {"x"}, 3)
    ConOut(cValToChar(lMsErroAuto))
    MsExecAuto({|a, n| Rotina(a, n)}, {"erro"}, 4)
    aLog := GetAutoGrLog()
    ConOut(cValToChar(lMsErroAuto) + cValToChar(Len(aLog)) + "|" + aLog[1])
    AutoGrLog("extra")
    cLog := MostraErro()
    ConOut(cValToChar("CAMPO INVALIDO" $ cLog) + cValToChar("extra" $ cLog) + cValToChar(Len(GetAutoGrLog())))
Return

Static Function Rotina(aDados, nOpc)
    If aDados[1] == "erro"
        Help(" ", 1, "CAMPOINV", , "CAMPO INVALIDO", 1, 0)
        Return .F.
    EndIf
    ConOut("rodou " + aDados[1] + cValToChar(nOpc))
Return .T.
`)
	if want := "rodou x3\n.F.\n.T.1|CAMPO INVALIDO\n.T..T.0"; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// GetSXENum/ConfirmSX8/RollbackSX8: próximo número da tabela, sem repetir
// enquanto reservado; o devolvido volta a ser oferecido.
func TestLeva3GetSXENum(t *testing.T) {
	out := rodaComBanco(t, mvcFixture+`
User Function T()
    Local c1, c2, c3
    Prep()
    c1 := GetSXENum("ZZ1", "ZZ1_COD")
    c2 := GetSXENum("ZZ1", "ZZ1_COD")
    RollbackSX8()
    c3 := GetSXENum("ZZ1", "ZZ1_COD")
    ConfirmSX8()
    ConOut(c1 + "|" + c2 + "|" + c3)
Return
`)
	if want := "000002|000003|000003"; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
