package vm

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// dlgUI responde aos diálogos com as funções de resp, na ordem, e guarda
// cada spec recebido.
type dlgUI struct {
	resp  []func(s dialogSpec) dialogAction
	specs []dialogSpec
}

func (f *dlgUI) MsgInfo(string, string)               {}
func (f *dlgUI) MsgStop(string, string)               {}
func (f *dlgUI) MsgAlert(string, string)              {}
func (f *dlgUI) MsgYesNo(string, string) bool         { return false }
func (f *dlgUI) Menu([]string, string) int            { return 0 }
func (f *dlgUI) InputText(_, d string, _ bool) string { return d }
func (f *dlgUI) Dialog(b []byte) []byte {
	var s dialogSpec
	_ = json.Unmarshal(b, &s)
	f.specs = append(f.specs, s)
	if len(f.resp) == 0 {
		return []byte(`{"action":"close"}`)
	}
	r := f.resp[0]
	f.resp = f.resp[1:]
	out, _ := json.Marshal(r(s))
	return out
}

func rodaComDlg(t *testing.T, ui UIProvider, src string) string {
	t.Helper()
	t.Setenv("ADVPP_PROFILE_DIR", t.TempDir())
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	if ui != nil {
		v.SetUIProvider(ui)
	}
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String())
}

// dados devolve o mapa nome->valor com os valores iniciais do spec,
// trocando os de mud.
func dados(s dialogSpec, mud map[string]string) map[string]string {
	d := map[string]string{}
	for _, r := range s.Rows {
		for _, c := range r {
			if c.Name != "" {
				d[c.Name] = c.Value
			}
		}
	}
	for k, x := range mud {
		d[k] = x
	}
	return d
}

func clica(i int, mud map[string]string) func(s dialogSpec) dialogAction {
	return func(s dialogSpec) dialogAction {
		return dialogAction{Action: "button", Index: i, Data: dados(s, mud)}
	}
}

func TestLeva3ParamBox(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"MV_PAR01": "ABC", "MV_PAR02": "25/12/2026", "MV_PAR03": "2",
			"MV_PAR05": "2", "MV_PAR06": "T", "MV_PAR08": "linha", "MV_PAR09": "1.234,5"}),
		clica(0, nil),
		func(dialogSpec) dialogAction { return dialogAction{Action: "close"} },
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    Local aP := {}, aRet := {}
    aAdd(aP, {1, "Codigo", Space(6), "@!", "", "SB1", "", 50, .T.})
    aAdd(aP, {1, "Data", CToD(""), "", "", "", "", 50, .F.})
    aAdd(aP, {2, "Combo", 1, {"1=Sim", "2=Nao"}, 50, "", .F.})
    aAdd(aP, {2, "Combo2", 1, {"A", "B"}, 50, "", .F.})
    aAdd(aP, {3, "Radio", 1, {"X", "Y"}, 50, "", .F.})
    aAdd(aP, {4, "Marca", .F., "Sim", 50, "", .F.})
    aAdd(aP, {9, "Aviso", 100, 10, .T.})
    aAdd(aP, {11, "Obs", "", "", "", .F.})
    aAdd(aP, {1, "Valor", 0, "@E 9,999.99", "MV_PAR09 > 0", "", "", 50, .F.})
    ConOut(cValToChar(ParamBox(aP, "Teste", @aRet)))
    ConOut("[" + MV_PAR01 + "]" + DToS(MV_PAR02) + MV_PAR03 + ValType(MV_PAR04) + cValToChar(MV_PAR05) + cValToChar(MV_PAR06) + MV_PAR08 + cValToChar(MV_PAR09))
    ConOut(cValToChar(Len(aRet)) + aRet[1] + cValToChar(aRet[9]))
    aP := {{1, "Codigo", Space(3), "", "", "", "", 50, .T.}}
    ConOut(cValToChar(ParamBox(aP, "Obrig", @aRet)))
Return
`)
	want := ".T.\n[ABC   ]202612252=NaoN2.T.linha1234.5\n9ABC   1234.5\n.F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
	// o 2º diálogo é o "Obrig" (vazio, obrigatório): reaparece com o erro
	if len(ui.specs) != 3 || !strings.Contains(specText(ui.specs[2]), "obrigat") {
		t.Fatalf("esperava o diálogo reaberto com erro de obrigatório: %+v", ui.specs)
	}
	if k := ui.specs[0].Rows[2][1]; k.Kind != "combo" || len(k.Options) != 2 || k.Value != "1" {
		t.Fatalf("combo: %+v", k)
	}
}

func specText(s dialogSpec) string {
	var b strings.Builder
	for _, r := range s.Rows {
		for _, c := range r {
			b.WriteString(c.Text + "|")
		}
	}
	return b.String()
}

const sx1Fixture = `
Static Function PrepSX1()
    TCSqlExec("CREATE TABLE SX1 (X1_GRUPO TEXT, X1_ORDEM TEXT, X1_PERGUNT TEXT, X1_VARIAVL TEXT, X1_TIPO TEXT, X1_TAMANHO INTEGER, X1_DECIMAL INTEGER, X1_PRESEL INTEGER, X1_GSC TEXT, X1_VALID TEXT, X1_VAR01 TEXT, X1_DEF01 TEXT, X1_DEF02 TEXT, X1_DEF03 TEXT, X1_DEF04 TEXT, X1_DEF05 TEXT, X1_CNT01 TEXT, X1_F3 TEXT)")
    TCSqlExec("INSERT INTO SX1 VALUES ('TESTE     ','01','Codigo ?','mv_ch1','C',6,0,0,'G','','MV_PAR01','','','','','','ABC','')")
    TCSqlExec("INSERT INTO SX1 VALUES ('TESTE     ','02','Tipo ?','mv_ch2','N',1,0,2,'C','','MV_PAR02','Sim','Nao','','','','','')")
    TCSqlExec("INSERT INTO SX1 VALUES ('TESTE     ','03','Valor ?','mv_ch3','N',5,2,0,'G','MV_PAR03 >= 0','MV_PAR03','','','','','','','')")
    TCSqlExec("INSERT INTO SX1 VALUES ('TESTE     ','04','Data ?','mv_ch4','D',8,0,0,'G','','MV_PAR04','','','','','','01/02/2026','')")
