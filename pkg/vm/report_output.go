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

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Saída comum dos relatórios em texto de colunas fixas (TReport e a
// impressão antiga com @ PSAY): páginas de linhas, gravadas em PDF,
// planilha, HTML ou texto.

type repLine struct {
	text  string
	cells []advplrt.Value // linha de dados (planilha); nil = só texto
	rule  bool            // linha horizontal
}

type repOut struct {
	title     string
	landscape bool
	pages     [][]repLine
}

func (o *repOut) add(l repLine) {
	if len(o.pages) == 0 {
		o.pages = append(o.pages, nil)
	}
	o.pages[len(o.pages)-1] = append(o.pages[len(o.pages)-1], l)
}

func (o *repOut) newPage() { o.pages = append(o.pages, nil) }

func (o *repOut) empty() bool {
	for _, p := range o.pages {
		if len(p) > 0 {
			return false
		}
	}
	return true
}

// repFormats: formatos de saída na ordem da tela de impressão.
var repFormats = []string{"PDF", "Planilha", "HTML", "Texto"}

// deviceFormat: nDevice do TReport (1 disco, 2 spool, 3 e-mail, 4 planilha,
// 5 HTML, 6 PDF) no formato de saída.
func deviceFormat(n int) string {
	switch n {
	case 1:
		return "Texto"
	case 4:
		return "Planilha"
	case 5:
		return "HTML"
	}
	return "PDF"
}

var fileNameRe = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// writeReport grava a saída no spool e entrega o arquivo ao usuário.
func (v *VM) writeReport(name string, o *repOut, format string) (string, error) {
	name = strings.Trim(fileNameRe.ReplaceAllString(strings.TrimSpace(name), "_"), "_.")
	if name == "" {
		name = "relatorio"
	}
	var data []byte
	ext := map[string]string{"PDF": ".pdf", "Planilha": ".xml", "HTML": ".html", "Texto": ".txt"}[format]
	if ext == "" {
		return "", fmt.Errorf("formato de relatório %q", format)
	}
	path, err := spoolPath(name + ext)
	if err != nil {
		return "", err
	}
	switch format {
	case "PDF":
		data = o.pdf()
	case "HTML":
		data = []byte(o.html())
	case "Texto":
		data = []byte(o.txt())
	case "Planilha":
		t := &xlsTable{sheet: o.title, title: o.title}
		if t.sheet == "" {
			t.sheet = "Relatorio"
		}
		for _, p := range o.pages {
			for _, l := range p {
				switch {
				case l.cells != nil:
					t.rows = append(t.rows, l.cells)
				case !l.rule && strings.TrimSpace(l.text) != "":
					t.rows = append(t.rows, []advplrt.Value{advplrt.NewString(strings.TrimSpace(l.text))})
				}
			}
		}
		if err := xlsWrite(path, []*xlsTable{t}); err != nil {
			return "", err
		}
		return path, v.deliverFile(path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, v.deliverFile(path)
}

func (o *repOut) width() int {
	w := 0
	for _, p := range o.pages {
		for _, l := range p {
			if n := len([]rune(l.text)); n > w {
				w = n
			}
		}
	}
	return w
}

func (o *repOut) txt() string {
	var b strings.Builder
	w := o.width()
	for i, p := range o.pages {
		if i > 0 {
			b.WriteString("\f\n")
		}
		for _, l := range p {
			if l.rule {
				b.WriteString(strings.Repeat("-", w) + "\n")
			} else {
				b.WriteString(strings.TrimRight(l.text, " ") + "\n")
			}
		}
	}
	return b.String()
}

func (o *repOut) html() string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>" + html.EscapeString(o.title) +
		"</title><style>pre{font:12px monospace;margin:0} .pg{page-break-after:always;margin-bottom:2em} hr{border:0;border-top:1px solid #000;margin:0}</style></head><body>\n")
	for _, p := range o.pages {
		b.WriteString("<div class=\"pg\">")
		for _, l := range p {
			if l.rule {
				b.WriteString("<hr>")
			} else {
				b.WriteString("<pre>" + html.EscapeString(strings.TrimRight(l.text, " ")) + " </pre>")
			}
		}
		b.WriteString("</div>\n")
	}
	b.WriteString("</body></html>\n")
	return b.String()
}

// pdf: Courier no maior corpo (até 9 pt) em que a linha mais larga cabe;
// página que não cabe continua na seguinte.
func (o *repOut) pdf() []byte {
	pw, ph := pdfPaper[9][0], pdfPaper[9][1]
	if o.landscape {
		pw, ph = ph, pw
	}
	const margin = 28.0
	size := 9.0
	if w := o.width(); w > 0 {
		if s := (pw - 2*margin) / (0.6 * float64(w)); s < size {
			size = s
		}
	}
	if size < 4 {
		size = 4
	}
	lead := size * 1.2
	perPage := int((ph - 2*margin - lead) / lead)
	doc := &pdfDoc{}
	nPag := 0
	for _, p := range o.pages {
		for start := 0; start == 0 || start < len(p); start += perPage {
			pg := doc.newPage(pw, ph)
			nPag++
			end := start + perPage
			if end > len(p) {
				end = len(p)
			}
			y := margin + size
			for _, l := range p[start:end] {
				if l.rule {
					pg.line(margin, y-size/2, pw-margin, y-size/2)
				} else {
					pg.text(margin, y, size, pdfCourier, strings.TrimRight(l.text, " "))
				}
				y += lead
			}
			pg.text(pw-margin-textWidth(fmt.Sprintf("Página %d", nPag), 7, pdfHelv), ph-margin/2, 7, pdfHelv, fmt.Sprintf("Página %d", nPag))
		}
	}
	return doc.bytes()
}
