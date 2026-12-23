package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// O próprio binário de teste faz o papel do compilador externo: com
// XPOLIO_DEPLOY_FAKE definido, grava os argumentos e o conteúdo do roteiro
// (último argumento) nesse arquivo e sai com XPOLIO_DEPLOY_RC.
func TestMain(m *testing.M) {
	if saida := os.Getenv("XPOLIO_DEPLOY_FAKE"); saida != "" {
		args := os.Args[1:]
		var conteudo []byte
		if len(args) > 0 {
			conteudo, _ = os.ReadFile(args[len(args)-1])
		}
		_ = os.WriteFile(saida, append([]byte(strings.Join(args, "|")+"\n"), conteudo...), 0o600)
		os.Stdout.WriteString(os.Getenv("XPOLIO_DEPLOY_MSG"))
		rc, _ := strconv.Atoi(os.Getenv("XPOLIO_DEPLOY_RC"))
		os.Exit(rc)
	}
	os.Exit(m.Run())
}

func preparaDeploy(t *testing.T, modelo, fonte string) (perfil, prw, saida string) {
	t.Helper()
	dir := t.TempDir()
	prw = filepath.Join(dir, "soma.prw")
	if err := os.WriteFile(prw, []byte(fonte), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "roteiro.ini"), []byte(modelo), 0o644); err != nil {
		t.Fatal(err)
	}
	exe, _ := os.Executable()
	perfil = filepath.Join(dir, "xpolio-deploy.ini")
	ini := "; perfil de teste\nprograma = " + exe + "\nargumentos = cli {roteiro}\nmodelo = roteiro.ini\n"
	if err := os.WriteFile(perfil, []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	saida = filepath.Join(dir, "chamada.txt")
	t.Setenv("XPOLIO_DEPLOY_FAKE", saida)
	return
}

const fonteOK = "User Function Soma(a, b)\nReturn a + b\n"

func TestDeployRoteiroEmCP1252(t *testing.T) {
	perfil, prw, saida := preparaDeploy(t, "[compile]\nprogram={fontes}\npsw={env:XP_SENHA}\nnome=Compilação\n", fonteOK)
	t.Setenv("XP_SENHA", "s3gr3do")
	var out bytes.Buffer
	rc, err := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out)
	if err != nil || rc != 0 {
		t.Fatalf("rc=%d err=%v out=%s", rc, err, out.String())
	}
	got, err := os.ReadFile(saida)
	if err != nil {
		t.Fatalf("compilador externo não foi chamado: %v", err)
	}
	linha, roteiro, _ := strings.Cut(string(got), "\n")
	args := strings.Split(linha, "|")
	if len(args) != 2 || args[0] != "cli" {
		t.Fatalf("argumentos: %q", linha)
	}
	if _, err := os.Stat(args[1]); !os.IsNotExist(err) {
		t.Errorf("roteiro temporário não foi apagado: %v", err)
	}
	abs, _ := filepath.Abs(prw)
	esperado, _ := charmap.Windows1252.NewEncoder().String("[compile]\nprogram=" + abs + "\npsw=s3gr3do\nnome=Compilação\n")
	if roteiro != esperado {
		t.Errorf("roteiro:\n%q\nesperado:\n%q", roteiro, esperado)
	}
}

func TestDeployCheckFalhoNaoChamaCompilador(t *testing.T) {
	perfil, prw, saida := preparaDeploy(t, "program={fontes}\n", "User Function Soma()\n  x := (1 +\nReturn\n")
	var out bytes.Buffer
	rc, _ := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out)
	if rc == 0 {
		t.Fatal("check com erro deveria falhar")
	}
	if _, err := os.Stat(saida); !os.IsNotExist(err) {
		t.Fatal("compilador externo chamado mesmo com o check falhando")
	}
}

func TestDeployVariavelAusente(t *testing.T) {
	perfil, prw, saida := preparaDeploy(t, "psw={env:XP_NAO_EXISTE_123}\n", fonteOK)
	var out bytes.Buffer
	rc, err := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out)
	if rc == 0 || err == nil || !strings.Contains(err.Error(), "XP_NAO_EXISTE_123") {
		t.Fatalf("rc=%d err=%v", rc, err)
	}
	if _, err := os.Stat(saida); !os.IsNotExist(err) {
		t.Fatal("compilador externo chamado com variável ausente")
	}
}

func TestDeployRepassaCodigoDeSaida(t *testing.T) {
	perfil, prw, _ := preparaDeploy(t, "program={fontes}\n", fonteOK)
	t.Setenv("XPOLIO_DEPLOY_RC", "3")
	var out bytes.Buffer
	rc, err := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out)
	if rc != 3 || err != nil {
		t.Fatalf("rc=%d err=%v", rc, err)
	}
}

// O compilador do Protheus sai com 0 mesmo com Error C2090; a mensagem manda.
func TestDeployErroNaSaidaComCodigoZero(t *testing.T) {
	perfil, prw, _ := preparaDeploy(t, "program={fontes}\n", fonteOK)
	t.Setenv("XPOLIO_DEPLOY_MSG", "APPRE0.PRW(1) Error C2090  File not found xpdpl.ch\n")
	var out bytes.Buffer
	rc, err := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out)
	if rc != 1 || err == nil || !strings.Contains(out.String(), "C2090") {
		t.Fatalf("rc=%d err=%v out=%s", rc, err, out.String())
	}
}

// Saída de sucesso com código 0 continua 0.
func TestDeploySucessoSemErroNaSaida(t *testing.T) {
	perfil, prw, _ := preparaDeploy(t, "program={fontes}\n", fonteOK)
	t.Setenv("XPOLIO_DEPLOY_MSG", "[LOG] [SUCCESS] Source soma.prw compiled successfully.\n[LOG] All files compiled successfully.\n")
	var out bytes.Buffer
	if rc, err := cmdDeploy([]string{prw, "--perfil", perfil}, &out, &out); rc != 0 || err != nil {
		t.Fatalf("rc=%d err=%v out=%s", rc, err, out.String())
	}
}

// {includes}: as pastas do -I (absolutas) chegam ao compilador externo.
func TestDeployIncludesNoRoteiro(t *testing.T) {
	perfil, prw, saida := preparaDeploy(t, "includes={includes};/fixo\n", fonteOK)
	inc := t.TempDir()
	var out bytes.Buffer
	if rc, err := cmdDeploy([]string{prw, "--perfil", perfil, "-I", inc}, &out, &out); rc != 0 || err != nil {
		t.Fatalf("rc=%d err=%v out=%s", rc, err, out.String())
	}
	got, _ := os.ReadFile(saida)
	if !strings.Contains(string(got), "includes="+inc+";"+filepath.Dir(prw)+";/fixo") {
		t.Fatalf("roteiro sem as pastas do -I: %q", got)
	}
}
