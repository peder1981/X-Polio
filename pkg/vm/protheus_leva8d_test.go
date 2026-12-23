package vm

import (
	"path/filepath"
	"strings"
	"testing"
)

// Medido no Protheus (AppServer 7.00.210324P): método inexistente dá
// "Cannot find method CLASSE:METODO" (GenCode 13, SubCode 0) e atributo
// inexistente, na leitura ou na gravação, "invalid property NOME"
// (GenCode 14, SubCode 0). Os dois são capturáveis.
const leva8dClasse = `
Class XPC4
	Data cNome
	Method New() Constructor
	Method Usa()
EndClass
Method New() Class XPC4
	::cNome := "a"
Return Self
Method Usa() Class XPC4
Return ::cNome

Class XPC5 From XPC4
	Data nIdade
	Method New() Constructor
EndClass
Method New() Class XPC5
	_Super:New()
Return Self
`

func leva8dRoda(t *testing.T, corpo string) string {
	t.Helper()
	_, out, err := rodaPrg(t, leva8dClasse+corpo)
	if err != nil {
		t.Fatalf("erro: %v\nsaída: %s", err, out)
	}
	return strings.TrimSpace(out)
}

func TestLeva8dMetodoInexistenteBeginSequence(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local o := XPC4():New()
	Local oJ := JsonObject():New()
	Local bOld := ErrorBlock({|e| Break(e)})
	Local e
	Begin Sequence
		o:NaoExiste(1)
		ConOut("nao deu erro")
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode) + "|" + cValToChar(e:SubCode))
	End Sequence
	Begin Sequence
		oJ:NaoExiste()
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode) + "|" + cValToChar(e:SubCode))
	End Sequence
	ErrorBlock(bOld)
Return
`)
	want := "Cannot find method XPC4:NAOEXISTE|13|0\nCannot find method JSONOBJECT:NAOEXISTE|13|0"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

func TestLeva8dMetodoInexistenteTryCatch(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local o := XPC5():New()
	Local oErr
	Try
		o:Usa()
		o:Inexistente()
	Catch oErr
		ConOut(oErr:Description + "|" + cValToChar(oErr:GenCode))
	EndTry
Return
`)
	if out != "Cannot find method XPC5:INEXISTENTE|13" {
		t.Fatalf("obtido %q", out)
	}
}

func TestLeva8dAtributoInexistente(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local o := XPC5():New()
	Local oJ := JsonObject():New()
	Local bOld := ErrorBlock({|e| Break(e)})
	Local e, x
	Begin Sequence
		x := o:cNaoExiste
		ConOut("leu")
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode) + "|" + cValToChar(e:SubCode))
	End Sequence
	Begin Sequence
		o:cNaoExiste := 1
		ConOut("gravou")
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode))
	End Sequence
	Begin Sequence
		x := oJ:cNaoTem
		ConOut("leu json")
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode))
	End Sequence
	Begin Sequence
		oJ:cNaoTem := 1
		ConOut("gravou json")
	Recover Using e
		ConOut(e:Description + "|" + cValToChar(e:GenCode))
	End Sequence
	ErrorBlock(bOld)
	// declarados (inclusive no pai, ainda não atribuídos) continuam valendo
	o:nIdade := 3
	ConOut(cValToChar(o:nIdade) + o:cNome + ValType(XPC5():New():nIdade))
	// bracket do JsonObject não muda: chave ausente lê Nil
	oJ["k"] := 2
	ConOut(ValType(oJ["outra"]) + cValToChar(oJ["k"]) + cValToChar(oJ:k))
Return
`)
	want := "invalid property CNAOEXISTE|14|0\ninvalid property CNAOEXISTE|14\n" +
		"invalid property CNAOTEM|14\ninvalid property CNAOTEM|14\n3aU\nU22"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

// Sem Begin Sequence nem Try o erro aborta com a mensagem medida.
func TestLeva8dMetodoInexistenteSemCaptura(t *testing.T) {
	_, _, err := rodaPrg(t, leva8dClasse+`
User Function T()
	XPC4():New():Nada()
