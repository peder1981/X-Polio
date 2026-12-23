package vm

import (
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/compiler"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// rodaProjeto8c compila os fontes como um projeto (modo diretório de
// serve/rpc/build) e executa a função de entrada, devolvendo o console.
func rodaProjeto8c(t *testing.T, entrada string, fontes ...[2]string) (string, error) {
	t.Helper()
	var progs []*ast.Program
	for _, f := range fontes {
		progs = append(progs, compilarArq(t, f[0], f[1]))
	}
	bc, err := compiler.CompileProject(progs)
	if err != nil {
		return "", err
	}
	v := NewVM(bc, false)
	var out strings.Builder
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		return out.String(), err
	}
	r, err := v.RunFunction(entrada, nil)
	if err == nil && strings.Contains(entrada, "Entra") {
		out.WriteString("ret:" + advplrt.ToString(r))
	}
	return strings.TrimSpace(out.String()), err
}

func rodaFonte8c(t *testing.T, src string) (string, error) {
	t.Helper()
	return rodaSemBanco7(t, src)
}

// TDN (Namespace): a User Function de um namespace é chamada de fora como
// ns.U_Func(); a Function, como ns.Func(). No mesmo fonte também vale.
func TestLeva8cNamespaceMesmoFonte(t *testing.T) {
	out, err := rodaFonte8c(t, `
namespace minha.lib

User Function Main()
  ConOut(minha.lib.U_Soma3(2, 3))
  ConOut(minha.lib.Dobro(4))
  ConOut(U_Soma3(1, 1))
  ConOut(Dobro(1))
Return

User Function Soma3(a, b)
Return a + b

Function Dobro(x)
Return x * 2
`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "5\n8\n2\n2"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}
}

// Só uma User Function no namespace: antes a chamada qualificada caía no
// casamento pelos 10 primeiros caracteres e dava "cannot find function".
func TestLeva8cNamespaceSoUserFunction(t *testing.T) {
	out, err := rodaFonte8c(t, `
namespace minha.lib

User Function Main()
  ConOut(minha.lib.U_Soma3(2, 3))
Return

User Function Soma3(a, b)
Return a + b
`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "5" {
		t.Fatalf("saída = %q", out)
	}
}

func TestLeva8cNamespaceInexistente(t *testing.T) {
	casos := []string{"minha.lib.U_NaoHa(1)", "minha.lib.Soma3(1, 2)", "outra.lib.U_Soma3(1, 2)", "minha.U_Soma3(1, 2)"}
	for _, chamada := range casos {
		_, err := rodaFonte8c(t, `
namespace minha.lib

User Function Main()
  ConOut(`+chamada+`)
Return

User Function Soma3(a, b)
Return a + b

Function Outra(x)
Return x
`)
		up := strings.ToUpper(chamada[:strings.Index(chamada, "(")])
		want := "cannot find function " + up + " in AppMap"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: erro = %v, quer %q", chamada, err, want)
		}
	}
}

// Projeto de vários arquivos: a biblioteca num namespace, chamada de outro
// arquivo pelo nome qualificado e por using namespace.
func TestLeva8cNamespaceEntreArquivos(t *testing.T) {
	lib := [2]string{"lib.tlpp", `
namespace minha.lib

User Function Soma3(a, b)
Return a + b

Function Dobro(x)
Return x * 2

Function Nome()
Return "lib"
`}
	app := [2]string{"app.tlpp", `
User Function Main()
  ConOut(minha.lib.U_Soma3(2, 3))
  ConOut(minha.lib.Dobro(21))
Return
`}
	out, err := rodaProjeto8c(t, "U_Main", lib, app)
	if err != nil {
		t.Fatal(err)
	}
	if out != "5\n42" {
		t.Fatalf("saída = %q", out)
	}

	app2 := [2]string{"app2.tlpp", `
using namespace minha.lib

User Function Main()
  ConOut(U_Soma3(4, 5))
  ConOut(Dobro(3))
Return
`}
	out, err = rodaProjeto8c(t, "U_Main", lib, app2)
	if err != nil {
		t.Fatal(err)
	}
	if out != "9\n6" {
		t.Fatalf("using: saída = %q", out)
	}
}

