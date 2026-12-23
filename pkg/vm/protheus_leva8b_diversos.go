package vm

// Leva 8B — SET KEY, SET MESSAGE/CURSOR/COLOR/PRINT/RESOURCES, MENU ITEM,
// DBADDTREE e os comandos de bloco sem saída de tela (WEB EXTENDED,
// PANELONLINE).

import (
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

func (v *VM) registerLeva8bDiversos(n map[string]nativeFn) {
	// SetKey(nKey [, bBloco]): como no Clipper, devolve o bloco anterior da tecla
	// (Nil se não havia) e, com o 2º argumento, troca; bloco Nil desliga a tecla.
	// A tela web não repassa teclas ao programa: a tabela só guarda o que foi ligado.
	n["SETKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		e := v.l8Est()
		k := advplrt.ToFloat(getArg(args, 0))
		ant, ok := e.teclas[k]
		if !ok {
			ant = advplrt.Nil
		}
		if len(args) > 1 {
			if isBlock(args[1]) {
				e.teclas[k] = args[1]
			} else {
				delete(e.teclas, k)
			}
		}
		return ant, nil
	}

	// SET PRINT ON/OFF: mesmo efeito de SET PRINTER (sem impressora de console).
	n["SET_PRINT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// SET COLOR TO <spec>: cores de console; a tela web não usa.
	n["SET_COLOR"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// SET CURSOR ON/OFF: SetCursor(1|0), como o #command do Clipper.
	n["SET_CURSOR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := 0.0
		if advplrt.ToBool(getArg(args, 0)) {
			x = 1
		}
		return v.callNat("SETCURSOR", advplrt.NewNumber(x))
	}
	// SET RESOURCES TO <arq>: recursos (RPO de bitmaps) não existem aqui.
	n["SET_RESOURCES"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// SET MESSAGE OF oWnd TO cMsg: oWnd:oMsgBar := TMsgBar():New(oWnd, cMsg, ...).
	n["SET_MESSAGE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		wnd, ok := getArg(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, nil
		}
		bar := l8Novo("TMsgBar")
		bar.SetProp("OWND", wnd)
		bar.SetProp("CMSG", getArg(args, 1))
		wnd.SetProp("OMSGBAR", bar)
		return advplrt.Nil, nil
	}

	// MENUITEM "texto" ACTION bloco: acumula os itens do menu em construção.
	n["MENU_ITEM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		it := advplrt.NewObject("TMenuItem", nil)
		it.SetProp("CPROMPT", getArg(args, 0))
		if p := v.l8Pares(args, 1); p["ACTION"] != nil {
			it.SetProp("BACTION", p["ACTION"])
		}
		e := v.l8Est()
		e.itens = append(e.itens, it)
		return it, nil
	}

	// DBADDTREE/DBADDITEM oTree PROMPT cTexto [RESOURCE r1,r2] [FILE b1,b2] [CARGO x] [OPENED]: acrescenta o nó.
	n["DB_ADD_TREE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 0)
		tree, ok := p["TREE"].(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, nil
		}
		no := advplrt.NewObject("TTreeNode", nil)
		no.SetProp("CPROMPT", orNil(p["PROMPT"]))
		no.SetProp("CCARGO", orNil(p["CARGO"]))
		no.SetProp("ARESOURCES", orNil(p["RESOURCE"]))
		no.SetProp("LOPENED", advplrt.NewBool(hasKey(p, "OPENED")))
		no.SetProp("ABITMAPS", orNil(p["BITMAP"]))              // FILE/BITMAP (dbtree.ch)
		no.SetProp("LITEM", advplrt.NewBool(hasKey(p, "ITEM"))) // DBADDITEM
		nos, _ := tree.Props["ANODES"].(*advplrt.ArrayValue)
		if nos == nil {
			nos = advplrt.NewArray(nil)
		}
		nos.Elements = append(nos.Elements, no)
		tree.SetProp("ANODES", nos)
		return advplrt.Nil, nil
	}

	// WEB EXTENDED INIT/END e PANELONLINE: blocos de ambiente web sem saída de tela.
	n["WEB_EXTENDED"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["PANELONLINE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
}