Return
`)
	if err == nil || err.Error() != "Cannot find method XPC4:NADA" {
		t.Fatalf("err = %v", err)
	}
}

// Objeto nativo: método inexistente dá o erro medido (antes devolvia Nil em
// silêncio); os legítimos sem efeito continuam aceitos.
func TestLeva8dTReportMetodoInexistente(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local oRep := TReport():New("R", "T", , {|| .T.}, "")
	Local oSec := TRSection():New(oRep, "S", {})
	Local oCel := TRCell():New(oSec, "C", "", "C", , 5)
	Local oErr
	oRep:SetMeter(10)
	oRep:IncMeter()
	oRep:HideParamPage()
	oSec:SetNoFilter({"SA1"})
	oCel:SetBorder("ALL")
	Try
		oRep:MetodoQueNaoExiste(1)
	Catch oErr
		ConOut(oErr:Description + "|" + cValToChar(oErr:GenCode))
	EndTry
	Try
		oSec:Nada()
	Catch oErr
		ConOut(oErr:Description)
	EndTry
	Try
		oCel:Nada()
	Catch oErr
		ConOut(oErr:Description)
	EndTry
	Try
		oRep:oPage:Nada()
	Catch oErr
		ConOut(oErr:Description)
	EndTry
Return
`)
	want := "Cannot find method TREPORT:METODOQUENAOEXISTE|13\nCannot find method TRSECTION:NADA\n" +
		"Cannot find method TRCELL:NADA\nCannot find method TRPAGE:NADA"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

// SetTotalInLine(.F.), SetHeaderAlign, SetColSpace, SetPageBreak,
// SetLineCondition, GetAdvplExp, TRCell:GetSize/Enabled e os valores da
// TRFunction.
func TestLeva8dTReportMetodos(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
	Local oReport, oSec, oCli, oF
	Prep()
	oReport := TReport():New("RELL8D", "Vendas", , {|oRep| Imprime(oRep)}, "Teste")
	oReport:SetColSpace(2)
	oSec := TRSection():New(oReport, "Vendas", {"VENDAS"})
	oCli := TRCell():New(oSec, "CLIENTE", "VENDAS", "Cliente", "@!", 8)
	TRCell():New(oSec, "PRODUTO", "VENDAS", "Produto", , 7)
	TRCell():New(oSec, "VALOR", "VENDAS", "Valor", "@E 999.99", 8)
	oSec:Cell("VALOR"):SetHeaderAlign("RIGHT")
	oSec:Cell("CLIENTE"):SetHeaderAlign("CENTER")
	oF := TRFunction():New(oSec:Cell("VALOR"), "TOT", "SUM", , "Total vendas", "@E 999.99", , .T., .T.)
	oSec:SetTotalInLine(.F.)
	oSec:SetLineCondition({|| VENDAS->PRODUTO <> "P2"})
	oSec:SetPageBreak(.T.)
	ConOut("[" + oSec:GetAdvplExp("VENDAS") + "][" + oSec:GetSqlExp("VENDAS") + "]")
	ConOut(cValToChar(oSec:Cell("PRODUTO"):GetSize()) + cValToChar(oSec:Cell("PRODUTO"):Enabled()))
	oReport:nDevice := 1
	oReport:PrintDialog()
	ConOut(cValToChar(oF:GetLastValue()) + "|" + cValToChar(oF:ReportValue()) + "|" + cValToChar(oReport:GetFunction("TOT"):SectionValue()))
	oF:ResetReport()
	ConOut(cValToChar(oF:ReportValue()))
Return

Static Function Imprime(oReport)
	Local oSec := oReport:Section(1)
	DbSelectArea("VENDAS")
	DbGoTop()
	oSec:Init()
	While !Eof()
		oSec:PrintLine()
		DbSkip()
	EndDo
	oSec:Finish()
	ConOut("pag " + cValToChar(oReport:Page()))
Return
`+prepVendas)
	for _, w := range []string{"[][]", "7.T.", "pag 2", "30|30|0", "\n0"} {
		if !strings.Contains(out, w) {
			t.Errorf("saída sem %q:\n%s", w, out)
		}
	}
	txt := lerArq(t, dir, "RELL8D.txt")
	for _, w := range []string{"Cliente   Produto     Valor", "ANA       P1          10,00", "Total vendas:  30,00"} {
		if !strings.Contains(txt, w) {
			t.Errorf("relatório sem %q:\n%s", w, txt)
		}
	}
	if strings.Contains(txt, "P2") {
		t.Errorf("SetLineCondition deveria pular a linha de P2:\n%s", txt)
	}
}

// Quebra: OnBreak recebe o valor anterior, SetTotalText dá o título do
// total, GetLastValue devolve o último valor da quebra e GetBreak acha a
// quebra pelo nome.
func TestLeva8dTRBreak(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
	Local oReport, oSec, oCli, oBrk
	Private cQuebras := ""
	Prep()
	oReport := TReport():New("RELBRK", "Vendas", , {|oRep| oRep:Section(1):Print()}, "Teste")
	oSec := TRSection():New(oReport, "Vendas", {"VENDAS"})
	oCli := TRCell():New(oSec, "CLIENTE", "VENDAS", "Cliente", "@!", 8)
	TRCell():New(oSec, "VALOR", "VENDAS", "Valor", "@E 999.99", 8)
	oBrk := TRBreak():New(oSec, oCli, "Sub", .F., "QCLI")
	oBrk:OnBreak({|x, y| cQuebras += AllTrim(x) + ">" + AllTrim(y) + ";"})
	oBrk:SetTotalText("Subtotal do cliente")
	TRFunction():New(oSec:Cell("VALOR"), "TOT", "SUM", oBrk, , "@E 999.99", , .F., .F.)
	ConOut(cValToChar(oSec:GetBreak("QCLI") == oBrk))
	oReport:nDevice := 1
	oReport:PrintDialog()
	ConOut(cQuebras + "|" + AllTrim(oBrk:GetLastValue()))
Return
`+prepVendas)
	for _, w := range []string{".T.", "ANA>BIA;|BIA"} {
		if !strings.Contains(out, w) {
			t.Errorf("saída sem %q:\n%s", w, out)
		}
	}
	txt := lerArq(t, dir, "RELBRK.txt")
	if strings.Count(txt, "Subtotal do cliente") != 2 || !strings.Contains(txt, "Valor:  15,50") {
		t.Errorf("relatório:\n%s", txt)
	}
}