// Dois namespaces com funções de mesmo nome no mesmo projeto: o projeto
// compila; cada chamada qualificada vai à sua; o using escolhe; a função
// do próprio fonte vence o using (TDN); sem qualificar e sem using, a
// chamada é ambígua e dá "cannot find function".
func TestLeva8cNamespaceMesmoNomeEmDois(t *testing.T) {
	a := [2]string{"a.tlpp", `
namespace ns.a

Function Nome()
Return "A"

User Function Ola()
Return "olaA"
`}
	b := [2]string{"b.tlpp", `
namespace ns.b

Function Nome()
Return "B"

User Function Ola()
Return "olaB"

Function Proprio()
Return Nome()
`}
	app := [2]string{"app.tlpp", `
using namespace ns.b

User Function Main()
  ConOut(ns.a.Nome() + ns.b.Nome() + ns.a.U_Ola() + ns.b.U_Ola())
  ConOut(Nome() + U_Ola())
  ConOut(ns.b.Proprio())
Return
`}
	out, err := rodaProjeto8c(t, "U_Main", a, b, app)
	if err != nil {
		t.Fatal(err)
	}
	if want := "ABolaAolaB\nBolaB\nB"; out != want {
		t.Fatalf("saída = %q, quer %q", out, want)
	}

	amb := [2]string{"amb.tlpp", `
User Function Main()
  ConOut(Nome())
Return
`}
	_, err = rodaProjeto8c(t, "U_Main", a, b, amb)
	if err == nil || !strings.Contains(err.Error(), "cannot find function NOME in AppMap") {
		t.Fatalf("ambígua: erro = %v", err)
	}

	amb2 := [2]string{"amb2.tlpp", `
using namespace ns.a
using namespace ns.b

User Function Main()
  ConOut(Nome())
Return
`}
	_, err = rodaProjeto8c(t, "U_Main", a, b, amb2)
	if err == nil || !strings.Contains(err.Error(), "cannot find function NOME in AppMap") {
		t.Fatalf("dois using: erro = %v", err)
	}
}

// Static Function no namespace: ns.Func() dentro do próprio fonte.
func TestLeva8cNamespaceStaticQualificada(t *testing.T) {
	lib := [2]string{"lib.tlpp", `
namespace minha.lib

User Function Entra()
Return minha.lib.Interna(5)

Static Function Interna(x)
Return x + 1
`}
	out, err := rodaProjeto8c(t, "minha.lib.U_Entra", lib)
	if err != nil {
		t.Fatal(err)
	}
	if out != "ret:6" {
		t.Fatalf("saída = %q", out)
	}
}

// Nome longo em namespace (TLPP) não cai no casamento pelos 10 primeiros
// caracteres do AdvPL.
func TestLeva8cNamespaceNomeLongo(t *testing.T) {
	out, err := rodaFonte8c(t, `
namespace sample.core

User Function Main()
  ConOut(sample.core.U_nomeLongoAlemDosDezEx3())
  ConOut(sample.core.U_nomeLongoAlemDosDezEx4())
Return

User Function nomeLongoAlemDosDezEx3()
Return "ex3"

User Function nomeLongoAlemDosDezEx4()
Return "ex4"
`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "ex3\nex4" {
		t.Fatalf("saída = %q", out)
	}
}

// Classe de mesmo nome em dois namespaces no mesmo projeto (exemplo do TDN).
func TestLeva8cNamespaceClasseEmDois(t *testing.T) {
	a := [2]string{"a.tlpp", `
namespace ns.a

Class Coisa
  Method New()
  Method Nome()
EndClass

Method New() Class Coisa
Return Self

Method Nome() Class Coisa
Return "A"
`}
	b := [2]string{"b.tlpp", `
namespace ns.b

Class Coisa
  Method New()
  Method Nome()
EndClass

Method New() Class Coisa
Return Self

Method Nome() Class Coisa
Return "B"
`}
	app := [2]string{"app.tlpp", `
using namespace ns.b

User Function Main()
  ConOut(ns.a.Coisa():New():Nome() + ns.b.Coisa():New():Nome() + Coisa():New():Nome())
Return
`}
	out, err := rodaProjeto8c(t, "U_Main", a, b, app)
	if err != nil {
		t.Fatal(err)
	}
	if out != "ABB" {
		t.Fatalf("saída = %q", out)
	}
}
