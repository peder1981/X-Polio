package vm

import (
	"strings"
	"testing"
	"time"
)

// Valores medidos no Protheus real (sondas XP6SIS1/XP6SIS2/XP6SIS3).

func l6sisSaida(t *testing.T, src string, esperado ...string) {
	t.Helper()
	out := rodaComBanco(t, src)
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

func TestLeva6SisGlbLockEClear(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    ConOut(cValToChar(GlbLock()))
    ConOut(cValToChar(GlbLock()))
    ConOut(cValToChar(GlbUnlock()))
    ConOut(cValToChar(GlbUnlock()))
    PutGlbValue("GA1", "a")
    PutGlbValue("GA2", "b")
    PutGlbValue("GB1", "c")
    PutGlbVars("GM1", 1, "x")
    ConOut(cValToChar(ClearGlbValue("GA*")))
    ConOut("<" + GetGlbValue("GA1") + ">")
    ConOut(cValToChar(ClearGlbValue("gb1")))
    ConOut(cValToChar(ClearGlbValue("GB1")))
    ConOut("<" + GetGlbValue("GB1") + ">")
    ConOut(cValToChar(ClearGlbValue("GM1")))
    ConOut(cValToChar(ClearGlbValue("GZ")))
Return
`, ".T.", ".T.", ".T.", ".F.", "2", "<>", "0", "1", "<>", "1", "0")
}

func TestLeva6SisConstantes(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    ConOut(cValToChar(IsTelnet()))
    ConOut(cValToChar(IsSecure()))
    ConOut(cValToChar(IsPlugin()))
    ConOut("<" + GetWebJob() + ">")
    ConOut(cValToChar(FwGetRunSchedule()))
    ConOut(ValType(RpcDisconnect()))
Return
`, ".F.", ".F.", ".F.", "<>", ".F.", "U")
}

func TestLeva6SisWaitRunSrv(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    ConOut(cValToChar(WaitRunSrv("naoexiste_xyz_l6", .T., "")))
    ConOut(cValToChar(WaitRunSrv("", .T., "")))
Return
`, ".F.", ".T.")
}

// GlbLock entre VMs do mesmo conjunto de globais: a segunda espera a liberação.
func TestLeva6SisGlbLockEntreVMs(t *testing.T) {
	v1 := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v2 := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v1.compartilhaGlobais(v2)
	if r, _ := v1.natives["GLBLOCK"].Fn(nil); !r.IsTruthy() {
		t.Fatal("v1 deveria obter a trava")
	}
	got := make(chan bool, 1)
	go func() {
		r, _ := v2.natives["GLBLOCK"].Fn(nil)
		got <- r.IsTruthy()
	}()
	select {
	case <-got:
		t.Fatal("v2 não deveria obter a trava enquanto v1 a segura")
	case <-time.After(200 * time.Millisecond):
	}
	if r, _ := v2.natives["GLBUNLOCK"].Fn(nil); r.IsTruthy() {
		t.Fatal("v2 não é dona: GlbUnlock deveria ser .F.")
	}
	v1.natives["GLBUNLOCK"].Fn(nil)
	select {
	case ok := <-got:
		if !ok {
			t.Fatal("v2 deveria obter a trava após a liberação")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("v2 não acordou após a liberação")
	}
}

func TestLeva6SisDiversos(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    ConOut(GetSpName("FIN002", "10"))
    ConOut(GetSpName("FIN002", "10", ""))
    ConOut(GetSpName("", ""))
    ConOut(cValToChar(KillApp()))
    ConOut(ValType(DelClassIntf()))
    ConOut("<" + fMakeLog({}, {}, "X", "") + ">")
    ConOut(ValType(ProcLogIni({}, "FINR130")))
    ConOut(ValType(ProcLogAtu("INICIO")))
    ConOut(cValToChar(DisarmTransactions()))
Return
`, "FIN002_10", "FIN002_10", "_", ".F.", "U", "<>", "U", "U", ".T.")
}

// XmlChildCount/XmlGetChild/XmlChildEx: medido com <raiz a="1"><it/><it/><x/></raiz>
// (atributo conta como filho; repetidos formam um filho só, que é array).
func TestLeva6SisXmlFilhos(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local oX := XmlParser('<raiz><it>A</it><it>B</it><x><y>Z</y></x></raiz>', "_", "", "")
    ConOut(cValToChar(XmlChildCount(oX:_RAIZ)))
    ConOut(cValToChar(XmlChildCount(oX)))
    ConOut(ValType(XmlGetChild(oX:_RAIZ, 1)))
    ConOut(XmlGetChild(XmlParser('<r><a>1</a><b>2</b></r>', "_", "", ""):_R, 2):REALNAME)
    ConOut(ValType(XmlGetChild(oX:_RAIZ, 9)))
    ConOut(ValType(XmlChildEx(oX:_RAIZ, "_IT")))
    ConOut(cValToChar(Len(XmlChildEx(oX:_RAIZ, "_IT"))))
    ConOut(ValType(XmlChildEx(oX:_RAIZ, "_X")))
    ConOut(ValType(XmlChildEx(oX:_RAIZ, "_ZZ")))
    ConOut(ValType(XmlChildEx(oX:_RAIZ, "_x")))
    ConOut(ValType(XmlChildEx(oX, "_RAIZ")))
    ConOut(ValType(XmlChildEx(Nil, "_RAIZ")))
    ConOut(ValType(XmlChildEx("abc", "_RAIZ")))
Return
`, "2", "1", "O", "b", "U", "A", "2", "O", "U", "U", "O", "U", "U")
}
