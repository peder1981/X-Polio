package vm

// Leva 7 — saída PDF das impressoras gráficas (TMSPrinter/FWMsPrinter):
// SayBitmap embute a imagem e Code128/Code128B/Code128C/Int25 desenham as
// barras como retângulos; o QRCode (leva 10) usa o codificador próprio.

import (
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// sayBitmap(nLin, nCol, cArquivo, nLarg, nAlt): posição e tamanho em pixels de
// 300 dpi, como Say/Box. Sem largura/altura usa o tamanho nativo da imagem a
// 300 dpi. Arquivo inexistente ou formato ilegível não desenha e não gera
// erro (o Protheus também segue em frente).
func (p *printer) sayBitmap(args []advplrt.Value) {
	path := normPath(strings.TrimSpace(getArgString(args, 2, "")))
	if path == "" {
		return
	}
	im, err := loadPdfImage(path)
	if err != nil {
		return
	}
	w, h := px(getArg(args, 3)), px(getArg(args, 4))
	if w <= 0 {
		w = float64(im.w) * 72 / prnDPI
	}
	if h <= 0 {
		h = float64(im.h) * 72 / prnDPI
	}
	pg := p.page()
	pg.image(p.doc.addImage(im), px(getArg(args, 1)), px(getArg(args, 0)), w, h)
}

// Int25: pares de dígitos entrelaçados (barra do primeiro, espaço do
// segundo); largo = 3 módulos.
var l7Int25Pad = [10]string{"nnwwn", "wnnnw", "nwnnw", "wwnnn", "nnwnw", "wnwnn", "nwwnn", "nnnww", "wnnwn", "nwnwn"}

func l7Int25Larguras(s string) ([]int, error) {
	if len(s) == 0 {
		return nil, fmt.Errorf("Int25: código vazio")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return nil, fmt.Errorf("Int25: caractere %q não numérico", r)
		}
	}
	if len(s)%2 == 1 {
		s = "0" + s
	}
	n := func(c byte) int {
		if c == 'w' {
			return 3
		}
		return 1
	}
	w := []int{1, 1, 1, 1}
	for i := 0; i < len(s); i += 2 {
		a, b := l7Int25Pad[s[i]-'0'], l7Int25Pad[s[i+1]-'0']
		for k := 0; k < 5; k++ {
			w = append(w, n(a[k]), n(b[k]))
		}
	}
	return append(w, 3, 1, 1), nil
}

// codigoBarras: (nLin, nCol, cCodigo, nLarg, nAlt, lLegenda, oFonte). Linha e
// coluna em pixels de 300 dpi; nLarg é a largura do módulo e nAlt a altura da
// barra, ambos em cm (padrões 0,025 e 1,0, como o MsBar).
// ponytail: unidades de nLarg/nAlt não medidas no Protheus (ver abaixo o caso de 4 argumentos).
func (p *printer) codigoBarras(method string, args []advplrt.Value) error {
	codigo := getArgString(args, 2, "")
	var w []int
	var err error
	switch method {
	case "INT25":
		w, err = l7Int25Larguras(codigo)
	default:
		var vals []int
		modo := byte(0)
		if method == "CODE128B" || method == "CODE128C" {
			modo = method[len(method)-1]
		}
		if vals, err = l7Code128Valores(codigo, modo); err == nil {
			for _, x := range vals {
				for _, c := range l6Code128[x] {
					w = append(w, int(c-'0'))
				}
			}
		}
	}
	if err != nil {
		return err
	}
	const cm = 72 / 2.54
	mod, altura := 0.025*cm, 1.0*cm
	if x := advplrt.ToFloat(getArg(args, 3)); x > 0 {
		mod = x * cm
	}
	if x := advplrt.ToFloat(getArg(args, 4)); x > 0 {
		altura = x * cm
	}
	// Code128/B/C com 4 argumentos (nLin, nCol, cCodigo, nAlt): o 4º é a altura
	// em pixels, como no exemplo do TDN (Code128c(200, 10, '1234567', 50)) e
	// nos fontes do corpus (valores 15 a 50). Com 5 ou mais, ficam módulo e
	// altura em cm.
	// ponytail: não medido no Protheus (o Docker não tem o gerador de PDF).
	if len(args) == 4 && method != "INT25" {
		if x := advplrt.ToFloat(getArg(args, 3)); x > 0 {
			mod, altura = 0.025*cm, px(getArg(args, 3))
		}
	}
	x, y := px(getArg(args, 1)), px(getArg(args, 0))
	l6BarraDesenha(p, w, x, y, altura, mod)
	if optBool(args, 5, false) {
		f := fontOf(getArg(args, 6))
		p.page().text(x, y+altura+f.size, f.size, f.pdf(), codigo)
	}
	return nil
}
