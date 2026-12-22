package vm

import (
	"os"
	"path/filepath"
	"runtime"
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
`, "2", "1", "A", "b", "U", "A", "2", "O", "U", "U", "O", "U", "U")
}

// TXMLManager: valores medidos no Protheus (sonda XP6SIS3/XP6SIS4).
func TestLeva6SisTXMLManagerDOM(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local oT := TXMLManager():New()
    Local cX := '<?xml version="1.0"?><raiz a="1"><it id="1">A</it><it id="2">B</it><x><y>Z</y></x></raiz>'
    ConOut(cValToChar(oT:Parse(cX)))
    ConOut("<" + oT:Error() + "><" + oT:Warning() + ">")
    ConOut(oT:cName + "|" + oT:cPath + "|" + oT:cText)
    ConOut(cValToChar(oT:DomChildCount()))
    ConOut(cValToChar(oT:DomHasChildNode()))
    ConOut(cValToChar(oT:DomChildNode()))
    ConOut(oT:cName + "|" + oT:cPath + "|" + oT:cText)
    ConOut(cValToChar(oT:DomHasPrevNode()))
    ConOut(cValToChar(oT:DomHasAtt()))
    ConOut(oT:DomGetAtt("id"))
    ConOut(oT:DomGetAttArray()[1][1] + "=" + oT:DomGetAttArray()[1][2])
    ConOut(cValToChar(Len(oT:DomGetChildArray())))
    ConOut(cValToChar(oT:DomNextNode()))
    ConOut(oT:cName + "|" + oT:cPath + "|" + oT:cText)
    ConOut(cValToChar(oT:DomNextNode()))
    ConOut(cValToChar(oT:DomNextNode()))
    ConOut(cValToChar(oT:DomHasNextNode()))
    ConOut(oT:cName + "|" + oT:cPath)
    ConOut(cValToChar(oT:DomPrevNode()))
    ConOut(oT:cPath)
    ConOut(cValToChar(oT:DomParentNode()))
    ConOut(cValToChar(oT:DomParentNode()))
    ConOut(oT:cName)
    ConOut(cValToChar(oT:Parse("<a><b></a>")))
    ConOut(cValToChar(oT:Parse("")))
Return
`, ".T.", "<><>", "raiz|/raiz|A", "3", ".T.", ".T.", "it|/raiz/it[1]|A", ".F.", ".T.", "1", "id=1", "0",
		".T.", "it|/raiz/it[2]|B", ".T.", ".F.", ".F.", "x|/raiz/x", ".T.", "/raiz/it[2]", ".T.", ".F.", "raiz", ".F.", ".F.")
}

