package compiler

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
)

// Resolução de nomes TLPP com namespace (TDN "Namespace"):
//   - de outro fonte, a função é chamada qualificada (ns.Func(), ns.U_Func())
//     ou pelo nome curto com `using namespace ns`;
//   - no próprio fonte, o nome curto acha a função do namespace do fonte,
//     que vence o using.
// Além disso, o X-Polio aceita o nome curto sem using quando só um
// namespace do projeto declara aquele nome (compatibilidade com o que já
// rodava). Com dois ou mais, o nome curto fica ambíguo e a chamada dá o
// "cannot find function" de nome inexistente.

// aliasNS guarda o nome curto (sem namespace) das funções ou classes de
// namespace registradas no projeto.
type aliasNS struct {
	chave map[string]string // NOME em maiúsculas -> chave em uso no registro
	amb   map[string]bool   // NOME declarado em mais de um namespace
}

// registra põe o nome curto no registro, se ninguém mais o usa: uma
// declaração sem namespace (presente em files) vence; um segundo namespace
// com o mesmo nome torna o curto ambíguo e o tira do registro.
func registra[T any](a *aliasNS, reg map[string]T, files map[string]string, curto string, val T) {
	up := strings.ToUpper(curto)
	if _, global := files[up]; global {
		return
	}
	if a.amb[up] {
		return
	}
	if a.chave == nil {
		a.chave, a.amb = map[string]string{}, map[string]bool{}
	}
	if k, ok := a.chave[up]; ok {
		delete(reg, k)
		delete(a.chave, up)
		a.amb[up] = true
		return
	}
	reg[curto] = val
	a.chave[up] = curto
}

// cedeAoGlobal tira o nome curto de namespace quando aparece uma
// declaração sem namespace com o mesmo nome.
func cedeAoGlobal[T any](a *aliasNS, reg map[string]T, nome string) {
	up := strings.ToUpper(nome)
	if k, ok := a.chave[up]; ok {
		delete(reg, k)
		delete(a.chave, up)
	}
}

func (a *aliasNS) registra(reg any, files map[string]string, curto string, val any) {
	switch r := reg.(type) {
	case map[string]*FunctionInfo:
		registra(a, r, files, curto, val.(*FunctionInfo))
	case map[string]*ClassInfo:
		registra(a, r, files, curto, val.(*ClassInfo))
	}
}

func (a *aliasNS) cedeAoGlobal(reg any, nome string) {
	switch r := reg.(type) {
	case map[string]*FunctionInfo:
		cedeAoGlobal(a, r, nome)
	case map[string]*ClassInfo:
		cedeAoGlobal(a, r, nome)
	}
}

// nsQualifica prefixa o namespace, quando há.
func nsQualifica(ns, nome string) string {
	if ns == "" {
		return nome
	}
	return ns + "." + nome
}

// semProprioNS tira o namespace do fonte de um nome qualificado com ele
// ("minha.lib.Interna" no fonte de namespace minha.lib -> "Interna"), para
// achar a Static Function do arquivo.
func (c *Compiler) semProprioNS(nome string) string {
	if c.namespace == "" || len(nome) <= len(c.namespace)+1 {
		return nome
	}
	if nome[len(c.namespace)] == '.' && strings.EqualFold(nome[:len(c.namespace)], c.namespace) {
		return nome[len(c.namespace)+1:]
	}
	return nome
}

// resolveNS procura o nome curto no namespace do fonte e depois nos
// `using namespace`. amb indica dois ou mais using com o nome.
func resolveNS(nome, proprio string, usings []string, acha func(string) (string, bool)) (key string, ok, amb bool) {
	if proprio != "" {
		if k, achou := acha(proprio + "." + nome); achou {
			return k, true, false
		}
	}
	for _, u := range usings {
		k, achou := acha(u + "." + nome)
		if !achou {
			continue
		}
		if key != "" && !strings.EqualFold(k, key) {
			return "", false, true
		}
		key = k
	}
	return key, key != "", false
}

// compileCallNS compila a chamada pelo nome curto quando o fonte tem
// namespace ou using namespace e o nome é de função ou classe de um deles.
// handled=false deixa a chamada seguir a resolução comum.
func (c *Compiler) compileCallNS(e *ast.CallExpr) (bool, error) {
	if strings.Contains(e.Name, ".") || (c.namespace == "" && len(c.usingNamespaces) == 0) {
		return false, nil
	}
	if k, ok, amb := resolveNS(e.Name, c.namespace, c.usingNamespaces, c.bc.ResolveFuncExato); ok || amb {
		if err := c.compileArgs(e.Args); err != nil {
			return true, err
		}
		if amb {
			// Ambígua: chamada pelo nome qualificado inexistente não serve
			// (a VM mostraria outro nome); o nome curto não está no
			// registro, então a VM dá o "cannot find function" de sempre.
			c.emit(OP_CALL_NATIVE, 0, len(e.Args), e.Name, e.Loc.Line)
		} else {
			c.emit(OP_CALL_FUNC, 0, len(e.Args), k, e.Loc.Line)
		}
		return true, nil
	}
	if k, ok, _ := resolveNS(e.Name, c.namespace, c.usingNamespaces, c.classKey); ok {
		if err := c.compileArgs(e.Args); err != nil {
			return true, err
		}
		c.emit(OP_NEW_INSTANCE, 0, len(e.Args), k, e.Loc.Line)
		return true, nil
	}
	return false, nil
}
