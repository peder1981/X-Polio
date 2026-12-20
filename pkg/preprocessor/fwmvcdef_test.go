package preprocessor

import (
	"path/filepath"
	"testing"
)

// FWMVCDEF.CH ausente no projeto: o X-Polio fornece as constantes de
// operação; um fwmvcdef.ch do próprio projeto continua valendo.
func TestFwMvcDefEmbutido(t *testing.T) {
	d := t.TempDir()
	pp := NewPreprocessor(nil)
	if _, err := pp.Process("#include \"FWMVCDEF.CH\"\n", filepath.Join(d, "a.prw")); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"MODEL_OPERATION_VIEW": "1", "MODEL_OPERATION_INSERT": "3",
		"MODEL_OPERATION_UPDATE": "4", "MODEL_OPERATION_DELETE": "5", "MODEL_OPERATION_ONLYUPDATE": "6"}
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
