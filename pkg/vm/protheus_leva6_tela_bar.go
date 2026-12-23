package vm

// Leva 6 — MsBar/MsBar3: código de barras desenhado como retângulos na
// página da impressora gráfica (TMSPrinter/FWMsPrinter). CODE128 e CODE39.

import (
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Code 128: larguras (barra, espaço, ...) de cada símbolo 0..105; o de parada
// (106) tem 7 larguras.
var l6Code128 = [107]string{
	"212222", "222122", "222221", "121223", "121322", "131222", "122213", "122312", "132212", "221213",
	"221312", "231212", "112232", "122132", "122231", "113222", "123122", "123221", "223211", "221132",
	"221231", "213212", "223112", "312131", "311222", "321122", "321221", "312212", "322112", "322211",
	"212123", "212321", "232121", "111323", "131123", "131321", "112313", "132113", "132311", "211313",
	"231113", "231311", "112133", "112331", "132131", "113123", "113321", "133121", "313121", "211331",
	"231131", "213113", "213311", "213131", "311123", "311321", "331121", "312113", "312311", "332111",
	"314111", "221411", "431111", "111224", "111422", "121124", "121421", "141122", "141221", "112214",
	"112412", "122114", "122411", "142112", "142211", "241211", "221114", "413111", "241112", "134111",
	"111242", "121142", "121241", "114212", "124112", "124211", "411212", "421112", "421211", "212141",
	"214121", "412121", "111143", "111341", "131141", "114113", "114311", "411113", "411311", "113141",
	"114131", "311141", "411131", "211412", "211214", "211232", "2331112",
}

// l6Code128Valores codifica o texto: início B, ou C quando só há dígitos em
// número par; devolve os valores dos símbolos incluindo início, verificador
// e parada.
func l6Code128Valores(s string) ([]int, error) {
	return l7Code128Valores(s, 0)
}

// l7Code128Valores: modo 0 escolhe sozinho (C se só dígitos pares, senão B);
// 'B' e 'C' forçam o subconjunto. No C, número ímpar de dígitos ganha um
// zero à esquerda; caractere não numérico é erro.
func l7Code128Valores(s string, modo byte) ([]int, error) {
	var vals []int
	if modo == 'C' {
		if len(s)%2 == 1 {
			s = "0" + s
		}
		for _, r := range s {
			if r < '0' || r > '9' {
				return nil, fmt.Errorf("Code128C: caractere %q não numérico", r)
			}
		}
	}
	somenteDigitos := len(s) > 0 && len(s)%2 == 0
	if modo == 'B' {
		somenteDigitos = false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			somenteDigitos = false
		}
		if r < 32 || r > 126 {
			return nil, fmt.Errorf("MsBar: caractere %q fora do CODE128", r)
		}
	}
	if somenteDigitos {
		vals = append(vals, 105)
		for i := 0; i < len(s); i += 2 {
			vals = append(vals, int(s[i]-'0')*10+int(s[i+1]-'0'))
		}
	} else {
		vals = append(vals, 104)
		for _, r := range s {
			vals = append(vals, int(r)-32)
		}
	}
	sum := vals[0]
	for i, x := range vals[1:] {
		sum += (i + 1) * x
	}
	return append(vals, sum%103, 106), nil
}

// l6Code128Larguras: sequência de larguras de módulo, barra primeiro.
func l6Code128Larguras(s string) ([]int, error) {
	vals, err := l6Code128Valores(s)
	if err != nil {
		return nil, err
	}
	var w []int
	for _, x := range vals {
		for _, c := range l6Code128[x] {
			w = append(w, int(c-'0'))
		}
	}
	return w, nil
}

const l6Code39Alfa = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%*"

// padrões de 9 elementos (n = estreito, w = largo) alternando barra/espaço.
var l6Code39Pad = [44]string{
	"nnnwwnwnn", "wnnwnnnnw", "nnwwnnnnw", "wnwwnnnnn", "nnnwwnnnw", "wnnwwnnnn", "nnwwwnnnn", "nnnwnnwnw", "wnnwnnwnn", "nnwwnnwnn",
	"wnnnnwnnw", "nnwnnwnnw", "wnwnnwnnn", "nnnnwwnnw", "wnnnwwnnn", "nnwnwwnnn", "nnnnnwwnw", "wnnnnwwnn", "nnwnnwwnn", "nnnnwwwnn",
	"wnnnnnnww", "nnwnnnnww", "wnwnnnnwn", "nnnnwnnww", "wnnnwnnwn", "nnwnwnnwn", "nnnnnnwww", "wnnnnnwwn", "nnwnnnwwn", "nnnnwnwwn",
	"wwnnnnnnw", "nwwnnnnnw", "wwwnnnnnn", "nwnnwnnnw", "wwnnwnnnn", "nwwnwnnnn", "nwnnnnwnw", "wwnnnnwnn", "nwwnnnwnn", "nwnwnwnnn",
	"nwnwnnnwn", "nwnnnwnwn", "nnnwnwnwn", "nwnnwnwnn",
}

