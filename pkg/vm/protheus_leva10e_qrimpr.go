package vm

// QRCode nas impressoras gráficas (FWMsPrinter/TMSPrinter) e o controle
// FWQRCode de tela.

import (
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// qrCode(nLin, nCol, cTexto, nLado): desenha o QR Code como retângulos, num
// quadrado de nLado pixels (300 dpi, como Say/Box) a partir de (nLin, nCol),
// sem margem de silêncio. Nível de correção M. Texto vazio ou grande demais
// não desenha.
// ponytail: o Protheus não pôde ser medido (o Docker não tem o executável do
// gerador de PDF); nível de correção, margem e tamanho padrão são suposições.
func (p *printer) qrCode(args []advplrt.Value) {
	texto := getArgString(args, 2, "")
	if texto == "" {
		return
	}
	m, err := qrCodifica([]byte(texto), qrM, -1)
	if err != nil {
		return
	}
	lado := px(getArg(args, 3))
	if lado <= 0 {
		lado = 100 * 72 / prnDPI
	}
	mod := lado / float64(len(m))
	x0, y0 := px(getArg(args, 1)), px(getArg(args, 0))
	pg := p.page()
	for r, linha := range m {
		for c := 0; c < len(linha); c++ {
			if !linha[c] {
				continue
			}
			ini := c
			for c+1 < len(linha) && linha[c+1] {
				c++
			}
			pg.rect(x0+float64(ini)*mod, y0+float64(r)*mod, float64(c-ini+1)*mod, mod, true)
		}
	}
}

// l10eQRCtl é o FWQRCode de tela: guarda o texto e não desenha nada fora da
// interface; os métodos devolvem NIL.
type l10eQRCtl struct{ texto string }

func (q *l10eQRCtl) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if method == "NEW" {
		q.texto = getArgString(args, 2, "")
		return obj, nil
	}
	return advplrt.Nil, nil
}

func l10eNewQR() *advplrt.ObjectValue {
	obj := advplrt.NewObject("FWQRCode", nil)
	obj.Native = &l10eQRCtl{}
	return obj
}

func init() { registerNativeBase("FWQRCODE", l10eNewQR) }
