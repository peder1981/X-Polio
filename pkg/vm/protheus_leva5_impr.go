package vm

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 5 — grupo impr: relatório antigo (Impr, AvalImp, ReadDriver,
// __PrtThinLine), etiquetas Zebra (MSCB*) e Word por OLE (OLE_*).

// imprEstado guarda o estado por VM sem mexer na struct VM.
type imprEstado struct {
	mscb *mscbEstado
	ole  map[int]*oleDoc
	prox int
}

// imprEst: estado de impressão da VM (no campo da VM: some junto com ela).
func (v *VM) imprEst() *imprEstado {
	if v.leva5Impr == nil {
		v.leva5Impr = &imprEstado{ole: map[int]*oleDoc{}}
	}
	return v.leva5Impr
}

// ----------------------------------------------------------------- OLE

type oleDoc struct {
	modelo   string
	dotx     bool
	partes   []*zip.File
	dados    map[string][]byte
	vars     map[string]string
	salvoEm  string
	arquivo  string // aberto por OLE_OpenFile: o OLE_SaveFile grava nele
	aberto   bool
	numero   int
	varOrdem []string
}

func (v *VM) oleDocDe(args []advplrt.Value) (*oleDoc, *imprEstado, error) {
	e := v.imprEst()
	h := getArg(args, 0)
	if c, ok := h.(*advplrt.StringValue); ok { // o handle é caractere, como no Protheus
		h = advplrt.NewNumber(float64(l4Num(c.Val)))
	}
	d := e.ole[int(advplrt.ToFloat(h))]
	if d == nil {
		return nil, e, l4Err("OLE: handle inválido (OLE_CreateLink não chamado ou já fechado)")
	}
	return d, e, nil
}

const (
	oleCTTemplate = "wordprocessingml.template.main+xml"
	oleCTDocument = "wordprocessingml.document.main+xml"
)

var (
	reSimples = regexp.MustCompile(`(?s)<w:fldSimple\b[^>]*?\bw:instr="([^"]*)"[^>]*?(?:/>|>.*?</w:fldSimple>)`)
	reInstr   = regexp.MustCompile(`(?s)<w:instrText[^>]*>(.*?)</w:instrText>`)
	reRPr     = regexp.MustCompile(`(?s)<w:rPr>.*?</w:rPr>`)
)

func oleEsc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func oleUnesc(s string) string {
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&").Replace(s)
}

// docVarNome devolve o nome da variável de uma instrução DOCVARIABLE.
func docVarNome(instr string) (string, bool) {
	f := strings.Fields(oleUnesc(instr))
	if len(f) < 2 || !strings.EqualFold(f[0], "DOCVARIABLE") {
		return "", false
	}
	nome := f[1]
	if strings.HasPrefix(nome, `"`) {
		resto := strings.Join(f[1:], " ")
		if i := strings.Index(resto[1:], `"`); i >= 0 {
			return resto[1 : i+1], true
		}
	}
	return strings.Trim(nome, `"`), true
}

func runaValor(rpr, valor string) string {
	t := strings.ReplaceAll(oleEsc(valor), "\n", `</w:t><w:br/><w:t xml:space="preserve">`)
	return `<w:r>` + rpr + `<w:t xml:space="preserve">` + t + `</w:t></w:r>`
}

// oleSubstitui troca os campos DOCVARIABLE (simples e complexos) pelo valor.
func oleSubstitui(xml string, vars map[string]string) string {
	busca := func(nome string) (string, bool) {
		for k, val := range vars {
			if strings.EqualFold(k, nome) {
				return val, true
			}
		}
		return "", false
	}
	xml = reSimples.ReplaceAllStringFunc(xml, func(m string) string {
		sub := reSimples.FindStringSubmatch(m)
		nome, ok := docVarNome(sub[1])
		if !ok {
			return m
		}
		val, ok := busca(nome)
		if !ok {
			return m
		}
		return runaValor(reRPr.FindString(m), val)
	})
	// Campos complexos: begin .. instrText .. separate .. resultado .. end.
	const marca = `w:fldCharType="`
	var out strings.Builder
	pos := 0
	for {
		i := strings.Index(xml[pos:], marca+`begin"`)
		if i < 0 {
			break
		}
		i += pos
		ini := strings.LastIndex(xml[:i], "<w:r>")
		if j := strings.LastIndex(xml[:i], "<w:r "); j > ini {
			ini = j
		}
		if ini < pos {
			break
		}
		fim, prof, k := -1, 0, ini
		for k < len(xml) {
			a := strings.Index(xml[k:], marca)
			if a < 0 {
				break
			}
			a += k
			q := strings.Index(xml[a+len(marca):], `"`)
			tipo := xml[a+len(marca) : a+len(marca)+q]
			k = a + len(marca) + q
			if tipo == "begin" {
				prof++
			} else if tipo == "end" {
				prof--
				if prof == 0 {
					fim = strings.Index(xml[k:], "</w:r>")
					if fim >= 0 {
						fim += k + len("</w:r>")
					}
					break
				}
			}
		}
		if fim < 0 {
			break
		}
		campo := xml[ini:fim]
		var instr strings.Builder
		for _, m := range reInstr.FindAllStringSubmatch(campo, -1) {
			instr.WriteString(m[1])
		}
		out.WriteString(xml[pos:ini])
		pos = fim
		if nome, ok := docVarNome(instr.String()); ok {
			if val, ok := busca(nome); ok {
				out.WriteString(runaValor(reRPr.FindString(xml[ini:strings.Index(xml[ini:], "</w:r>")+ini]), val))
				continue
			}
		}
		out.WriteString(campo)
	}
	out.WriteString(xml[pos:])
	return out.String()
}

func (d *oleDoc) gravar(destino string) error {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, f := range d.partes {
		dados := d.dados[f.Name]
		nome := f.Name
		switch {
		case nome == "[Content_Types].xml" && d.dotx:
			dados = []byte(strings.ReplaceAll(string(dados), oleCTTemplate, oleCTDocument))
		case strings.HasPrefix(nome, "word/") && strings.HasSuffix(nome, ".xml") && !strings.Contains(nome[5:], "/"):
			dados = []byte(oleSubstitui(string(dados), d.vars))
		}
		w, err := zw.Create(nome)
		if err != nil {
			return err
		}
		if _, err := w.Write(dados); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	return os.WriteFile(destino, b.Bytes(), 0o644)
}

func (v *VM) registerOLE(n map[string]nativeFn) {
	n["OLE_CREATELINK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		e := v.imprEst()
		e.prox++
		e.ole[e.prox] = &oleDoc{numero: e.prox, vars: map[string]string{}}
		// caractere: os fontes testam If oWord < "0"
		return advplrt.NewString(strconv.Itoa(e.prox)), nil
	}
	n["OLE_NEWFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		cam := normPath(strings.TrimSpace(getArgString(args, 1, "")))
		raw, err := os.ReadFile(cam)
		if err != nil {
			return advplrt.Nil, l4Err("OLE_NewFile: não abriu o modelo %s: %v", cam, err)
		}
		zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			// ponytail: Word 97-2003 (.dot binário) não é suportado sem o Word.
			return advplrt.Nil, l4Err("OLE_NewFile: %s não é Open XML (.docx/.dotx); modelos .dot binários do Word 97-2003 não são suportados — converta para .dotx", cam)
		}
		d.partes, d.dados = zr.File, map[string][]byte{}
		for _, f := range zr.File {
			r, err := f.Open()
			if err != nil {
				return advplrt.Nil, l4Err("OLE_NewFile: %v", err)
			}
			// ponytail: 64 MiB por parte do .docx, contra zip bomb
			b, err := io.ReadAll(io.LimitReader(r, 64<<20))
			r.Close()
			if err != nil {
				return advplrt.Nil, l4Err("OLE_NewFile: %v", err)
			}
			d.dados[f.Name] = b
		}
		if ct, ok := d.dados["[Content_Types].xml"]; ok {
			d.dotx = strings.Contains(string(ct), oleCTTemplate)
		}
		d.modelo, d.aberto, d.salvoEm, d.arquivo = cam, true, "", ""
		return advplrt.Nil, nil
	}
	n["OLE_SETDOCUMENTVAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		d.vars[strings.TrimSpace(getArgString(args, 1, ""))] = advplrt.ToString(getArg(args, 2))
		return advplrt.Nil, nil
	}
	n["OLE_UPDATEFIELDS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, _, err := v.oleDocDe(args) // a substituição acontece ao salvar
		return advplrt.Nil, err
	}
	salvar := func(d *oleDoc, cam string) error {
		if !d.aberto {
			return l4Err("OLE: nenhum arquivo aberto (OLE_NewFile)")
		}
		if err := d.gravar(cam); err != nil {
			return l4Err("OLE_SaveAsFile: %v", err)
		}
		d.salvoEm = cam
		return nil
	}
	n["OLE_SAVEASFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		cam := normPath(strings.TrimSpace(getArgString(args, 1, "")))
		if cam == "" {
			return advplrt.Nil, l4Err("OLE_SaveAsFile: nome do arquivo não informado")
		}
		return advplrt.Nil, salvar(d, cam)
	}
	// OLE_SaveFile(h): grava onde o documento já tem nome (último
	// OLE_SaveAsFile ou o arquivo do OLE_OpenFile); novo de modelo não tem.
	n["OLE_SAVEFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		cam := d.salvoEm
		if cam == "" {
			cam = d.arquivo
		}
		if cam == "" {
			return advplrt.Nil, l4Err("OLE_SaveFile: documento novo sem nome (use OLE_SaveAsFile)")
		}
		return advplrt.Nil, salvar(d, cam)
	}
	// OLE_Initialize(h): prepara o vínculo do ExecInClient no SmartClient;
	// sem Word não há o que preparar.
	n["OLE_INITIALIZE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// ponytail: sem impressora — grava o .docx (no spool) e devolve o caminho.
	n["OLE_PRINTFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		if d.salvoEm == "" {
			cam := filepath.Join(os.TempDir(), "x-polio-spool", fmt.Sprintf("ole_%d_%d.docx", d.numero, time.Now().UnixNano()))
			if err := salvar(d, cam); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.NewString(d.salvoEm), nil
	}
	n["OLE_CLOSEFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, _, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		d.aberto, d.partes, d.dados, d.vars = false, nil, nil, map[string]string{}
		return advplrt.Nil, nil
	}
	n["OLE_CLOSELINK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, e, err := v.oleDocDe(args)
		if err != nil {
			return advplrt.Nil, err
		}
		delete(e.ole, int(advplrt.ToFloat(getArg(args, 0))))
		return advplrt.Nil, nil
	}
	// ponytail: propriedades do Word (visível etc.) não têm efeito sem o Word;
	// "OLE_SetPropertie" é a grafia usada nos fontes reais.
	noop := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["OLE_SETPROPERTY"] = noop
	n["OLE_SETPROPERTIE"] = noop
	n["OLE_EXECUTEMACRO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l4Err("OLE_ExecuteMacro: macros do Word não são suportadas no X-Polio (sem Word)")
	}
}

// ------------------------------------------------------ relatório antigo

func (v *VM) registerLeva5Impr(n map[string]nativeFn) {
	v.registerMSCB(n)
	v.registerVarSetGet(n)
	v.registerOLE(n)

	// Impr(cTexto, cTipo): linha no relatório corrente. "C" (padrão) continua
	// a página; "F" imprime e fecha a página (form feed); "P" abre página nova
	// antes de imprimir. ponytail: não medido no Protheus — o quebra-página
	// automático por limite de linhas não é feito.
	n["IMPR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.legacy()
		tipo := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "C")))
		if tipo == "P" {
			l.endPage()
		}
		txt := getArgString(args, 0, "")
		if txt != "" || tipo != "F" {
			l.put(len(l.page), 0, txt)
		}
		v.setCallerPrivate("LI", advplrt.NewNumber(float64(len(l.page))))
		if tipo == "F" {
			l.endPage()
		}
		return advplrt.Nil, nil
	}
	// ponytail: saída em arquivo/PDF — sem códigos de impressora; a largura
	// da página não é ajustada.
	n["AVALIMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(""), nil
	}
	// ponytail: saída não é matricial — 8 códigos de controle vazios.
	n["READDRIVER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := make([]advplrt.Value, 8)
		for i := range a {
			a[i] = advplrt.NewString("")
		}
		return advplrt.NewArray(a), nil
	}
	// ponytail: não medido no Protheus — largura pelo Private TAMANHO (P/M/G),
	// padrão 132.
	n["__PRTTHINLINE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		w := legacyWidth[strings.ToUpper(strings.TrimSpace(advplrt.ToString(v.dynEnv["TAMANHO"])))]
		if w == 0 {
			w = 132
		}
		return advplrt.NewString(strings.Repeat("-", w)), nil
	}
}
