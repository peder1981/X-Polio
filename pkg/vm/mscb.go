// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

// Etiquetas térmicas (MSCB*), medidas byte a byte no AppServer 20.3.2.14
// (Docker P12, 23/12/2026): a porta LPT1 do servidor virou um FIFO e cada
// byte enviado foi capturado (testdata/mscb/). Quatro linguagens, escolhidas
// pelo modelo: ZPL (Zebra e desconhecidos), EPL (Eltron), PPLA/DPL (Argox,
// Allegro, Datamax) e IPL (Intermec).
//
// Como o Protheus faz: tudo vai para um buffer (com ou sem MSCBBegin);
// MSCBEnd fecha a etiqueta, envia o buffer e o devolve; MSCBClosePrinter
// envia e devolve o que sobrou; só MSCBLoadGrf vai direto para a porta.

import (
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/unicode/norm"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

type mscbLing int

const (
	lingZPL mscbLing = iota
	lingEPL
	lingPPLA
	lingIPL
)

// mscbModelos: linguagem e pontos por mm medidos para cada modelo (nome sem
// diferença de maiúsculas). Fora da tabela: ZPL a 6 pontos/mm, como o Protheus.
var mscbModelos = map[string]struct {
	ling mscbLing
	dpmm float64
}{
	"ZEBRA": {lingZPL, 8}, "S300": {lingZPL, 8}, "S400": {lingZPL, 8}, "S500-8": {lingZPL, 8},
	"S600": {lingZPL, 8}, "Z4M": {lingZPL, 8},
	"ELTRON": {lingEPL, 8},
	"ARGOX":  {lingPPLA, 0}, "ALLEGRO": {lingPPLA, 0}, "DATAMAX": {lingPPLA, 0},
	"INTERMEC": {lingIPL, 8},
}

type mscbEstado struct {
	ling  mscbLing
	dpmm  float64
	dens  float64 // densidade informada (0 = omitida); muda a escala do PPLA
	porta string
	tam   float64 // comprimento da etiqueta em mm (0 = sem), persiste
	qtde  int     // EPL/IPL: a quantidade persiste entre etiquetas
	item  int     // IPL: número do campo na etiqueta
	chk   bool
	buf   strings.Builder
	grafs []string // IPL: gráficos carregados, na ordem
}

// mscbEnvia grava b na porta (variável para os testes capturarem o envio).
var mscbEnvia = mscbEnviaPorta

var (
	mscbReLPT  = regexp.MustCompile(`(?i)^(LPT|COM)([0-9]+)(:.*)?$`)
	mscbReRede = regexp.MustCompile(`^[^:/\\]+:[0-9]+$`)
)

// mscbEnviaPorta: LPTn/COMn[:parâmetros] como o Protheus (no Windows o
// dispositivo; nos demais sistemas o arquivo lptn/comn em minúsculas na
// pasta atual, que precisa existir: liga-se a /dev/usb/lp0 etc.). Além do
// Protheus: caminho de arquivo (cria/acrescenta) e host:porta (TCP cru,
// impressora de rede na 9100).
func mscbEnviaPorta(porta string, b []byte) error {
	p := strings.TrimSpace(porta)
	var f *os.File
	var err error
	switch {
	case mscbReLPT.MatchString(p):
		g := mscbReLPT.FindStringSubmatch(p)
		nome := strings.ToLower(g[1] + g[2])
		if runtime.GOOS == "windows" {
			nome = `\\.\` + strings.ToUpper(nome)
		}
		f, err = os.OpenFile(nome, os.O_WRONLY|os.O_APPEND, 0)
	case strings.ContainsAny(p, `/\`):
		f, err = os.OpenFile(normPath(p), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	case mscbReRede.MatchString(p):
		c, e := net.DialTimeout("tcp", p, 10*time.Second)
		if e != nil {
			return advplrt.NewError("falha na abertura da porta")
		}
		defer c.Close()
		c.SetWriteDeadline(time.Now().Add(30 * time.Second))
		_, e = c.Write(b)
		return e
	default:
		err = os.ErrNotExist
	}
	// ponytail: o Protheus repete "falha na abertura da porta" para sempre;
	// aqui vira erro capturável.
	if err != nil {
		return advplrt.NewError("falha na abertura da porta")
	}
	defer f.Close()
	_, err = f.Write(b)
	return err
}

func (v *VM) mscbEst() (*mscbEstado, error) {
	m := v.imprEst().mscb
	if m == nil {
		return nil, l10eErr("variable is not an object ", 57) // medido: com espaço, GenCode 57
	}
	return m, nil
}

func (m *mscbEstado) envia() error {
	if m.buf.Len() == 0 {
		return nil
	}
	return mscbEnvia(m.porta, []byte(m.buf.String()))
}

// dots: mm para pontos, arredondado.
func (m *mscbEstado) dots(mm float64) int { return int(math.Round(mm * m.dpmm)) }

// pplaFator: centésimos de polegada por mm. Medido: posição e tamanho saem
// dos pontos a 203 dpi (40 mm = 158); a altura da barra, de mm/25,4
// (8 mm = 31). Densidade informada: 1 = mm×100; 2 em diante estoura.
func (m *mscbEstado) pplaFator(barra bool) float64 {
	switch {
	case m.dens == 0 && barra:
		return 100 / 25.4
	case m.dens == 0:
		return 800.0 / 203
	}
	return 100 * math.Pow(25.4, m.dens-1)
}

// ppla: valor convertido; acima de max (ou negativo) devolve -1.
func (m *mscbEstado) pplaV(mm float64, barra bool, max float64) int {
	f := math.Round(mm * m.pplaFator(barra))
	if f > max || f < 0 {
		return -1
	}
	return int(f)
}

// pplaPos: linha e coluna com 4 dígitos; se uma não cabe, as duas viram zero.
func (m *mscbEstado) pplaPos(x, y float64) string {
	l, c := m.pplaV(y, false, 9999), m.pplaV(x, false, 9999)
	if l < 0 || c < 0 {
		return "00000000"
	}
	return fmt.Sprintf("%04d%04d", l, c)
}

// ppla3: 3 dígitos; negativo ou estouro vira "000" (medido).
func (m *mscbEstado) ppla3(mm float64, barra bool) string {
	if n := m.pplaV(mm, barra, 999); n >= 0 {
		return fmt.Sprintf("%03d", n)
	}
	return "000"
}

func esp3(n int) string {
	if n < 0 || n > 999 {
		return "000"
	}
	return fmt.Sprintf("%03d", n)
}

// str1: Str(n, 1) do AdvPL (asterisco quando não cabe).
func str1(n int) string {
	if n < 0 || n > 9 {
		return "*"
	}
	return strconv.Itoa(n)
}

// mscbTam separa "larg,alt".
func mscbTam(s string) (int, int) {
	p := strings.SplitN(s, ",", 2)
	a, _ := strconv.Atoi(strings.TrimSpace(p[0]))
	b := a
	if len(p) > 1 {
		b, _ = strconv.Atoi(strings.TrimSpace(p[1]))
	}
	return a, b
}

func mscbNum(x advplrt.Value, def float64) float64 {
	if advplrt.IsNil(x) {
		return def
	}
	return advplrt.ToFloat(x)
}

func mscbStr(x advplrt.Value) (string, bool) {
	s, ok := advplrt.Deref(x).(*advplrt.StringValue)
	if !ok {
		return "", false
	}
	return s.Val, true
}

func mscbBool(args []advplrt.Value, i int) (val, informado bool) {
	b, ok := advplrt.Deref(getArg(args, i)).(*advplrt.BoolValue)
	if !ok {
		return false, false
	}
	return b.Val, true
}

func mscbRot(args []advplrt.Value, i int) string {
	r, _ := mscbStr(getArg(args, i))
	r = strings.ToUpper(strings.TrimSpace(r))
	if r == "" {
		return "N"
	}
	return r
}

// mscbIdx: posição da rotação N/R/I/B (0..3).
func mscbIdx(rot string) int {
	if i := strings.Index("NRIB", rot[:1]); i >= 0 {
		return i
	}
	return 0
}

// mscbTexto: AllTrim (salvo lNoAlltrim) e a codificação de cada linguagem:
// ZPL sem acento; EPL, PPLA e IPL em CP-1252.
func (m *mscbEstado) texto(args []advplrt.Value, i int, noTrim bool) string {
	s, ok := mscbStr(getArg(args, i))
	if !ok {
		return ""
	}
	if !noTrim {
		s = strings.TrimSpace(s)
	}
	switch m.ling {
	case lingZPL:
		var b strings.Builder
		for _, r := range norm.NFD.String(s) {
			if !unicode.Is(unicode.Mn, r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	return mscbCP1252(s)
}

func mscbCP1252(s string) string {
	if !utf8.ValidString(s) {
		return s
	}
	if out, err := charmap.Windows1252.NewEncoder().String(s); err == nil {
		return out
	}
	return s
}

// mscbArgNum: argumento numérico ou omitido; caractere dá o erro do Str().
func mscbArgNum(args []advplrt.Value, i int) (float64, bool, error) {
	x := advplrt.Deref(getArg(args, i))
	if advplrt.IsNil(x) {
		return 0, false, nil
	}
	if _, ok := x.(*advplrt.NumberValue); !ok {
		return 0, false, advplrt.NewError("argument #0 error, expected N->C,  function str")
	}
	return advplrt.ToFloat(x), true, nil
}

var vazioMSCB = advplrt.NewString("")

func (v *VM) registerMSCB(n map[string]nativeFn) {
	n["MSCBPRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mod := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		m := &mscbEstado{ling: lingZPL, dpmm: 6, chk: true}
		if d, ok := mscbModelos[mod]; ok {
			m.ling, m.dpmm = d.ling, d.dpmm
		}
		if d := mscbNum(getArg(args, 2), 0); d > 0 {
			m.dens = d
			m.dpmm = d
		}
		m.tam = mscbNum(getArg(args, 3), 0)
		m.porta, _ = mscbStr(getArg(args, 1))
		// ponytail: lSrv (impressão no cliente) é ignorado — sem SmartClient,
		// a porta é sempre a desta máquina.
		v.imprEst().mscb = m
		return vazioMSCB, nil
	}
	// MSCBChkStatus([lLiga]): devolve o valor em vigor.
	// ponytail: com a checagem ligada o Protheus manda ~HS e espera a resposta
	// da impressora; aqui não há consulta de status.
	n["MSCBCHKSTATUS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		if b, ok := mscbBool(args, 0); ok {
			m.chk = b
		}
		return advplrt.NewBool(m.chk), nil
	}
	n["MSCBBEGIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		q, temQ, err := mscbArgNum(args, 0)
		if err != nil {
			return advplrt.Nil, err
		}
		vel, temV, err := mscbArgNum(args, 1)
		if err != nil {
			return advplrt.Nil, err
		}
		if t := mscbNum(getArg(args, 2), 0); t > 0 {
			m.tam = t
		}
		if temQ {
			m.qtde = int(q)
		}
		b := &m.buf
		switch m.ling {
		case lingZPL:
			b.WriteString("^XA\r\n")
			if temV {
				fmt.Fprintf(b, "^PR%d\r\n", int(vel))
			}
			if temQ {
				fmt.Fprintf(b, "^PQ%d\r\n", int(q))
			}
			if m.tam > 0 {
				fmt.Fprintf(b, "^LL%d\r\n", m.dots(m.tam))
			}
		case lingEPL:
			b.WriteString("~@\r\nN\r\nFK\"FORM1\"\r\nFS\"FORM1\"\r\n\r\nD12\r\nZB\r\nR0,0\r\n")
			if temV {
				fmt.Fprintf(b, "S%d\r\n", int(vel))
			}
			if m.tam > 0 {
				fmt.Fprintf(b, "Q24,0\r\nA01,%d,0,1,1,1,N,\" \"\r\n", m.dots(m.tam))
			}
		case lingPPLA:
			if m.tam > 0 {
				if c := m.pplaV(m.tam, false, 9999); c < 0 {
					b.WriteString("\x02c****\r\n")
				} else {
					fmt.Fprintf(b, "\x02c%04d\r\n", c)
				}
			}
			b.WriteString("\x02L\r\nD11\r\n")
			if temV {
				c := string(rune('A' + int(vel)))
				b.WriteString("S" + c + "P" + c + "\r\n")
			}
			if temQ {
				fmt.Fprintf(b, "Q%04d\r\n", int(q))
			}
		case lingIPL:
			m.item = 0
			b.WriteString("<STX><ESC>C\r\n<SI>F0\r\n")
			if temV {
				fmt.Fprintf(b, "<SI>S%d\r\n", int(vel)*10)
			}
			t := 1
			if m.tam > 0 {
				t = 0
			}
			fmt.Fprintf(b, "<SI>T%d\r\n<ESC>P\r\nE1;F1;\r\n", t)
			if m.tam > 0 {
				fmt.Fprintf(b, "H0;o%d,000;f3;c25;h1;w1;d3, ;\r\n", m.dots(m.tam))
				m.item = 1
			}
		}
		return vazioMSCB, nil
	}
	n["MSCBSAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		x, y := mscbNum(getArg(args, 0), 0), mscbNum(getArg(args, 1), 0)
		rot := mscbRot(args, 3)
		fonte, temF := mscbStr(getArg(args, 4))
		tam, temT := mscbStr(getArg(args, 5))
		rev, _ := mscbBool(args, 6)
		noTrim, _ := mscbBool(args, 10)
		txt := m.texto(args, 2, noTrim)
		b := &m.buf
		switch m.ling {
		case lingZPL:
			fmt.Fprintf(b, "^FO%d,%d", m.dots(x), m.dots(y))
			if !temF || !temT || fonte == "" {
				return advplrt.Nil, advplrt.NewError("type mismatch on + ")
			}
			fmt.Fprintf(b, "^A%s%s,%s", fonte[:1], rot, tam)
			if rev {
				b.WriteString("^FR")
			}
			fmt.Fprintf(b, "^FH_^FD%s^FS\r\n", txt)
		case lingEPL:
			if !temF {
				fonte = "1"
			}
			w, h := "1", "1"
			if temT {
				a, c := mscbTam(tam)
				w, h = str1(a), str1(c)
			}
			r := "N"
			if rev {
				r = "R"
			}
			fmt.Fprintf(b, "A%04d,%04d,%d,%s,%s,%s,%s,\"%s\"\r\n", m.dots(x), m.dots(y), mscbIdx(rot), fonte, w, h, r, txt)
		case lingPPLA:
			if !temF || !temT || fonte == "" {
				return advplrt.Nil, advplrt.NewError("argument error in function Len()")
			}
			f := fonte[:1]
			if c := rune(f[0]); unicode.IsLetter(c) {
				f = str1(int(unicode.ToUpper(c) - 'A' + 1))
			}
			a, c := mscbTam(tam)
			fmt.Fprintf(b, "%d%s%s%s000%s%s\r\n", mscbIdx(rot)+1, f, str1(a), str1(c), m.pplaPos(x, y), txt)
		case lingIPL:
			m.item++
			if !temF {
				fonte = "7"
			}
			h, w := 1, 1
			if temT {
				h, w = mscbTam(tam)
			}
			if h > 9 {
				h = 0
			}
			if w > 9 {
				w = 0
			}
			r := 0
			if rev {
				r = 1
			}
			fmt.Fprintf(b, "H%d;o%04d,%04d;f%d;c%s;h%d;w%d;b%d;d3,%s;\r\n", m.item, m.dots(x), m.dots(y),
				[]int{0, 3, 2, 1}[mscbIdx(rot)], fonte, h, w, r, txt)
		}
		return vazioMSCB, nil
	}
	n["MSCBSAYBAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		tipo, ok := mscbStr(getArg(args, 4))
		if !ok {
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		cont, ok := mscbStr(getArg(args, 2))
		if !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected C->N,  function left")
		}
		tipo = strings.ToUpper(strings.TrimSpace(tipo))
		x, y := mscbNum(getArg(args, 0), 0), mscbNum(getArg(args, 1), 0)
		rot := mscbRot(args, 3)
		alt := mscbNum(getArg(args, 5), 10)
		dig, _ := mscbBool(args, 6)
		lin, linInf := mscbBool(args, 7)
		baixo, _ := mscbBool(args, 8)
		sub, _ := mscbStr(getArg(args, 9))
		sub = strings.ToUpper(strings.TrimSpace(sub))
		larg := int(mscbNum(getArg(args, 10), 3))
		rel := int(mscbNum(getArg(args, 11), 2))
		yn := func(b bool) string {
			if b {
				return "Y"
			}
			return "N"
		}
		b := &m.buf
		switch m.ling {
		case lingZPL:
			h := m.dots(alt)
			fmt.Fprintf(b, "^FO%d,%d^BY%d,%d,%d", m.dots(x), m.dots(y), larg, rel, h)
			f, g, e := yn(lin), yn(baixo), yn(dig)
			switch tipo {
			case "MB01", "2":
				fmt.Fprintf(b, "^B2%s,%3d,%s,%s,%s", rot, h, f, g, e)
			case "MB02", "3":
				fmt.Fprintf(b, "^B3%s,%s,%3d,%s,%s", rot, e, h, f, g)
			case "MB03":
				fmt.Fprintf(b, "^B8%s,%3d,%s,%s", rot, h, f, g)
			case "MB04", "E":
				fmt.Fprintf(b, "^BE%s,%3d,%s,%s", rot, h, f, g)
			case "MB05":
				fmt.Fprintf(b, "^BU%s,%3d,%s,%s,%s", rot, h, f, g, e)
			case "MB06":
				fmt.Fprintf(b, "^B9%s,%3d,%s,%s,%s", rot, h, f, g, e)
			case "MB07", "C":
				md := "N"
				if dig {
					md = "U"
				}
				fmt.Fprintf(b, "^BC%s,%3d,%s,%s,%s,%s", rot, h, f, g, e, md)
				if c, ok := map[string]string{"A": "9", "B": ":", "C": ";"}[sub]; ok {
					cont = ">" + c + ">8" + cont
				}
			}
			fmt.Fprintf(b, "^FD%s^FS\r\n", cont)
		case lingEPL:
			t := map[string]string{"MB01": "2", "MB02": "3", "MB03": "E80", "MB04": "E30", "MB05": "UA0",
				"MB06": "UE0", "MB07": "1"}[tipo]
			if t == "" {
				t = tipo
			}
			hr := "B"
			if linInf && !lin {
				hr = "N"
			}
			fmt.Fprintf(b, "B%d,%d,%d,%s,%d,%d,%d,%s,\"%s\"\r\n", m.dots(x), m.dots(y), mscbIdx(rot), t, larg, rel, m.dots(alt), hr, cont)
		case lingPPLA:
			t := map[string]string{"MB01": "d", "MB02": "a", "MB03": "g", "MB04": "f", "MB05": "b",
				"MB06": "c", "MB07": "e"}[tipo]
			if t == "" {
				t = strings.ToLower(tipo)
			}
			if lin {
				t = strings.ToUpper(t)
			}
			if sub != "" {
				cont = sub + "&G" + cont
			}
			fmt.Fprintf(b, "%d%s%s%s%s%s%s\r\n", mscbIdx(rot)+1, t, str1(larg), str1(rel), m.ppla3(alt, true), m.pplaPos(x, y), cont)
		case lingIPL:
			m.item++
			t := map[string]string{"MB01": "2", "MB02": "0", "MB03": "7,0,1", "MB04": "7,0,2", "MB05": "7,0,3",
				"MB06": "7,0,4", "MB07": "6,0,1,0"}[tipo]
			if t == "" {
				t = tipo
			}
			i := 1
			if linInf && !lin {
				i = 0
			}
			fmt.Fprintf(b, "B%d;o%04d,%04d;f%d;c%s;h%d;w%d;i%d;d3,%s;\r\n", m.item, m.dots(x), m.dots(y),
				[]int{0, 3, 2, 1}[mscbIdx(rot)], t, m.dots(alt), larg, i, cont)
		}
		return vazioMSCB, nil
	}
	// caixa e linhas: espessura em pontos (sem escala), padrão 3; cor B/W.
	linha := func(args []advplrt.Value, x1, y1, x2, y2 float64, esp, tipo int) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		cor, ok := mscbStr(getArg(args, esp+1))
		if !ok || cor == "" {
			cor = "B"
		}
		e := int(mscbNum(getArg(args, esp), 3))
		dx, dy := m.dots(x2-x1), m.dots(y2-y1)
		b := &m.buf
		switch m.ling {
		case lingZPL:
			fmt.Fprintf(b, "^FO%d,%d^GB%d,%d,%d,%s^FS\r\n", m.dots(x1), m.dots(y1), dx, dy, e, cor)
		case lingEPL:
			switch tipo {
			case 0:
				fmt.Fprintf(b, "X%d,%d,%d,%d,%d\r\n", m.dots(x1), m.dots(y1), e, m.dots(x2), m.dots(y2))
			case 1:
				fmt.Fprintf(b, "LO%d,%d,%d,%d\r\n", m.dots(x1), m.dots(y1), dx, e)
			default:
				fmt.Fprintf(b, "LO%d,%d,%d,%d\r\n", m.dots(x1), m.dots(y1), e, dy)
			}
		case lingPPLA:
			pre := "1X11000" + m.pplaPos(x1, y1)
			switch tipo {
			case 0:
				b.WriteString(pre + "B" + m.ppla3(x2-x1, false) + m.ppla3(y2-y1, false) + esp3(e) + esp3(e) + "\r\n")
			case 1:
				b.WriteString(pre + "L" + m.ppla3(x2-x1, false) + esp3(e) + "\r\n")
			default:
				b.WriteString(pre + "L" + esp3(e) + m.ppla3(y2-y1, false) + "\r\n")
			}
		case lingIPL:
			m.item++
			switch tipo {
			case 0:
				fmt.Fprintf(b, "W%d;o%d,%d;f0;l%d;h%d;w%d;\r\n", m.item, m.dots(x1), m.dots(y1), dx, dy, e)
			case 1:
				fmt.Fprintf(b, "L%d;o%d,%d;f0;l%d;w%d;\r\n", m.item, m.dots(x1), m.dots(y1), dx, e)
			default:
				fmt.Fprintf(b, "L%d;o%d,%d;f3;l%d;w%d;\r\n", m.item, m.dots(x1), m.dots(y1), dy, e)
			}
		}
		return vazioMSCB, nil
	}
	n["MSCBBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, _, err := mscbArgNum(args, 4); err != nil {
			return advplrt.Nil, err
		}
		return linha(args, mscbNum(getArg(args, 0), 0), mscbNum(getArg(args, 1), 0),
			mscbNum(getArg(args, 2), 0), mscbNum(getArg(args, 3), 0), 4, 0)
	}
	n["MSCBLINEH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		y := mscbNum(getArg(args, 1), 0)
		return linha(args, mscbNum(getArg(args, 0), 0), y, mscbNum(getArg(args, 2), 0), y, 3, 1)
	}
	n["MSCBLINEV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := mscbNum(getArg(args, 0), 0)
		return linha(args, x, mscbNum(getArg(args, 1), 0), x, mscbNum(getArg(args, 2), 0), 3, 2)
	}
	// MSCBSayMemo(nX, nY, nLarg, nLinhas, cTexto, cRot, cFonte, cTam): só ZPL.
	n["MSCBSAYMEMO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		switch m.ling {
		case lingEPL:
			return advplrt.Nil, advplrt.NewError("Saída no final: Função MSCBSAYMEMO não disponível para esta impressora")
		case lingPPLA, lingIPL:
			return advplrt.Nil, advplrt.NewError("Saída no final: Funcao MSCBSAYMEMO nao disponivel para esta impressora")
		}
		fonte, _ := mscbStr(getArg(args, 6))
		if fonte == "" {
			fonte = "0"
		}
		tam, _ := mscbStr(getArg(args, 7))
		fmt.Fprintf(&m.buf, "^FO%d,%d^FB%d,%d,1,L,0^A%s%s,%s^FH_^FD%s^FS", m.dots(mscbNum(getArg(args, 0), 0)),
			m.dots(mscbNum(getArg(args, 1), 0)), m.dots(mscbNum(getArg(args, 2), 0)), int(mscbNum(getArg(args, 3), 1)),
			fonte[:1], mscbRot(args, 5), tam, m.texto(args, 4, false))
		return vazioMSCB, nil
	}
	// MSCBGrafic(nX, nY, cNome[, lReverso]): imprime um gráfico já carregado.
	n["MSCBGRAFIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		x, y := mscbNum(getArg(args, 0), 0), mscbNum(getArg(args, 1), 0)
		nome, _ := mscbStr(getArg(args, 2))
		rev, _ := mscbBool(args, 3)
		b := &m.buf
		switch m.ling {
		case lingZPL:
			fmt.Fprintf(b, "^FO%d,%d", m.dots(x), m.dots(y))
			if rev {
				b.WriteString("^FR")
			}
			fmt.Fprintf(b, "^XG%s^FS\r\n", nome)
		case lingEPL:
			fmt.Fprintf(b, "GG%d,%d,\"%s\"\r\n", m.dots(x), m.dots(y), nome)
		case lingPPLA:
			fmt.Fprintf(b, "1Y11000%s%s\r\n", m.pplaPos(x, y), nome)
		case lingIPL:
			m.item++
			g := 1
			for i, n := range m.grafs {
				if strings.EqualFold(n, nome) {
					g = i + 1
					break
				}
			}
			// medido: a posição vai sem arredondar (o18.4,20)
			fmt.Fprintf(b, "U%d;c%d;o%s,%s;f3;h1;w1;\r\n", m.item, g, mscbFmt(x*m.dpmm), mscbFmt(y*m.dpmm))
		}
		return vazioMSCB, nil
	}
	// MSCBLoadGrf(cArquivo): manda o arquivo (BMP, PCX, GRF) para a memória
	// da impressora, direto na porta, e devolve o que enviou. Arquivo que não
	// existe: devolve "" sem erro.
	n["MSCBLOADGRF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		arq, _ := mscbStr(getArg(args, 0))
		arq = strings.TrimSpace(arq)
		if arq == "" {
			return vazioMSCB, nil
		}
		dados, err := os.ReadFile(normPath(arq))
		if err != nil {
			return vazioMSCB, nil
		}
		base := filepath.Base(normPath(arq))
		ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(base), "."))
		nome := strings.ToUpper(strings.TrimSuffix(base, filepath.Ext(base)))
		var s string
		switch m.ling {
		case lingZPL:
			s = string(dados)
		case lingEPL:
			s = fmt.Sprintf("GK\"%s\"\r\nGK\"%s\"\r\nGM\"%s\"%d\r\n", nome, nome, nome, len(dados)) + string(dados)
		case lingPPLA:
			s = "\x01D\r\n\x02IA" + ext[:min(1, len(ext))] + nome + "\r\n" + string(dados)
		case lingIPL:
			m.grafs = append(m.grafs, nome)
			s = fmt.Sprintf("<STX><ESC>C\r\n<ESC>P\r\nG%d,", len(m.grafs)) + string(dados) + "R;<ETX>"
		}
		if err := mscbEnvia(m.porta, []byte(s)); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewString(s), nil
	}
	// MSCBWrite(cComando): comando cru no buffer; devolve "".
	n["MSCBWRITE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		s, _ := mscbStr(getArg(args, 0))
		m.buf.WriteString(s)
		return vazioMSCB, nil
	}
	// MSCBInfoEti(cNome, cModelo): não gera nada; devolve Nil.
	n["MSCBINFOETI"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := v.mscbEst(); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, nil
	}
	n["MSCBEND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		q := m.qtde
		if q == 0 {
			q = 1
		}
		switch m.ling {
		case lingZPL:
			m.buf.WriteString("^XZ\r\n")
		case lingEPL:
			fmt.Fprintf(&m.buf, "FE\r\nFR\"FORM1\"\r\nP%d\r\n", q)
		case lingPPLA:
			m.buf.WriteString("E\r\n")
		case lingIPL:
			fmt.Fprintf(&m.buf, "R;\r\n<ESC>E1<CAN>\r\n<RS>%d<ETB><ETX>\r\n", q)
		}
		s := m.buf.String()
		if err := m.envia(); err != nil {
			return advplrt.Nil, err
		}
		m.buf.Reset()
		return advplrt.NewString(s), nil
	}
	n["MSCBCLOSEPRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbEst()
		if err != nil {
			return advplrt.Nil, err
		}
		s := m.buf.String()
		if err := m.envia(); err != nil {
			return advplrt.Nil, err
		}
		m.buf.Reset()
		return advplrt.NewString(s), nil
	}
}

// mscbFmt: número como o cValToChar (sem zeros à direita).
func mscbFmt(f float64) string {
	return strconv.FormatFloat(math.Round(f*1e8)/1e8, 'f', -1, 64)
}
