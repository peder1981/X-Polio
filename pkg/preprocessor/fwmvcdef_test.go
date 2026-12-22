package preprocessor

import (
	"path/filepath"
	"strings"
	"testing"
)

// FWMVCDEF.CH ausente no projeto: o X-Polio fornece os #DEFINE do
// header; um fwmvcdef.ch do próprio projeto continua valendo.
func TestFwMvcDefEmbutido(t *testing.T) {
	d := t.TempDir()
	pp := NewPreprocessor(nil)
	if _, err := pp.Process("#include \"FWMVCDEF.CH\"\n", filepath.Join(d, "a.prw")); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"MODEL_OPERATION_VIEW": "1", "MODEL_OPERATION_INSERT": "3",
		"MODEL_OPERATION_UPDATE": "4", "MODEL_OPERATION_DELETE": "5", "MODEL_OPERATION_ONLYUPDATE": "6",
		"MODEL_FIELD_VALID": "7", "MODEL_FIELD_VIRTUAL": "14", "MVC_VIEW_COMBOBOX": "13", "MVC_VIEW_MODAL": "20",
		"STRUCT_FEATURE_INIPAD": "3", "MODEL_TRIGGER_SETVALUE": "4", "MODEL_GRID_LINECHANGED_DELETED": "4"}
	if n := len(pp.GetDefines()); n < 210 {
		t.Errorf("FWMVCDEF.CH embutido com %d defines; quer os 210 do header", n)
	}
	defs := pp.GetDefines()
	for k, v := range want {
		if defs[k] != v {
			t.Errorf("%s = %q, quer %q", k, defs[k], v)
		}
	}

	escreve(t, filepath.Join(d, "fwmvcdef.ch"), "#define MODEL_OPERATION_INSERT 99\n")
	pp2 := NewPreprocessor(nil)
	if _, err := pp2.Process("#include \"FWMVCDEF.CH\"\n", filepath.Join(d, "a.prw")); err != nil {
		t.Fatal(err)
	}
	if got := pp2.GetDefines()["MODEL_OPERATION_INSERT"]; got != "99" {
		t.Errorf("header do projeto deveria prevalecer: %q", got)
	}
}

// #pragma OPERADORES só aceita XPOLIO ou PROTHEUS: valor errado é erro de
// compilação, não um modo silencioso.
func TestPragmaOperadoresInvalido(t *testing.T) {
	_, err := NewPreprocessor(nil).Process("#pragma OPERADORES FROUXO\nUser Function T()\nReturn\n", "t.prw")
	if err == nil || !strings.Contains(err.Error(), "OPERADORES") {
		t.Fatalf("err = %v", err)
	}
}