func TestLeva6SisTXMLManagerXPath(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local oT := TXMLManager():New()
    Local cX := '<?xml version="1.0"?><raiz a="1"><it id="1">A</it><it id="2">B</it><x><y>Z</y></x></raiz>'
    oT:Parse(cX)
    ConOut(cValToChar(oT:XPathHasNode("/raiz")))
    ConOut(cValToChar(oT:XPathHasNode("/raiz/x/y")))
    ConOut(cValToChar(oT:XPathHasNode("/raiz/it")))
    ConOut(cValToChar(oT:XPathHasNode("/raiz/zz")))
    ConOut(cValToChar(oT:XPathHasNode("//y")))
    ConOut(oT:XPathGetNodeValue("//y"))
    ConOut(oT:XPathGetNodeValue("/raiz/it"))
    ConOut(oT:XPathGetNodeValue("/raiz/it[2]"))
    ConOut(oT:XPathGetNodeValue("/raiz/it[last()]"))
    ConOut(oT:XPathGetNodeValue("/raiz"))
    ConOut("<" + oT:XPathGetNodeValue("/raiz/@a") + ">")
    ConOut("<" + oT:XPathGetNodeValue("/raiz/zz") + ">")
    ConOut(cValToChar(oT:XPathChildCount("/raiz")))
    ConOut(cValToChar(oT:XPathChildCount("/raiz/it")))
    ConOut(cValToChar(oT:XPathChildCount("/raiz/zz")))
    ConOut(oT:XPathGetAtt("/raiz", "a"))
    ConOut(oT:XPathGetAtt("/raiz/it[2]", "id"))
    ConOut("<" + oT:XPathGetAtt("/raiz", "zz") + ">")
    ConOut(cValToChar(Len(oT:XPathGetAttArray("/raiz/it"))))
    ConOut(oT:XPathGetAttArray("/raiz")[1][1] + "=" + oT:XPathGetAttArray("/raiz")[1][2])
    ConOut(cValToChar(Len(oT:XPathGetChildArray("/raiz"))))
    ConOut(oT:XPathGetChildArray("/raiz")[1][1] + "|" + oT:XPathGetChildArray("/raiz")[1][2] + "|" + oT:XPathGetChildArray("/raiz")[1][3])
    ConOut(cValToChar(oT:XPathAddNode("/raiz/zz", "q", "")))
    ConOut(cValToChar(oT:XPathAddNode("/raiz/x", "w", "1")))
    ConOut(cValToChar(oT:XPathAddNode("/raiz/x", "w", "2")))
    ConOut(cValToChar(oT:XPathChildCount("/raiz/x")))
    ConOut(cValToChar(oT:XPathSetNode("/raiz/x/w", "w", "9")))
    ConOut(oT:XPathGetNodeValue("/raiz/x/w"))
    ConOut(cValToChar(oT:XPathAddNode("/raiz", "n:t", "")))
    ConOut(cValToChar(oT:XPathAddAtt("/raiz/x", "k", "v")))
    ConOut(cValToChar(oT:XPathSetAtt("/raiz/x", "k", "z")))
    ConOut(oT:XPathGetAtt("/raiz/x", "k"))
    ConOut(StrTran(oT:Save2String(), Chr(10), "\n"))
    ConOut(cValToChar(oT:XPathDelAtt("/raiz/x", "k")))
    ConOut(cValToChar(oT:XPathDelNode("/raiz/x")))
    ConOut(cValToChar(oT:XPathHasNode("/raiz/x")))
Return
`, ".T.", ".T.", ".F.", ".F.", ".T.", "Z", "A", "B", "B", "A", "<>", "<>", "3", "-1", "-1", "1", "2", "<>", "0", "a=1", "3",
		"it|/raiz/it[1]|A", ".F.", ".T.", ".T.", "3", ".F.", "1", ".T.", ".T.", ".T.", "z",
		`<?xml version="1.0"?>\n<raiz a="1"><it id="1">A</it><it id="2">B</it><x k="z"><y>Z</y><w>1</w><w>2</w></x><n:t/></raiz>\n`,
		".T.", ".T.", ".F.")
}

func TestLeva6SisTXMLManagerNamespace(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    Local oT := TXMLManager():New()
    oT:Parse('<a xmlns="urn:x"><b>1</b></a>')
    ConOut(cValToChar(oT:XPathHasNode("/a/b")))
    ConOut(cValToChar(oT:XPathRegisterNs("x", "urn:x")))
    ConOut(cValToChar(oT:XPathHasNode("/x:a/x:b")))
    ConOut(oT:XPathGetNodeValue("/x:a/x:b"))
    ConOut(cValToChar(Len(oT:XPathGetRootNsList())))
    ConOut(oT:XPathGetRootNsList()[1][1] + "|" + oT:XPathGetRootNsList()[1][2])
Return
`, ".F.", ".T.", ".T.", "1", "1", "xmlns|urn:x")
}

