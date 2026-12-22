package vm

import (
	"bytes"
	"compress/zlib"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// rodaImpr executa o corpo (AdvPL) com oPrn aberta em página 1 e devolve o PDF.
func rodaImpr(t *testing.T, corpo string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ADVPP_SPOOL_DIR", dir)
	src := strings.ReplaceAll(`
User Function T()
    Local oPrn := FWMsPrinter():New("leva7", 6, .T., "DIR", .T.)
    oPrn:StartPage()
`+corpo+`
    oPrn:EndPage()
    oPrn:Preview()
Return
`, "DIR", dir)
	rodaComDlg(t, nil, src)
	return lerArq(t, dir, "leva7.pdf")
}

var reRetCheio = regexp.MustCompile(`([\d.]+) ([\d.]+) ([\d.]+) ([\d.]+) re f\n`)

// barras reconstrói as larguras (em módulos) a partir dos retângulos
// preenchidos: barra, espaço, barra...
func barras(t *testing.T, pdf string, mod float64) string {
	t.Helper()
	var out strings.Builder
	fim := -1.0
	for _, m := range reRetCheio.FindAllStringSubmatch(pdf, -1) {
		x, _ := strconv.ParseFloat(m[1], 64)
		w, _ := strconv.ParseFloat(m[3], 64)
		if fim >= 0 {
			out.WriteString(strconv.Itoa(int(math.Round((x - fim) / mod))))
		}
		out.WriteString(strconv.Itoa(int(math.Round(w / mod))))
		fim = x + w
	}
	return out.String()
}

func TestLeva7SayBitmapPNGeJPEG(t *testing.T) {
	d := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 20; x++ {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	pp := filepath.Join(d, "a.png")
	f, _ := os.Create(pp)
	png.Encode(f, img)
	f.Close()
	jp := filepath.Join(d, "b.jpg")
	f, _ = os.Create(jp)
	jpeg.Encode(f, img, nil)
	f.Close()

	pdf := rodaImpr(t, `
    oPrn:SayBitmap(300, 600, "`+pp+`", 600, 300)
    oPrn:SayBitmap(900, 600, "`+jp+`")
    oPrn:SayBitmap(100, 100, "`+filepath.Join(d, "nao_existe.png")+`", 100, 100)`)

	if n := strings.Count(pdf, "/Subtype /Image /Width 20 /Height 10 "); n != 2 {
		t.Fatalf("esperava 2 XObjects 20x10, achei %d", n)
	}
	// 600x300 px a 300 dpi = 144x72 pt; y = 842 - 72 - 72 = 698
	if !strings.Contains(pdf, "q 144.00 0 0 72.00 144.00 698.00 cm /Im1 Do Q") {
		t.Errorf("sem desenho do PNG na posição/tamanho certos:\n%s", pdf)
	}
	// sem largura/altura: 20x10 px a 300 dpi = 4.80 x 2.40 pt
	if !strings.Contains(pdf, "q 4.80 0 0 2.40 ") {
		t.Errorf("sem tamanho nativo da imagem")
	}
	if strings.Count(pdf, " Do Q") != 2 {
		t.Errorf("arquivo inexistente não deveria desenhar")
	}
	// pixel do primeiro XObject é vermelho
	i := strings.Index(pdf, "stream\n")
	for k := 0; k < 1; k++ {
		i = strings.Index(pdf[i+1:], "/Subtype /Image") + i + 1
	}
	j := strings.Index(pdf[i:], "stream\n") + i + 7
	zr, err := zlib.NewReader(bytes.NewReader([]byte(pdf[j:])))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(io.LimitReader(zr, 600))
	if len(raw) < 3 || raw[0] != 255 || raw[1] != 0 || raw[2] != 0 {
		t.Errorf("pixel não é vermelho: %v", raw[:3])
	}
}

func TestLeva7Code128(t *testing.T) {
	// módulo de 0,1 cm; Code128C "12345678": início C (105), 12 34 56 78,
	// verificador (105+12+2*34+3*56+4*78) mod 103 = 47, parada (106); padrões da
	// tabela padrão do Code 128
	pdf := rodaImpr(t, `    oPrn:Code128C(100, 100, "12345678", 0.1, 1.0)`)
	mod := 0.1 * 72 / 2.54
	want := "211232" + "112232" + "131123" + "331121" + "241112" + "133121" + "2331112"
	// largura: barras e espaços alternados; parada termina em barra
	if got := barras(t, pdf, mod); got != want {
		t.Errorf("Code128C\n got %s\nwant %s", got, want)
	}
	// Code128 automático escolhe o C (só dígitos pares): mesmo resultado
	pdf = rodaImpr(t, `    oPrn:Code128(100, 100, "12345678", 0.1, 1.0)`)
	if got := barras(t, pdf, mod); got != want {
		t.Errorf("Code128 auto\n got %s", got)
	}
	// Code128B "Ab1": início B (104), A=33, b=66, 1=17; soma = 104+33+132+51 = 320 % 103 = 11
	pdf = rodaImpr(t, `    oPrn:Code128B(100, 100, "Ab1", 0.1, 1.0)`)
	wantB := l6Code128[104] + l6Code128[33] + l6Code128[66] + l6Code128[17] + l6Code128[11] + l6Code128[106]
	if got := barras(t, pdf, mod); got != wantB {
		t.Errorf("Code128B\n got %s\nwant %s", got, wantB)
	}
	// caractere inválido no subconjunto C vira erro do AdvPL (não derruba a VM)
	if l, err := l7Code128Valores("12ab", 'C'); err == nil {
		t.Errorf("esperava erro, veio %v", l)
	}
}

func TestLeva7Int25(t *testing.T) {
	// "0123456789": início 1111; pares (0,1)(2,3)(4,5)(6,7)(8,9); parada 3 1 1
	pdf := rodaImpr(t, `    oPrn:Int25(100, 100, "0123456789", 0.1, 1.0)`)
	mod := 0.1 * 72 / 2.54
	pares := []string{"nnwwn", "wnnnw", "nwnnw", "wwnnn", "nnwnw", "wnwnn", "nwwnn", "nnnww", "wnnwn", "nwnwn"}
	e := "1111"
	for i := 0; i < 10; i += 2 {
		for k := 0; k < 5; k++ {
			for _, c := range []byte{pares[i][k], pares[i+1][k]} {
				if c == 'w' {
					e += "3"
				} else {
					e += "1"
				}
			}
		}
	}
	e += "311"
	if got := barras(t, pdf, mod); got != e {
		t.Errorf("Int25\n got %s\nwant %s", got, e)
	}
	// conferência independente do primeiro par (0 = nnwwn nas barras, 1 = wnnnw nos espaços)
	if !strings.HasPrefix(e, "1111"+"1311313113") {
		t.Errorf("tabela do Int25 inconsistente: %s", e)
	}
}
