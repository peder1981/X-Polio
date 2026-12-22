package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// __Quit() encerra o programa sem erro: o que vem depois não roda e o
// código de saída é 0.
func TestCmdQuitSaidaNormal(t *testing.T) {
	if testing.Short() {
		t.Skip("compila o advplc")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "advplc")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	src := filepath.Join(dir, "q.prw")
	if err := os.WriteFile(src, []byte("User Function Main()\n  ConOut(\"antes\")\n  __Quit()\n  ConOut(\"depois\")\nReturn\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(bin, "run", src, "--db-path", filepath.Join(dir, "t.db")).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "antes" {
		t.Fatalf("err=%v out=%q", err, out)
	}
}
