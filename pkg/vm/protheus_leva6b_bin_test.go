package vm

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
	"path/filepath"
)

func TestLeva6bBinSPF(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local k1 := ""
    Local k2 := ""
    Local k3 := ""
    Local cM := ""
    ConOut(cValToChar(SPF_CanOpen("XPT1.SPF")))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "a", 1)))
    ConOut(cValToChar(SPF_GoTop("XPT1.SPF", 0)))
    ConOut(cValToChar(SPF_GoTop("XPT1.SPF", 1)))
    ConOut(cValToChar(SPF_Insert("XPT1.SPF", "ka", "kb", "kc", "memo1")))
    ConOut(cValToChar(SPF_Insert("XPT1.SPF", "zz", "yy", "xx", "memo2")))
    ConOut(cValToChar(SPF_CanOpen("xpt1.spf")))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "yy", 2)))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "nao", 1)))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "ka", 4)))
    ConOut(cValToChar(SPF_GoTop("XPT1.SPF", 1)))
    ConOut(cValToChar(SPF_GetFields("XPT1.SPF", 2, @k1, @k2, @k3, @cM)) + k1 + k2 + k3 + cM)
    ConOut(cValToChar(SPF_Update("XPT1.SPF", 2, "n1", "n2", "n3", "m9")))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "n2", 2)))
    ConOut(cValToChar(SPF_Delete("XPT1.SPF", 2)))
    ConOut(cValToChar(SPF_Seek("XPT1.SPF", "n2", 2)))
    ConOut(cValToChar(SPF_Close("XPT1.SPF")))
    ConOut(cValToChar(SPF_Close("nao.spf")))
Return
`)
	esperado := "-1\n-1\n-1\n0\n1\n2\n0\n2\n-1\n-1\n1\n0zzyyxxmemo2\n2\n2\n0\n-1\n0\n0"
	if out != esperado {
		t.Fatalf("saída %q, esperado %q", out, esperado)
	}
}

func TestLeva6bBinJobInfoSysErr(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local a := JobInfo()
    Local b := SysErrorBlock()
    Local b2 := {|e| 1}
    ConOut(ValType(a) + cValToChar(Len(a)) + ValType(a[1]) + cValToChar(Len(a[1])))
    ConOut(ValType(b))
    ConOut(ValType(SysErrorBlock(b2)))
    ConOut(cValToChar(SysErrorBlock() == b2))
Return
`)
	if out != "A1A7\nB\nB\n.T." {
		t.Fatalf("saída %q", out)
	}
}

func TestLeva6bBinQuit(t *testing.T) {
	eng, _ := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	defer eng.Close()
	v := NewVM(compilarPrg(t, `
User Function T()
    ConOut("antes")
    __Quit()
    ConOut("depois")
Return
`), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	_, err := v.Run()
	if !errors.Is(err, ErrQuit) || strings.TrimSpace(out.String()) != "antes" {
		t.Fatalf("err=%v saída %q", err, out.String())
	}
}

func TestLeva6bBinDbApp(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oE := Nil
    TCSqlExec("CREATE TABLE xpa (a TEXT, b INTEGER)")
    TCSqlExec("CREATE TABLE xpb (a TEXT, b INTEGER)")
    TCSqlExec("INSERT INTO xpa VALUES ('x', 1)")
    TCSqlExec("INSERT INTO xpa VALUES ('y', 2)")
    TCSqlExec("INSERT INTO xpb VALUES ('z', 3)")
    Try
        __DbApp("xpa.dbf")
    Catch oE
        ConOut("sem area")
    EndTry
    DbUseArea(.T., "SQLITE", "xpb", "xpb", .F., .F.)
    __DbApp("xpa.dbf")
    DbUseArea(.T., "SQLITE", "xpb", "xpc", .F., .F.)
    ConOut(cValToChar(xpc->(RecCount())))
Return
`)
	if out != "sem area\n3" {
		t.Fatalf("saída %q", out)
	}
}