func l6Code39Larguras(s string) ([]int, error) {
	var w []int
	txt := "*" + strings.ToUpper(s) + "*"
	for i, r := range txt {
		k := strings.IndexRune(l6Code39Alfa, r)
		if k < 0 {
			return nil, fmt.Errorf("MsBar: caractere %q fora do CODE39", r)
		}
		for _, c := range l6Code39Pad[k] {
			if c == 'w' {
				w = append(w, 3)
			} else {
				w = append(w, 1)
			}
		}
		if i < len(txt)-1 {
			w = append(w, 1) // espaço entre caracteres
		}
	}
	return w, nil
}

// l6BarraDesenha põe as barras na página: x, y e altura em pontos; mod é a
// largura do módulo em pontos.
func l6BarraDesenha(p *printer, w []int, x, y, altura, mod float64) {
	for i, n := range w {
		if i%2 == 0 {
			p.page().rect(x, y, float64(n)*mod, altura, true)
		}
		x += float64(n) * mod
	}
}

// l6BarraTotal: soma dos módulos.
func l6BarraTotal(w []int) int {
	t := 0
	for _, n := range w {
		t += n
	}
	return t
}

func (v *VM) msBar(fn string, args []advplrt.Value, ix l6BarIdx) (advplrt.Value, error) {
	tipo := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	codigo := getArgString(args, 3, "")
	p, ok := nativeOf[*printer](getArg(args, 4))
	if !ok {
		return advplrt.Nil, advplrt.NewError("variable is not an object  on " + strings.ToUpper(fn))
	}
	var w []int
	var err error
	switch tipo {
	case "CODE128", "CODE128C", "CODE128B":
		w, err = l6Code128Larguras(codigo)
	case "CODE39":
		w, err = l6Code39Larguras(codigo)
	default:
		return advplrt.Nil, advplrt.NewError(fn + ": tipo de código de barras não suportado: " + tipo)
	}
	if err != nil {
		return advplrt.Nil, advplrt.NewError(err.Error())
	}
	const cm = 72 / 2.54
	linha, col := advplrt.ToFloat(getArg(args, 1)), advplrt.ToFloat(getArg(args, 2))
	if ix.cm2pix < 0 || advplrt.IsNil(getArg(args, ix.cm2pix)) || advplrt.ToBool(getArg(args, ix.cm2pix)) {
		linha, col = linha*cm, col*cm
	} else {
		linha, col = px(advplrt.NewNumber(linha)), px(advplrt.NewNumber(col))
	}
	mod, altura := 0.025*cm, 1.0*cm // ponytail: padrões não medidos (barra de 0,025 cm e 1 cm de altura)
	if x := advplrt.ToFloat(getArg(args, ix.pfLarg)); x > 0 {
		mod = x * cm
	} else if x := advplrt.ToFloat(getArg(args, 5)); x > 0 {
		mod = x * cm / float64(l6BarraTotal(w))
	}
	if x := advplrt.ToFloat(getArg(args, ix.pfAlt)); x > 0 {
		altura = x * cm
	}
	l6BarraDesenha(p, w, col, linha, altura, mod)
	return advplrt.Nil, nil
}

// l6BarIdx: posições dos argumentos que mudam entre MsBar e MsBar3.
type l6BarIdx struct {
	pfLarg, pfAlt, cm2pix int
}

func (v *VM) registerLeva6TelaBar(n map[string]nativeFn) {
	// MsBar(cTipo, nLin, nCol, cCodigo, oPr, nLarg, nAlt, lLegenda, nPFLarg,
	// nPFAlt, lCm2Pix, ...)
	n["MSBAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.msBar("MsBar", args, l6BarIdx{pfLarg: 8, pfAlt: 9, cm2pix: 10})
	}
	// MsBar3(cTipo, nLin, nCol, cCodigo, oPr, nLarg, nAlt, lLegenda, cFonte,
	// cModo, lImprime, nPFLarg, nPFAlt, lCm2Pix)
	n["MSBAR3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.msBar("MsBar3", args, l6BarIdx{pfLarg: 11, pfAlt: 12, cm2pix: 13})
	}
}