Return
`

func TestLeva3Pergunte(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{
		clica(0, map[string]string{"MV_PAR01": "XYZ", "MV_PAR02": "1", "MV_PAR03": "-1"}),
		clica(0, map[string]string{"MV_PAR01": "XYZ", "MV_PAR02": "1", "MV_PAR03": "7,5"}),
		clica(1, nil),
	}}
	out := rodaComDlg(t, ui, `
User Function T()
    PrepSX1()
    ConOut(cValToChar(Pergunte("TESTE", .F.)) + "[" + MV_PAR01 + "]" + cValToChar(MV_PAR02) + cValToChar(MV_PAR03) + DToS(MV_PAR04))
    ConOut(cValToChar(Pergunte("TESTE", .T.)) + "[" + MV_PAR01 + "]" + cValToChar(MV_PAR02) + cValToChar(MV_PAR03))
    ConOut(cValToChar(Pergunte("TESTE", .F.)) + "[" + MV_PAR01 + "]" + cValToChar(MV_PAR03))
    ConOut(cValToChar(Pergunte("TESTE", .T.)) + "[" + MV_PAR01 + "]")
    ConOut(cValToChar(Pergunte("NAOHA", .F.)))
Return
`+sx1Fixture)
	want := ".T.[ABC   ]2020260201\n.T.[XYZ   ]17.5\n.T.[XYZ   ]7.5\n.F.[XYZ   ]\n.F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
	if len(ui.specs) != 3 || !strings.Contains(specText(ui.specs[1]), "Valor") {
		t.Fatalf("o VALID recusado deveria reabrir o diálogo com o erro: %+v", ui.specs)
	}
}

func TestLeva3Aviso(t *testing.T) {
	ui := &dlgUI{resp: []func(dialogSpec) dialogAction{clica(1, nil)}}
	out := rodaComDlg(t, ui, `
User Function T()
    ConOut(cValToChar(Aviso("Titulo", "Mensagem", {"Um", "Dois", "Tres"})))
Return
`)
	if out != "2" || len(ui.specs) != 1 || len(ui.specs[0].Buttons) != 3 || ui.specs[0].Title != "Titulo" {
		t.Fatalf("saida %q specs %+v", out, ui.specs)
	}
}

// Sem interface, perguntar ao usuário é erro explícito (capturável), não
// uma resposta inventada; Pergunte(, .F.) só carrega os valores.
func TestLeva3SemInterface(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oErr
    PrepSX1()
    ConOut(cValToChar(Pergunte("TESTE", .F.)))
    Try
        Pergunte("TESTE", .T.)
    Catch oErr
        ConOut("P:" + cValToChar("interface" $ oErr:Description))
    EndTry
    Try
        Aviso("T", "M", {"Ok"})
    Catch oErr
        ConOut("A:" + cValToChar("interface" $ oErr:Description))
    EndTry
    Try
        ParamBox({{1, "X", Space(2), "", "", "", "", 10, .F.}}, "T", {})
    Catch oErr
        ConOut("B:" + cValToChar("interface" $ oErr:Description))
    EndTry
Return
`+sx1Fixture)
	if want := ".T.\nP:.T.\nA:.T.\nB:.T."; out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

func TestLeva3SetPrvt(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    SetPrvt("cA, nB")
    cA := "x"
    Filha()
    ConOut(cA + ValType(nB))
Return

Static Function Filha()
    cA += "y"
Return
`)
	if out != "xyU" {
		t.Fatalf("saida %q", out)
	}
}

func TestLeva3CToDVazia(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    ConOut(ValType(CToD("")) + ValType(CToD("  /  /  ")) + cValToChar(Empty(CToD("31/02/2026"))) + DToS(CToD("05/03/26")) + "[" + DToS(CToD("")) + "]" + DToC(CToD("")) + "|")
Return
`)
	if out != "DD.T.20260305[        ]  /  /    |" {
		t.Fatalf("saida %q", out)
	}
}
