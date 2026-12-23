package vm

// Codificador de QR Code próprio (ISO/IEC 18004), modo byte, versões 1 a 40 e
// os quatro níveis de correção, sem dependência externa. Serve ao
// FWMsPrinter:QRCode e ao FWQRCode.

import "errors"

// Níveis de correção, na ordem das tabelas.
const (
	qrL = iota
	qrM
	qrQ
	qrH
)

var qrExp [512]byte
var qrLog [256]int

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		qrExp[i] = byte(x)
		qrLog[x] = i
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		qrExp[i] = qrExp[i-255]
	}
}

func qrMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return qrExp[qrLog[a]+qrLog[b]]
}

// qrResto devolve as n palavras de correção da mensagem (divisão polinomial
// pelo gerador de grau n).
func qrResto(msg []byte, n int) []byte {
	g := []byte{1}
	for i := 0; i < n; i++ {
		ng := make([]byte, len(g)+1)
		for j, c := range g {
			ng[j] ^= c
			ng[j+1] ^= qrMul(c, qrExp[i])
		}
		g = ng
	}
	r := make([]byte, n)
	for _, m := range msg {
		f := m ^ r[0]
		copy(r, r[1:])
		r[n-1] = 0
		for j := 0; j < n; j++ {
			r[j] ^= qrMul(g[j+1], f)
		}
	}
	return r
}

func qrCapacidade(v, ecl int) int {
	t, b := 0, qrBlocos[v-1][ecl]
	for i := 0; i < len(b); i += 3 {
		t += b[i] * b[i+2]
	}
	return t
}

// qrCodifica monta a matriz (true = módulo escuro). mascara < 0 escolhe a de
// menor penalidade.
func qrCodifica(dados []byte, ecl, mascara int) ([][]bool, error) {
	v := 0
	for c := 1; c <= 40; c++ {
		cc := 8
		if c >= 10 {
			cc = 16
		}
		if 4+cc+8*len(dados) <= 8*qrCapacidade(c, ecl) {
			v = c
			break
		}
	}
	if v == 0 {
		return nil, errors.New("QRCode: texto grande demais para o QR Code")
	}
	var bits []byte
	poe := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, byte(val>>i)&1)
		}
	}
	poe(4, 4)
	if v < 10 {
		poe(len(dados), 8)
	} else {
		poe(len(dados), 16)
	}
	for _, d := range dados {
		poe(int(d), 8)
	}
	cap8 := 8 * qrCapacidade(v, ecl)
	for i := 0; i < 4 && len(bits) < cap8; i++ {
		bits = append(bits, 0)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, 0)
	}
	cw := make([]byte, 0, cap8/8)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b = b<<1 | bits[i+j]
		}
		cw = append(cw, b)
	}
	for pad := byte(0xEC); len(cw) < cap8/8; pad ^= 0xEC ^ 0x11 {
		cw = append(cw, pad)
	}
	// blocos, correção e intercalação
	var dblk, eblk [][]byte
	pos := 0
	tb := qrBlocos[v-1][ecl]
	for i := 0; i < len(tb); i += 3 {
		for k := 0; k < tb[i]; k++ {
			d := cw[pos : pos+tb[i+2]]
			pos += tb[i+2]
			dblk = append(dblk, d)
			eblk = append(eblk, qrResto(d, tb[i+1]-tb[i+2]))
		}
	}
	var final []byte
	maxD := 0
	for _, d := range dblk {
		if len(d) > maxD {
			maxD = len(d)
		}
	}
	for i := 0; i < maxD; i++ {
		for _, d := range dblk {
			if i < len(d) {
				final = append(final, d[i])
			}
		}
	}
	for i := 0; i < len(eblk[0]); i++ {
		for _, e := range eblk {
			final = append(final, e[i])
		}
	}

	n := 17 + 4*v
	m := make([][]bool, n)
	fn := make([][]bool, n)
	for i := range m {
		m[i], fn[i] = make([]bool, n), make([]bool, n)
	}
	set := func(r, c int, dark bool) {
		if r >= 0 && r < n && c >= 0 && c < n {
			m[r][c], fn[r][c] = dark, true
		}
	}
	finder := func(r0, c0 int) {
		for dr := -1; dr <= 7; dr++ {
			for dc := -1; dc <= 7; dc++ {
				d := dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6 &&
					(dr == 0 || dr == 6 || dc == 0 || dc == 6 || (dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4))
				set(r0+dr, c0+dc, d)
			}
		}
	}
	finder(0, 0)
	finder(0, n-7)
	finder(n-7, 0)
	for i := 8; i < n-8; i++ {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	al := qrAlinha[v-1]
	for _, r := range al {
		for _, c := range al {
			if r < 9 && c < 9 || r < 9 && c >= n-8 || r >= n-8 && c < 9 {
				continue // cai sobre um localizador (sobre o tempo é permitido)
			}
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					set(r+dr, c+dc, dr == -2 || dr == 2 || dc == -2 || dc == 2 || (dr == 0 && dc == 0))
				}
			}
		}
	}
	// reserva das áreas de formato e de versão
	for i := 0; i < 9; i++ {
		fn[8][i], fn[i][8] = true, true
	}
	for i := 0; i < 8; i++ {
		fn[8][n-1-i], fn[n-1-i][8] = true, true
	}
	if v >= 7 {
		for i := 0; i < 6; i++ {
			for j := 0; j < 3; j++ {
				fn[i][n-11+j], fn[n-11+j][i] = true, true
			}
		}
	}
	// dados em zigue-zague
	bi, total := 0, len(final)*8
	up := true
	for c := n - 1; c > 0; c -= 2 {
		if c == 6 {
			c = 5
		}
		for k := 0; k < n; k++ {
			r := k
			if up {
				r = n - 1 - k
			}
			for dc := 0; dc < 2; dc++ {
				cc := c - dc
				if fn[r][cc] {
					continue
				}
				if bi < total {
					m[r][cc] = final[bi/8]>>(7-uint(bi%8))&1 == 1
					bi++
				}
			}
		}
		up = !up
	}
	bestPen := -1
	var out [][]bool
	for mk := 0; mk < 8; mk++ {
		if mascara >= 0 && mk != mascara {
			continue
		}
		c := make([][]bool, n)
		for i := range c {
			c[i] = append([]bool(nil), m[i]...)
			for j := range c[i] {
				if !fn[i][j] && qrMascara(mk, i, j) {
					c[i][j] = !c[i][j]
				}
			}
		}
		qrFormato(c, ecl, mk, v)
		if p := qrPenalidade(c); bestPen < 0 || p < bestPen {
			bestPen, out = p, c
		}
	}
	return out, nil
}

