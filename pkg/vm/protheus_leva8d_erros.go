package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Erros de método e atributo inexistentes, medidos no Protheus (AppServer
// 7.00.210324P) com ErrorBlock + Begin Sequence:
//   - método:   "Cannot find method CLASSE:METODO", GenCode 13, SubCode 0;
//   - atributo: "invalid property NOME",            GenCode 14, SubCode 0.
//
// Os dois são capturáveis (ErrorBlock, Begin Sequence/Recover, Try/Catch):
// por isso são *advplrt.ErrorValue, não erros Go.
const (
	genCodeSemMetodo      = 13
	genCodeSemPropriedade = 14
)

// errSemMetodo: erro medido para método que a classe do objeto não tem.
func errSemMetodo(obj *advplrt.ObjectValue, method string) *advplrt.ErrorValue {
	classe := ""
	if obj != nil {
		classe = obj.ClassName
	}
	return errSemMetodoEm(classe, method)
}

func errSemMetodoEm(classe, method string) *advplrt.ErrorValue {
	e := advplrt.NewError("Cannot find method " + strings.ToUpper(classe) + ":" + strings.ToUpper(method))
	e.GenCode = genCodeSemMetodo
	return e
}

// errSemPropriedade: erro medido para atributo inexistente.
func errSemPropriedade(nome string) *advplrt.ErrorValue {
	e := advplrt.NewError("invalid property " + strings.ToUpper(nome))
	e.GenCode = genCodeSemPropriedade
	return e
}

// propInexistente decide se ler/gravar o atributo `nome`, ausente de
// o.Props, é erro. Vale para o JsonObject (medido: oJ:cNaoTem e
// oJ:cNaoTem := 1 dão erro; os colchetes não passam por aqui) e para
// classes de usuário cuja hierarquia está toda no bytecode, sem raiz nativa
// e sem estado nativo: o atributo precisa estar declarado (Data) na classe
// ou num ancestral. Hierarquia com pai fora do bytecode (FWModelEvent,
// classe de outro programa...) fica sem checagem: os atributos herdados
// não são conhecidos.
// ponytail: objetos nativos (TReport, MVC, tela...) não são checados: os
// modelos deles não semeiam todos os atributos documentados, e um atributo
// legítimo não semeado viraria erro.
func (v *VM) propInexistente(o *advplrt.ObjectValue, nome string) error {
	if o.ClassName == "JsonObject" {
		return errSemPropriedade(nome)
	}
	if o.Native != nil || v.bc == nil {
		return nil
	}
	if _, ok := v.bcClassInfo(o.ClassName); !ok {
		return nil
	}
	seen := map[string]bool{}
	for cur := o.ClassName; cur != ""; {
		up := strings.ToUpper(cur)
		if seen[up] {
			return nil
		}
		seen[up] = true
		cls, ok := v.bcClassInfo(cur)
		if !ok {
			return nil // pai fora do bytecode: atributos desconhecidos
		}
		for k := range cls.Properties {
			if strings.EqualFold(k, nome) {
				return nil
			}
		}
		cur = cls.Parent
	}
	return errSemPropriedade(nome)
}

// metodos monta um conjunto de nomes de método (em maiúsculas).
func metodos(nomes ...string) map[string]bool {
	m := make(map[string]bool, len(nomes))
	for _, n := range nomes {
		m[strings.ToUpper(n)] = true
	}
	return m
}

// semEfeito: método legítimo da classe sem efeito fora da tela devolve Nil;
// qualquer outro dá o erro medido de método inexistente.
func (v *VM) semEfeito(obj *advplrt.ObjectValue, method string, lista map[string]bool) error {
	if lista[method] {
		v.push(advplrt.Nil)
		return nil
	}
	return errSemMetodo(obj, method)
}

// semEfeitoVal: o mesmo de semEfeito para despachantes que devolvem valor.
func semEfeitoVal(obj *advplrt.ObjectValue, method string, lista map[string]bool) (advplrt.Value, error) {
	if lista[method] {
		return advplrt.Nil, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// l8dJsonObject: métodos do JsonObject que faltavam; o resto dá o erro
// medido (Cannot find method JSONOBJECT:X).
func (v *VM) l8dJsonObject(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "GETJSONVALUE":
		// GetJsonValue(cChave, @xValor, @cTipo) -> lAchou (chave com caixa
		// exata, como nos colchetes).
		val, ok := obj.Props[getArgString(args, 0, "")]
		if !ok {
			v.push(advplrt.False)
			return nil
		}
		tipo := "U"
		if !advplrt.IsNil(val) {
			if r, err := v.callNat("VALTYPE", val); err == nil {
				tipo = advplrt.ToString(r)
			}
		}
		v.gravaRefArg(1, val)
		v.gravaRefArg(2, advplrt.NewString(tipo))
		v.push(advplrt.True)
		return nil
	case "GETJSONOBJECT":
		// GetJsonObject(cChave) -> o valor da chave (Nil quando não existe).
		if val, ok := obj.Props[getArgString(args, 0, "")]; ok {
			v.push(val)
		} else {
			v.push(advplrt.Nil)
		}
		return nil
	}
	return errSemMetodo(obj, method)
}

// semClassName: classes nativas medidas sem o método ClassName no Protheus.
var semClassName = map[string]bool{"JSONOBJECT": true, "JSON": true, "TFONT": true}

// l8dClassName: ClassName() dos objetos nativos (TSrvObject:ClassName na
// documentação: oObject:ClassName() -> "TButton") quando o despachante da
// classe não o trata.
// ponytail: só objeto nativo; a grafia é a do nome canônico da classe, como
// no exemplo da documentação (não medido nas demais classes).
func (v *VM) l8dClassName(obj *advplrt.ObjectValue, method string, err error) error {
	ev, ok := err.(*advplrt.ErrorValue)
	if !ok || ev.GenCode != genCodeSemMetodo || !strings.EqualFold(method, "CLASSNAME") {
		return err
	}
	if _, user := v.bcClassInfo(obj.ClassName); user {
		return err
	}
	// medido: JsonObject e TFont não têm ClassName (Cannot find method)
	if semClassName[strings.ToUpper(obj.ClassName)] {
		return err
	}
	v.push(advplrt.NewString(obj.ClassName))
	return nil
}
