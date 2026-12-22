package parser

import (
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// O compilador do Protheus recusa bloco de controle sem fechamento
// (C2024 Unclosed control structures) e lista de parâmetros sem ")"
// (C2002 unbalanced parentesis) — medido no AppServer 7.00.210324P.
// Antes o X-Polio fechava o bloco sozinho na próxima função ou no fim do
// arquivo, e o check passava.
func TestBlocoSemFechamentoEhErro(t *testing.T) {
	casos := map[string]string{
		"If":             "  If .T.\n    x := 1\n",
		"While":          "  While .T.\n    x := 1\n",
		"For":            "  For x := 1 To 2\n    y := 1\n",
		"Do Case":        "  Do Case\n  Case .T.\n    x := 1\n",
		"Begin Sequence": "  Begin Sequence\n    x := 1\n",
		"Try":            "  Try\n    x := 1\n",
	}
	for nome, corpo := range casos {
		for _, depois := range []string{"", "\nUser Function B()\nReturn\n"} {
			src := "User Function A()\n  Local x, y\n" + corpo + "Return\n" + depois
			_, err := parseSrc(t, src)
			if err == nil {
				t.Errorf("%s sem fechamento (seguido de %q) deveria dar erro", nome, depois)
				continue
			}
			if !strings.Contains(err.Error(), "sem fechamento") || !strings.Contains(err.Error(), "linha 3") {
				t.Errorf("%s: erro deveria citar o bloco aberto na linha 3: %v", nome, err)
			}
		}
	}
}

func TestParametrosSemFechaParentesesEhErro(t *testing.T) {
	for _, src := range []string{
		"User Function A(nA\nReturn nA\n",
		"User Function A(nA\nReturn nA\n\nUser Function B()\nReturn\n",
		"Static Function A(nA, nB\nReturn nA\n",
	} {
		if _, err := parseSrc(t, src); err == nil || !strings.Contains(err.Error(), ")") {
			t.Errorf("parâmetros sem ')' deveriam dar erro citando ')': %v\n%s", err, src)
		}
	}
}

// Blocos bem fechados, inclusive com os fechamentos alternativos reais,
// continuam passando.
func TestBlocosFechadosContinuamValidos(t *testing.T) {
	src := "User Function A(nA, nB)\n  Local x, y\n" +
		"  If .T.\n    x := 1\n  End If\n" +
		"  If .T.\n    x := 1\n  End\n" +
		"  While .F.\n  End While\n" +
		"  For x := 1 To 2\n  Next x\n" +
		"  Do Case\n  Case .T.\n    x := 1\n  EndCase\n" +
		"  Begin Sequence\n    x := 1\n  End Sequence\n" +
		"Return\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

// `COPY TO ... VIA "TOPCONN"` como última linha do For: o `Next _nX` da
// linha seguinte era lido como a cláusula NEXT do comando (fonte real).
func TestCopyToNaoEngoleNextDoFor(t *testing.T) {
	src := "User Function A()\n  Local _nX\n  For _nX := 1 To 2\n    COPY TO (\"SF4\") VIA \"TOPCONN\"\n  Next _nX\n" +
		"  COPY TO (\"SF5\") NEXT 10\nReturn\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

// `End Try` em duas palavras fecha o Try (fontes reais), com e sem Catch.
func TestEndTryEmDuasPalavras(t *testing.T) {
	for _, src := range []string{
		"User Function A()\n  Local x\n  Try\n    x := 1\n  Catch oErr\n    x := 2\n  End Try\nReturn x\n",
		"User Function A()\n  Local x\n  Try\n    x := 1\n  End Try\nReturn x\n",
		"User Function A()\n  Local x\n  TRY EXCEPTION\n    x := 1\n  CATCH EXCEPTION\n    x := 2\n  END TRY\nReturn x\n",
	} {
		if _, err := parseSrc(t, src); err != nil {
			t.Errorf("%v\n%s", err, src)
		}
	}
}

// Fechamentos e variações reais que o Protheus aceita (medido no AppServer
// 7.00.210324P com fontes de produção).
func TestFechamentosAceitosPeloProtheus(t *testing.T) {
	casos := map[string]string{
		"EndSequence numa palavra":   "User Function A()\n  Local x\n  Begin Sequence\n    x := 1\n  Recover\n    x := 2\n  EndSequence\nReturn x\n",
		"apóstrofo solto no Do Case": "User Function A()\n  Local x := 1, c\n  do case   '\n    case x = 1\n      c := 'a'\n  endcase\nReturn c\n",
		"endif com byte não-ASCII":   "User Function A()\n  Local x := 1\n  If x == 1\n    x := 2\n  endif\xca\nReturn x\n",
		"acento grave no tipo":       "Static Function A(oR as o`bject, cM as character)\nReturn cM\n",
	}
	for nome, src := range casos {
		if _, err := parseSrc(t, src); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}

// Abreviação de 4+ letras (regra do Clipper que o Protheus mantém) nos
// fechamentos e no Return: ENDI, ENDD, ENDC, RETU, OTHE (fontes reais).
func TestFechamentosAbreviados(t *testing.T) {
	src := "User Function A()\n  Local x := 1\n  If x == 1\n    x := 2\n  EndI\n" +
		"  While x > 5\n    x--\n  EndD\n" +
		"  Do Case\n  Case x == 2\n    x := 3\n  Othe\n    x := 4\n  EndC\nRetu x\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

// Return sem valor não leva o comando da linha seguinte como valor.
func TestReturnSemValorNaoEngoleProximaLinha(t *testing.T) {
	src := "User Function A()\n  Local a := .T., c\nReturn\n  If a\n    c := 1\n  End If\nReturn\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

// Código depois do Return no nível da função é morto: faz parte da função
// (o Protheus compila e checa a sintaxe), mas não vira statement de topo.
func TestCodigoDepoisDoReturnEhMorto(t *testing.T) {
	toks, err := lexer.Tokenize("User Function A()\n  ConOut(\"vivo\")\nReturn\n  ConOut(\"morto\")\n", "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.Body) != 0 || prog.Functions[0].ReturnExpr != nil {
		t.Fatalf("código morto virou valor do Return ou statement de topo: ret=%#v topo=%d",
			prog.Functions[0].ReturnExpr, len(prog.Body))
	}
}

// Return dentro de bloco, sem valor na mesma linha: a linha seguinte é
// outro comando, não o valor do Return.
func TestReturnAninhadoSemValor(t *testing.T) {
	toks, _ := lexer.Tokenize("User Function A()\n  Local l := .T.\n  If l\n    Return\n    l := .F.\n  EndIf\nReturn l\n", "t.prw")
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	ifs := prog.Functions[0].Body[len(prog.Functions[0].Body)-1].(*ast.IfStmt)
	if r, ok := ifs.ThenBody[0].(*ast.ReturnStmt); !ok || r.Value != nil || len(ifs.ThenBody) != 2 {
		t.Fatalf("Return engoliu a linha seguinte: %#v", ifs.ThenBody)
	}
}

// Menu legado com submenu e MENUITEM sem texto (fonte real): o MENUITEM
// sozinho não leva o ENDMENU da linha de baixo, e o submenu tem o próprio
// ENDMENU.
func TestMenuComSubmenuEItemVazio(t *testing.T) {
	src := "User Function A()\n  Local l := .T., oMenu\n  If l\n" +
		"    MENU oMenu IMAGE \"x\"\n      MENUITEM \"a\"\n      MENU\n        MENUITEM\n      ENDMENU\n      MENUITEM \"b\"\n    ENDMENU\n" +
		"  EndIf\n  MENUITEM\nReturn l\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	body := prog.Functions[0].Body
	if len(body) != 3 { // Local, If, MENUITEM
		t.Fatalf("esperava 3 statements no corpo, veio %d", len(body))
	}
}

// Begin Transaction é comando do pré-processador no Protheus (BeginTran/
// EndTran), não estrutura: o fonte pode fechar o If antes do End
// Transaction (fonte real que o Protheus compila).
func TestBeginTransactionForaDeEstrutura(t *testing.T) {
	src := "User Function A()\n  Local l := .T.\n  If l\n    Begin Transaction\n    l := .F.\n  End If\n" +
		"  If !l\n    End Transaction\n  EndIf\nReturn l\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	var nomes []string
	var anda func([]ast.Statement)
	anda = func(ss []ast.Statement) {
		for _, s := range ss {
			switch x := s.(type) {
			case *ast.ExprStmt:
				if c, ok := x.Expr.(*ast.CallExpr); ok {
					nomes = append(nomes, c.Name)
				}
			case *ast.IfStmt:
				anda(x.ThenBody)
			}
		}
	}
	anda(prog.Functions[0].Body)
	if strings.Join(nomes, ",") != "BEGINTRAN,ENDTRAN" {
		t.Fatalf("chamadas: %v", nomes)
	}
}

// Menu de barra com código dentro (fonte real): For/If entre MENU e
// ENDMENU, com MENU aninhado em ramos diferentes de um If e um só ENDMENU.
func TestMenuComCodigoDentro(t *testing.T) {
	src := "User Function A()\n  Local oMenu, nI, l := .T.\n  MENU oMenu IMAGE \"x\"\n" +
		"  For nI := 1 To 2\n    If l\n      MENUITEM \"a\"\n      MENU\n    Else\n      MENUITEM \"b\" DISABLED\n      MENU\n      MENUITEM\n    EndIf\n    ENDMENU\n  Next\n  ENDMENU\nReturn l\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

// O código morto depois do Return para na anotação da função seguinte
// (`@Get(...)` antes de `User Function`): a anotação é da próxima função.
func TestCodigoMortoParaNaAnotacao(t *testing.T) {
	src := "User Function A()\nReturn\n\n@Get(\"/x\")\nUser Function B()\nReturn 1\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.Functions) != 2 || len(prog.Functions[1].Annotations) != 1 {
		t.Fatalf("anotação perdida: funções=%d", len(prog.Functions))
	}
}

// EndTry numa palavra não leva o Try da linha de baixo.
func TestEndTryNaoEngoleTrySeguinte(t *testing.T) {
	src := "User Function A()\n  Local e\n  Try\n    x := 1\n  Catch e\n  EndTry\n  Try\n    x := 2\n  Catch e\n  EndTry\nReturn\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(prog.Functions[0].Body); n != 3 { // Local + 2 Try
		t.Fatalf("esperava 3 statements, veio %d", n)
	}
}
