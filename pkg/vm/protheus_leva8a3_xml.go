package vm

import (
	"os"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Funções do xmlxfun.ch e do apwebex.ch chamadas pela DSL (leva 8, frente
// A3). XMLStr/XMLFile montam a árvore do XmlParser; o resultado do parse
// fica em XMLError() com os códigos XERROR_* do include. Não medido no
// Protheus: o que cada uma faz além de ligar o parser existente.

// a3XmlCaminho: o nó no caminho `_A:_B` a partir do objeto, e o pai.
func a3XmlCaminho(raiz *advplrt.ObjectValue, caminho string) (pai *advplrt.ObjectValue, chave string, no advplrt.Value) {
	cur := raiz
	partes := strings.Split(strings.ToUpper(strings.TrimSpace(caminho)), ":")
	for i, p := range partes {
		p = strings.TrimSpace(p)
		if p == "" || cur == nil {
			return nil, "", nil
		}
		x, ok := cur.Props[p]
		if !ok {
			return nil, "", nil
		}
		if i == len(partes)-1 {
			return cur, p, x
		}
		o, _ := x.(*advplrt.ObjectValue)
		cur = o
	}
	return nil, "", nil
}

func (v *VM) a3XmlErro(cod int) {
	v.saida().xmlErro = cod
}

// a3XmlMonta: XmlParser do texto e, para cada caminho de SETASARRAY e de
// OPTIONAL, o nó vira array (como XmlNode2Arr). Caminho ausente em
// SETASARRAY é erro; em OPTIONAL é ignorado.
func (v *VM) a3XmlMonta(fn, src string, args []advplrt.Value) (advplrt.Value, error) {
	if advplrt.ToBool(getArg(args, 3)) {
		return advplrt.Nil, advplrt.NewError(fn + ": ONLYFIRSTNODE não é suportado pelo X-Polio")
	}
	doc, msg := l6xmlParse(l6xmlEntrada([]byte(src)))
	if doc == nil || msg != "" {
		v.a3XmlErro(3) // XERROR_INVALID_XML
		return advplrt.Nil, nil
	}
	for i, lista := range []advplrt.Value{getArg(args, 1), getArg(args, 2)} {
		for _, c := range arr(lista) {
			cam := advplrt.ToString(c)
			pai, chave, no := a3XmlCaminho(doc, cam)
			if pai == nil {
				if i == 0 {
					return advplrt.Nil, advplrt.NewError(fn + ": SETASARRAY " + cam + " não existe no XML")
				}
				continue
			}
			if o, ok := no.(*advplrt.ObjectValue); ok {
				pai.SetProp(chave, advplrt.NewArray([]advplrt.Value{o}))
			}
		}
	}
	v.a3XmlErro(0)
	return doc, nil
}

func (v *VM) registerLeva8a3Xml(n map[string]nativeFn) {
	// XMLStr(cXml, aSetAsArray, aOptional, lOnlyFirst): CREATE o XMLSTRING.
	n["XMLSTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.a3XmlMonta("XMLStr", advplrt.ToString(getArg(args, 0)), args)
	}
	// XMLFile(cArq, ...): CREATE o XMLFILE.
	n["XMLFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b, err := os.ReadFile(normPath(strings.TrimSpace(advplrt.ToString(getArg(args, 0)))))
		if err != nil {
			v.a3XmlErro(1) // XERROR_FILE_NOT_FOUND
			if !os.IsNotExist(err) {
				v.a3XmlErro(2) // XERROR_OPEN_ERROR
			}
			return advplrt.Nil, nil
		}
		return v.a3XmlMonta("XMLFile", string(b), args)
	}
	// XMLError(): resultado do último XMLStr/XMLFile (XERROR_*).
	n["XMLERROR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(float64(v.saida().xmlErro)), nil
	}
	// XMLSaveFil(oXml, cArq, lNewLine): grava no arquivo o texto do XMLSaveStr.
	n["XMLSAVEFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		sargs := []advplrt.Value{getArg(args, 0)}
		if len(args) > 2 && !advplrt.IsNil(args[2]) {
			sargs = append(sargs, args[2])
		}
		txt, err := v.callNat("XMLSAVESTR", sargs...)
		if err != nil {
			return advplrt.Nil, err
		}
		if err := os.WriteFile(normPath(advplrt.ToString(getArg(args, 1))), []byte(advplrt.ToString(txt)), 0o644); err != nil {
			return advplrt.Nil, advplrt.NewError("XMLSaveFil: " + err.Error())
		}
		return advplrt.True, nil
	}
	// XMLDltNode(cCaminho, @oXml): remove o nó do caminho (`_A:_B`).
	n["XMLDLTNODE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		raiz, ok := getArg(args, 1).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.False, nil
		}
		pai, chave, _ := a3XmlCaminho(raiz, advplrt.ToString(getArg(args, 0)))
		if pai == nil {
			return advplrt.False, nil
		}
		pai.DelProp(chave)
		return advplrt.True, nil
	}
	// ADDITEM e ADDNODE: o comportamento das funções do xmlxfun.prw não está
	// documentado nem foi medido; falham com o nome em vez de não fazer nada.
	for nome, cmd := range map[string]string{"XMLADDITEM": "ADDITEM", "XMLADDNODE": "ADDNODE"} {
		cmd := cmd
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			return advplrt.Nil, advplrt.NewError("comando " + cmd + " (xmlxfun.ch) não é suportado pelo X-Polio")
		}
	}

	// APWExInit(@cHtml, cFnStart): abertura do WEB EXTENDED INIT. Executa a
	// função de início (se houver); se ela devolve texto não vazio (a página
	// que substitui a pedida, ex.: login) ou .F., o texto vai para cHtml e o
	// bloco não executa. Inferido do apwebex.ch: não medido.
	n["APWEXINIT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		refs := append(v.refArgs[:0:0], v.refArgs...) // a função de início troca v.refArgs
		grava := func(x advplrt.Value) {
			if len(refs) > 0 && refs[0] != nil {
				refs[0].Set(x)
			}
		}
		if advplrt.IsNil(getArg(args, 0)) {
			grava(advplrt.NewString(""))
		}
		fn := strings.TrimSpace(advplrt.ToString(getArg(args, 1)))
		if advplrt.IsNil(getArg(args, 1)) || fn == "" {
			return advplrt.True, nil
		}
		fn = strings.TrimSuffix(fn, "()")
		r, err := v.evalMacroString(fn + "()")
		if err != nil {
			return advplrt.Nil, err
		}
		switch x := r.(type) {
		case *advplrt.StringValue:
			if x.Val != "" {
				grava(x)
				return advplrt.False, nil
			}
		case *advplrt.BoolValue:
			return x, nil
		}
		return advplrt.True, nil
	}
}
