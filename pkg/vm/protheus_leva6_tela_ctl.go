package vm

// Leva 6 — controles visuais que o X-Polio não desenha: o objeto guarda os
// argumentos do New e responde aos métodos sem efeito na tela web. O botão
// bitmap (TBtnBmp2) vira um botão do diálogo; os demais só mantêm estado.

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6Ctl é o estado Go de um controle visual de classe nativa.
type l6Ctl struct {
	classe string
	dlg    *webDialog
}

// l6CtlClasses: classe -> posição do argumento do bloco de ação (-1: nenhum)
// e da mensagem do botão.
var l6CtlClasses = []string{
	"TBtnBmp2", "TMeter", "FWBreadCrumb", "MsMGet", "MsGetDB", "FWLegend",
	"FWFormContainer", "FWChartPie", "DbTree", "XTree", "TScrollBar",
	"TMDIFrame", "TMDIChild", "FWBrwRelation",
}

// New guarda as propriedades e liga o controle ao diálogo (a janela vem nos
// argumentos ou é a corrente). Sem interface dá o erro de job.
func (c *l6Ctl) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		if err := v.l6TelaVisual(); err != nil {
			return advplrt.Nil, err
		}
		for _, a := range args {
			if d := v.dialogOf(a); d != nil && a != nil {
				if o, ok := a.(*advplrt.ObjectValue); ok && o.Native == d {
					c.dlg = d
					break
				}
			}
		}
		if c.dlg == nil {
			c.dlg = v.curDialog
		}
		if strings.EqualFold(c.classe, "TBtnBmp2") {
			// New(nRow, nCol, nWidth, nHeight, cRes1, cRes2, cRes3, bAction, oWnd, cMsg, bWhen)
			titulo := strings.TrimSpace(getArgString(args, 9, ""))
			if titulo == "" {
				titulo = strings.TrimSpace(getArgString(args, 4, ""))
			}
			if isBlock(getArg(args, 7)) {
				addDlgButton(c.dlg, titulo, getArg(args, 7))
			}
		}
		return obj, nil
	case "ISENABLED", "LACTIVE":
		return advplrt.True, nil
	}
	return advplrt.Nil, nil // Refresh, Hide, Show, SetFocus, Set...: sem efeito na tela web
}

func (v *VM) registerLeva6TelaCtl(n map[string]nativeFn) {
	for _, cl := range l6CtlClasses {
		cl := cl
		n[strings.ToUpper(cl)] = func(args []advplrt.Value) (advplrt.Value, error) {
			o := advplrt.NewObject(cl, nil)
			o.Native = &l6Ctl{classe: cl}
			return o, nil
		}
	}
}