// Seção filha com SetParentQuery/SetParentFilter: o Print do pai imprime,
// depois de cada linha, as linhas da filha que passam no filtro.
func TestLeva8dTRSectionParentQuery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	rodaComDlg(t, nil, `
User Function T()
	Local oReport, oSec, oFil
	Prep()
	TCSqlExec("CREATE TABLE CLI (CLIENTE VARCHAR(10), NOME VARCHAR(20), R_E_C_N_O_ INTEGER, D_E_L_E_T_ VARCHAR(1) DEFAULT ' ')")
	TCSqlExec("INSERT INTO CLI VALUES ('ANA', 'Ana Maria', 1, ' ')")
	TCSqlExec("INSERT INTO CLI VALUES ('BIA', 'Beatriz', 2, ' ')")
	oReport := TReport():New("RELPAI", "Clientes", , {|oRep| oRep:Section(1):Print()}, "Teste")
	oSec := TRSection():New(oReport, "Clientes", {"CLI"})
	TRCell():New(oSec, "NOME", "CLI", "Nome", , 12)
	oFil := TRSection():New(oSec, "Vendas", {"VENDAS"})
	TRCell():New(oFil, "PRODUTO", "VENDAS", "Produto", , 7)
	oFil:SetParentFilter({|cCli| VENDAS->CLIENTE == cCli}, {|| CLI->CLIENTE})
	oReport:nDevice := 1
	oReport:PrintDialog()
Return
`+prepVendas)
	txt := lerArq(t, dir, "RELPAI.txt")
	ana, bia := strings.Index(txt, "Ana Maria"), strings.Index(txt, "Beatriz")
	if ana < 0 || bia < 0 || strings.Count(txt, "P1") != 2 || strings.Count(txt, "P2") != 1 ||
		strings.Index(txt, "P2") > bia || strings.LastIndex(txt, "P1") < bia {
		t.Errorf("relatório:\n%s", txt)
	}
}