func qrMascara(mk, r, c int) bool {
	switch mk {
	case 0:
		return (r+c)%2 == 0
	case 1:
		return r%2 == 0
	case 2:
		return c%3 == 0
	case 3:
		return (r+c)%3 == 0
	case 4:
		return (r/2+c/3)%2 == 0
	case 5:
		return r*c%2+r*c%3 == 0
	case 6:
		return (r*c%2+r*c%3)%2 == 0
	}
	return ((r+c)%2+r*c%3)%2 == 0
}

// qrBCH divide por poly e devolve o resto de data deslocado em grau bits.
func qrBCH(data, poly, grau int) int {
	v := data << uint(grau)
	hb := func(x int) int {
		n := 0
		for x != 0 {
			n++
			x >>= 1
		}
		return n
	}
	for hb(v) >= hb(poly) {
		v ^= poly << uint(hb(v)-hb(poly))
	}
	return v
}

// qrFormato grava as informações de formato (e de versão, de 7 em diante).
func qrFormato(m [][]bool, ecl, mk, v int) {
	n := len(m)
	nivel := [4]int{1, 0, 3, 2}[ecl]
	d := nivel<<3 | mk
	f := (d<<10 | qrBCH(d, 0x537, 10)) ^ 0x5412
	for i := 0; i < 15; i++ {
		b := f>>uint(i)&1 == 1
		switch {
		case i < 6:
			m[i][8] = b
		case i < 8:
			m[i+1][8] = b
		default:
			m[n-15+i][8] = b
		}
		switch {
		case i < 8:
			m[8][n-i-1] = b
		case i < 9:
			m[8][15-i-1+1] = b
		default:
			m[8][15-i-1] = b
		}
	}
	m[n-8][8] = true
	if v >= 7 {
		vi := v<<12 | qrBCH(v, 0x1F25, 12)
		for i := 0; i < 18; i++ {
			b := vi>>uint(i)&1 == 1
			m[i/3][i%3+n-11] = b
			m[i%3+n-11][i/3] = b
		}
	}
}

func qrPenalidade(m [][]bool) int {
	n, p := len(m), 0
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < n; i++ {
			run := 1
			for j := 1; j < n; j++ {
				a, b := m[i][j], m[i][j-1]
				if pass == 1 {
					a, b = m[j][i], m[j-1][i]
				}
				if a == b {
					run++
					continue
				}
				if run >= 5 {
					p += 3 + run - 5
				}
				run = 1
			}
			if run >= 5 {
				p += 3 + run - 5
			}
		}
	}
	dark := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if m[i][j] {
				dark++
			}
			if i+1 < n && j+1 < n && m[i][j] == m[i+1][j] && m[i][j] == m[i][j+1] && m[i][j] == m[i+1][j+1] {
				p += 3
			}
		}
	}
	pad := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < n; i++ {
			for j := 0; j+11 <= n; j++ {
				a, b := true, true
				for k := 0; k < 11; k++ {
					x, y := m[i][j+k], m[i][j+10-k]
					if pass == 1 {
						x, y = m[j+k][i], m[j+10-k][i]
					}
					a = a && x == pad[k]
					b = b && y == pad[k]
				}
				if a {
					p += 40
				}
				if b && !a {
					p += 40
				}
			}
		}
	}
	d := dark*100/(n*n) - 50
	if d < 0 {
		d = -d
	}
	return p + d/5*10
}

// qrTexto desenha a matriz em texto (depuração e testes).
func qrTexto(m [][]bool) string {
	var b []byte
	for _, l := range m {
		for _, c := range l {
			if c {
				b = append(b, '#')
			} else {
				b = append(b, '.')
			}
		}
		b = append(b, '\n')
	}
	return string(b)
}