func TestLeva6SisExtractFileEPerfil(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    ConOut(ExtractFile("c:\dir\f.txt"))
    ConOut(ExtractFile("/a/b/c.txt"))
    ConOut("<" + ExtractFile("dir/") + ">")
    ConOut("<" + ExtractFile("") + ">")
    ConOut(ExtractFile("a/b\c.txt"))
    ConOut(ExtractFile("nome.ext"))
    ConOut(cValToChar(OpenProfile()))
    ConOut(cValToChar(FindProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME")))
    ConOut("<" + RetProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME") + ">")
    ConOut(cValToChar(WriteProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME", "000000", "PARAMSX1", "XPXX", "IMPRIME", "1")))
    ConOut(cValToChar(FindProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME")))
    ConOut("<" + RetProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME") + ">")
    ConOut(cValToChar(EraseProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME")))
    ConOut(cValToChar(FindProfDef("000000", "PARAMSX1", "XPXX", "IMPRIME")))
Return
`, "f.txt", "c.txt", "<>", "<>", "c.txt", "nome.ext", ".T.", ".F.", "<>", ".T.", ".T.", "<1>", ".T.", ".F.")
}

// Formula: código inexistente ou vazio devolve Nil (medido); existente executa
// o conteúdo de M4_FORMULA como macro (comportamento do framework).
func TestLeva6SisFormula(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    TCSqlExec("CREATE TABLE SM4 (M4_FILIAL TEXT, M4_CODIGO TEXT, M4_DESCR TEXT, M4_FORMULA TEXT, D_E_L_E_T_ TEXT, R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO SM4 VALUES ('  ', '001', 'x', '2 + 3', ' ', 1)")
    TCSqlExec("INSERT INTO SM4 VALUES ('  ', '002', 'x', '""Oi"" + "" mundo""', ' ', 2)")
    TCSqlExec("INSERT INTO SM4 VALUES ('  ', '003', 'x', '1', '*', 3)")
    ConOut(cValToChar(Formula("001")))
    ConOut(cValToChar(Formula("002")))
    ConOut(ValType(Formula("003")))
    ConOut(ValType(Formula("XXX")))
    ConOut(ValType(Formula("")))
Return
`, "5", "Oi mundo", "U", "U", "U")
}

// WsClassNew("Classe") instancia a classe pelo nome (como Classe():New());
// nome desconhecido devolve Nil (medido).
func TestLeva6SisWsClassNew(t *testing.T) {
	l6sisSaida(t, `
Class Pessoa
    Data cNome
    Method New() Constructor
EndClass
Method New() Class Pessoa
    ::cNome := "ana"
Return Self
User Function T()
    Local o := WsClassNew("Pessoa")
    ConOut(ValType(o))
    ConOut(o:cNome)
    ConOut(ValType(WsClassNew("NaoExisteXyz")))
Return
`, "O", "ana", "U")
}

// ExistIni(cCampo, lPad): .T. se o campo tem inicializador padrão (X3_RELACAO)
// no SX3. Medido: A1_MSBLQL, C5_NUM e C5_EMISSAO .T.; A1_COD, campo inexistente,
// Nil e minúsculas .F.
func TestLeva6SisExistIni(t *testing.T) {
	l6sisSaida(t, `
User Function T()
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_RELACAO TEXT, D_E_L_E_T_ TEXT)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1', 'A1_COD    ', '', ' ')")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1', 'A1_MSBLQL ', '""2""', ' ')")
    TCSqlExec("INSERT INTO SX3 VALUES ('SC5', 'C5_NUM    ', 'GetSXENum(""SC5"")', ' ')")
    TCSqlExec("INSERT INTO SX3 VALUES ('SC5', 'C5_EMISSAO', 'dDataBase', '*')")
    ConOut(cValToChar(ExistIni("A1_COD", .F.)))
    ConOut(cValToChar(ExistIni("A1_MSBLQL", .F.)))
    ConOut(cValToChar(ExistIni("C5_NUM")))
    ConOut(cValToChar(ExistIni("C5_EMISSAO", .F.)))
    ConOut(cValToChar(ExistIni("ZZZ_XX", .F.)))
    ConOut(cValToChar(ExistIni(Nil, .F.)))
Return
`, ".F.", ".T.", ".T.", ".F.", ".F.", ".F.")
}

// WaitRunSrv sem espera verifica o início do programa (inexistente = .F.) e
// o programa iniciado roda de fato e é colhido em segundo plano.
func TestLeva6SisWaitRunSrvSemEspera(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("usa sh")
	}
	saida := filepath.ToSlash(filepath.Join(t.TempDir(), "saida.txt"))
	l6sisSaida(t, `
User Function T()
    ConOut(cValToChar(WaitRunSrv("naoexiste_xyz_l6", .F., "")))
    ConOut(cValToChar(WaitRunSrv('sh -c "echo ok > `+saida+`"', .F., "")))
Return
`, ".F.", ".T.")
	l6srvBg.Wait()
	if b, err := os.ReadFile(saida); err != nil || strings.TrimSpace(string(b)) != "ok" {
		t.Fatalf("programa não rodou: %q %v", b, err)
	}
}
