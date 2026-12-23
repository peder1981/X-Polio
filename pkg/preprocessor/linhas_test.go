package preprocessor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// As diretivas somem da saída, mas cada linha do fonte continua na mesma
// linha: é a numeração que o parser usa nos erros e nos avisos do check.
func TestDiretivasPreservamNumeroDaLinha(t *testing.T) {
	dir := t.TempDir()
	ch := "#define CH_A 1\n#define CH_B 2\n#ifndef CH_C\n#define CH_C 3\n#endif\n"
	if err := os.WriteFile(filepath.Join(dir, "x.ch"), []byte(ch), 0o644); err != nil {
		t.Fatal(err)
	}
	src := strings.Join([]string{
		`#include "x.ch"`,        // 1
		"#define A 1",            // 2
		"#define L { 1,;",        // 3
		"  2 }",                  // 4
		"// M5",                  // 5
		"#ifdef A",               // 6
		"// M7",                  // 7
		"#else",                  // 8
		"// nao",                 // 9
		"#endif",                 // 10
		"#ifndef A",              // 11
		"// nao",                 // 12
		"#else",                  // 13
		"// M14",                 // 14
		"#endif",                 // 15
		"#xcommand FOO <x> => ;", // 16
		"   Bar(<x>)",            // 17
		"#undef A",               // 18
		"// M19",                 // 19
		"User Function T()",      // 20
		"Return CH_A",            // 21
		"// M22",                 // 22
	}, "\n") + "\n"
	out, err := NewPreprocessor([]string{dir}).Process(src, filepath.Join(dir, "t.prw"))
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(out, "\n")
	for _, n := range []int{5, 7, 14, 19, 22} {
		marca := "// M" + strconv.Itoa(n)
		if n > len(linhas) || strings.TrimSpace(linhas[n-1]) != marca {
			t.Errorf("%q deveria estar na linha %d; saída:\n%s", marca, n, numera(linhas))
		}
	}
	if strings.Contains(out, "nao") {
		t.Errorf("ramo não escolhido vazou:\n%s", out)
	}
}

func numera(l []string) string {
	var b strings.Builder
	for i, s := range l {
		b.WriteString(strconv.Itoa(i+1) + ": " + s + "\n")
	}
	return b.String()
}
