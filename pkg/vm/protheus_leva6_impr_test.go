package vm

import (
	"runtime"
	"time"
	"weak"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"strings"
	"testing"
)

// Valores medidos no Protheus real em job (sem impressora): sondas XP6IMP*.

func TestLeva6ImprSimples(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cErr := ""
    ConOut(cValToChar(TRepInUse()))
    ConOut(GetPrinterSession())
    ConOut(cValToChar(SetPgEject()))
    ConOut(ValType(SetPgEject(.T.)))
    ConOut(cValToChar(SetPgEject()))
    ConOut(ValType(SetPgEject(.F.)))
    ConOut(cValToChar(SetPgEject()))
    SetPrc(3, 4)
    ConOut(cValToChar(_PROW()) + "/" + cValToChar(_PCOL()))
    ConOut(ValType(_DevPos(5, 10)) + cValToChar(PRow()) + "/" + cValToChar(PCol()))
    ConOut(ValType(ReturnPrtObj()))
    Try
        IsPrinter()
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	esperado := []string{".T.", "PRINTER_", ".F.", "U", ".T.", "U", ".F.", "3/4", "U5/10", "U",
		"Function IsPrinter2() - client side - isn't available in JOB"}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

// TRPosition (medido): propriedades após o New, SetOrder/SetTable/
// SetNickName/SetFormula devolvem Nil e gravam a propriedade; Execute
// posiciona o alias pela fórmula (não achando, fim de arquivo) e devolve Nil.
func TestLeva6ImprTRPosition(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oRep
    Local oSec
    Local oP
    Local oQ
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, A1_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_COD,A1_NOME) VALUES ('000001','ALFA'), ('000002','BETA'), ('000003','GAMA')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SA1','1','A1_COD')")
    oRep := TReport():New("XPTST", "t", "", {|| Nil}, "d")
    oSec := TRSection():New(oRep, "s", {"SA1"})
    oP := TRPosition():New(oSec, "sa1", 1, {|| "000002"})
    ConOut(oP:cAlias + "|" + cValToChar(oP:nOrder) + "|" + cValToChar(oP:lSeek) + "|" + ValType(oP:uFormula) + "|" + ValType(oP:uValue))
    ConOut(cValToChar(oP:oParent == oSec) + cValToChar(oP:oReport == oRep) + oP:ClassName())
    DbSelectArea("SA1")
    DbGoTop()
    ConOut(ValType(oP:Execute()) + "|" + cValToChar(SA1->(Recno())) + "|" + Alias())
    oP:SetFormula({|| "ZZZ"})
    oP:Execute()
    ConOut(cValToChar(SA1->(Eof())))
    ConOut(ValType(oP:SetOrder(2)) + cValToChar(oP:nOrder) + ValType(oP:SetTable("SB1")) + oP:cAlias + ValType(oP:SetNickName("ABC")) + oP:cNickName)
    oQ := TRPosition():New(oSec, "SA1", "A1_COD", {|| "000001"}, .F.)
    ConOut(ValType(oQ:nOrder) + cValToChar(oQ:lSeek))
Return
`)
	esperado := []string{"sa1|1|.T.|B|U", ".T..T.TRPOSITION", "U|2|SA1", ".T.", "U2USB1UABC", "U.F."}
	if got := strings.Split(strings.TrimRight(out, "\n"), "\n"); strings.Join(got, "|") != strings.Join(esperado, "|") {
		t.Fatalf("saída:\n%q\nesperado:\n%q", got, esperado)
	}
}

// FWPrinterXlsx em job: New devolve objeto, status 0, Activate depende do
// printer.exe do cliente e levanta erro.
func TestLeva6ImprFWPrinterXlsx(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oX := FWPrinterXlsx():New()
    Local cErr := ""
    ConOut(ValType(oX) + cValToChar(oX:GetStatusPrinter()))
    Try
        oX:Activate("x.xlsx")
    Catch oE
        cErr := oE:Description
    EndTry
    ConOut(cErr)
Return
`)
	want := "O0\nerro no parâmetroFwPrinterXlsx: Versão da printer.exe não suporta a geração de arquivos .xlsx."
	if out != want {
		t.Fatalf("obtido %q, esperado %q", out, want)
	}
}

// TRPosition da seção posiciona a tabela antes de cada PrintLine: a célula
// de SA1 sai com o nome do cliente da linha de VENDAS.
func TestLeva6ImprTRPositionNoPrintLine(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	out := rodaComDlg(t, nil, `
User Function T()
    Local oReport, oSec
    Prep()
    TCSqlExec("CREATE TABLE SA1 (A1_COD TEXT, A1_NOME TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SA1 (A1_COD,A1_NOME) VALUES ('ANA','ANA MARIA'), ('BIA','BIANCA')")
    TCSqlExec("CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SIX (INDICE,ORDEM,CHAVE) VALUES ('SA1','1','A1_COD')")
    DbUseArea(.T., "TOPCONN", "SA1", "SA1", .T., .F.)
    oReport := TReport():New("RELPOS", "Posiciona", , {|oRep| Imprime(oRep)}, "Teste")
    oSec := TRSection():New(oReport, "Vendas", {"VENDAS", "SA1"})
    TRCell():New(oSec, "CLIENTE", "VENDAS", "Cliente", "@!", 8)
    TRCell():New(oSec, "A1_NOME", "SA1", "Nome", "@!", 12)
    TRPosition():New(oSec, "SA1", 1, {|| VENDAS->CLIENTE})
    oReport:nDevice := 1
    oReport:PrintDialog()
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
Return
`+prepVendas)
	if !strings.HasPrefix(out, "Arquivo gerado: "+dir) {
		t.Fatalf("saida %q", out)
	}
	txt := lerArq(t, dir, "RELPOS.txt")
	for _, w := range []string{"ANA      ANA MARIA", "BIA      BIANCA"} {
		if !strings.Contains(txt, w) {
			t.Errorf("relatório sem %q:\n%s", w, txt)
		}
	}
}

// A lista de TRPosition vive na seção: descartada a seção, o
// coletor a libera (antes era um mapa global que a retinha para sempre).
func TestLeva6ImprPosicoesNaoVazam(t *testing.T) {
	var fraco weak.Pointer[trSection]
	var v *VM
	func() {
		v = NewVM(compilarPrg(t, `
User Function T()
    Public oSecL6
    Local oRep := TReport():New("XPTST", "t", "", {|| Nil}, "d")
    oSecL6 := TRSection():New(oRep, "s", {"SA1"})
    TRPosition():New(oSecL6, "SA1", 1, {|| "000002"})
Return
`), false)
		if _, err := v.Run(); err != nil {
			t.Fatal(err)
		}
		o, ok := v.dynEnv["OSECL6"].(*advplrt.ObjectValue)
		if !ok {
			t.Fatalf("OSECL6 = %v", v.dynEnv["OSECL6"])
		}
		s, ok := o.Native.(*trSection)
		if !ok {
			t.Fatal("sem trSection")
		}
		fraco = weak.Make(s)
		v.stack, v.frames, v.current = nil, nil, nil // resíduos de pilha
		delete(v.dynEnv, "OSECL6")                   // só a VM (viva) resta; a seção fica sem dono
	}()
	defer runtime.KeepAlive(v)
	for i := 0; i < 20; i++ {
		runtime.GC()
		if fraco.Value() == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("trSection não foi liberada: a lista de TRPosition a retém")
}