// JsonObject:GetJsonValue(cChave, @xValor, @cTipo): .T. e o valor/tipo
// quando a chave existe; .F. quando não.
func TestLeva8dJsonGetJsonValue(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local oJ := JsonObject():New()
	Local xV := "antes", cT := "", lOk
	oJ:FromJson('{"nome":"Ana","idade":30,"sub":{"a":1},"lista":[1,2],"nulo":null,"ok":true}')
	lOk := oJ:GetJsonValue("nome", @xV, @cT)
	ConOut(cValToChar(lOk) + xV + cT)
	oJ:GetJsonValue("idade", @xV, @cT)
	ConOut(cValToChar(xV) + cT)
	oJ:GetJsonValue("sub", @xV, @cT)
	ConOut(cT + cValToChar(xV["a"]))
	oJ:GetJsonValue("lista", @xV, @cT)
	ConOut(cT + cValToChar(Len(xV)))
	oJ:GetJsonValue("ok", @xV, @cT)
	ConOut(cT)
	lOk := oJ:GetJsonValue("naotem", @xV, @cT)
	ConOut(cValToChar(lOk))
Return
`)
	want := ".T.AnaC\n30N\nJ1\nA2\nL\n.F."
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

// Despachantes nativos que engoliam qualquer método: os legítimos sem efeito
// seguem aceitos, os inexistentes dão o erro medido.
func TestLeva8dNativosListaExplicita(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local aObj := {}, nI, oErr, cS := ""
	Local oFont := TFont():New("Arial", , 10)
	Local oPrn := FWMsPrinter():New("teste")
	Local oProc := MsNewProcess():New({|| .T.}, "t", "m")
	Local oXls := FWMsExcel():New()
	Local oBrw := FWBrowse():New()
	Local oMark := FWMarkBrowse():New()
	Local oCol := FWBrwColumn():New()
	Local oLay := FWLayer():New()
	Local oMod := FWDialogModal():New()
	oFont:End()
	oPrn:SetResolution(72)
	oPrn:SetMargin(60, 60, 60, 60)
	oProc:SetRegua1(10)
	oProc:IncRegua2("x")
	oXls:SetFontSize(12)
	oXls:SetTitleBold(.T.)
	oBrw:SetTemporary(.T.)
	oBrw:DisableReport()
	oMark:SetWalkThru(.F.)
	oCol:SetAlign(1)
	oCol:SetReadVar("X")
	oLay:AddLine("L1", 100, .F.)
	oMod:SetEscClose(.T.)
	oMod:SetBackground(.T.)
	oMod:EnableFormBar(.T.)
	oMod:CreateFormBar()
	aObj := {oFont, oPrn, oProc, oXls, oBrw, oMark, oCol, oLay, oMod}
	For nI := 1 To Len(aObj)
		Try
			aObj[nI]:MetodoInventado()
			cS += "silencio;"
		Catch oErr
			cS += oErr:Description + "|" + cValToChar(oErr:GenCode) + ";"
		EndTry
	Next
	ConOut(cS)
Return
`)
	want := "Cannot find method TFONT:METODOINVENTADO|13;Cannot find method FWMSPRINTER:METODOINVENTADO|13;" +
		"Cannot find method MSNEWPROCESS:METODOINVENTADO|13;Cannot find method FWMSEXCEL:METODOINVENTADO|13;" +
		"Cannot find method FWBROWSE:METODOINVENTADO|13;Cannot find method FWMARKBROWSE:METODOINVENTADO|13;" +
		"Cannot find method FWBRWCOLUMN:METODOINVENTADO|13;Cannot find method FWLAYER:METODOINVENTADO|13;" +
		"Cannot find method FWDIALOGMODAL:METODOINVENTADO|13;"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

// TXMLManager: Save2File, ResetErrors, XPathAddAttArray, XPathAddNs e
// XPathDelAllAtt (retornos dos exemplos da documentação da classe).
func TestLeva8dTXMLManager(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "x.xml")
	out := leva8dRoda(t, `
User Function T()
	Local oX := TXMLManager():New()
	oX:Parse('<book isNew="true"><title>A</title></book>')
	ConOut(cValToChar(oX:XPathAddAttArray("/book", {{"hardcover", "no"}})) + cValToChar(Len(oX:XPathGetAttArray("/book"))))
	ConOut(cValToChar(oX:XPathDelAllAtt("/book/title")) + cValToChar(oX:XPathDelAllAtt("/book")) + cValToChar(Len(oX:XPathGetAttArray("/book"))))
	ConOut(cValToChar(oX:XPathAddNs("/book", "", "u")) + cValToChar(oX:XPathAddNs("/book", "ns1", "http://u")))
	ConOut(cValToChar(oX:Save2File("`+arq+`")))
	ConOut(MemoRead("`+arq+`"))
	oX:Parse("<a>")
	oX:ResetErrors()
	ConOut("[" + oX:Error() + "]")
Return
`)
	want := ".T.2\n.F..T.0\n.F..T.\n.T.\n<?xml version=\"1.0\"?>\n<book xmlns:ns1=\"http://u\"><title>A</title></book>\n\n[]"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}

// Utilitários de framework sem estado e ClassName() dos objetos nativos.
func TestLeva8dUtilEClassName(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	Local jF := FwXlsxPrinterConfig():MakeFormat(), oErr
	jF["hor_align"] := "center"
	ConOut(ValType(jF) + jF["hor_align"] + ValType(FwXlsxPrinterConfig():MakeFont()))
	ConOut(cValToChar(FwCustomMetrics():setAverageMetric("a", "b", 1)))
	ConOut(cValToChar(FwProtectedDataUtil():IsFieldInList("RA_NOME")) + cValToChar(Len(FwProtectedDataUtil():UsrNoAccessFieldsInList({"RA_NOME"}))))
	ConOut(TXMLManager():New():ClassName() + "|" + FWBulk():New("X"):ClassName())
	Try
		FwCustomMetrics():Inventado()
	Catch oErr
		ConOut(oErr:Description)
	EndTry
Return
`)
	want := "JcenterJ\n.T.\n.F.0\nTXMLManager|FWBulk\nCannot find method FWCUSTOMMETRICS:INVENTADO"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}
