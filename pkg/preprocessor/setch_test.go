package preprocessor

import (
	"path/filepath"
	"testing"
)

// SET.CH ausente no projeto: o X-Polio fornece os #define do header (com o
// _SET_CH do #ifndef); um set.ch do próprio projeto continua valendo.
func TestSetChEmbutido(t *testing.T) {
	d := t.TempDir()
	pp := NewPreprocessor(nil)
	if _, err := pp.Process("#include \"Set.ch\"\n", filepath.Join(d, "a.prw")); err != nil {
		t.Fatal(err)
	}
	defs := pp.GetDefines()
	want := map[string]string{"_SET_EXACT": "1", "_SET_DATEFORMAT": "4", "_SET_EPOCH": "5",
		"_SET_DELETED": "11", "_SET_AUTOSHARE": "47", "_SET_COUNT": "47"}
	for k, v := range want {
		if defs[k] != v {
			t.Errorf("%s = %q, quer %q", k, defs[k], v)
		}
	}
	if _, ok := defs["_SET_CH"]; !ok {
		t.Error("_SET_CH não definido")
	}
	escreve(t, filepath.Join(d, "set.ch"), "#define _SET_DELETED 99\n")
	pp2 := NewPreprocessor(nil)
	if _, err := pp2.Process("#include \"set.ch\"\n", filepath.Join(d, "a.prw")); err != nil {
		t.Fatal(err)
	}
	if got := pp2.GetDefines()["_SET_DELETED"]; got != "99" {
		t.Errorf("header do projeto deveria prevalecer: %q", got)
	}
}
