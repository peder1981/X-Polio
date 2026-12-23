package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 8d: métodos do TReport/TRSection/TRCell/TRFunction/TRBreak que
// faltavam e a lista explícita dos métodos legítimos sem efeito na saída de
// colunas fixas. Método fora da lista dá o erro medido de método inexistente.

type trReportL8d struct {
	totalInLine, tilSet bool
	colSpace            int
	colSet              bool
}

type trSectionL8d struct {
	totalInLine, tilSet    bool
	pageBreak, headerPage  bool
	lineStyle, parentQuery bool
	headerPg               int // página em que o cabeçalho saiu por último
	colSpace               int
	colSet                 bool
	lineCond, onPrintLine  advplrt.Value
	parentFilter, parentPa advplrt.Value
	brk                    *trBreak // quebra cujo total está saindo
}

type trCellL8d struct {
	headerAlign string
	canPrint    advplrt.Value
	negative    string
}

type trFuncL8d struct {
	last     float64
	hasLast  bool
	disabled bool
	page     trAcc
	pageNo   int
}

type trBreakL8d struct {
	nome                  string
	totalText             string
	totalInLine, tilSet   bool
	pageBreak             bool
	onBreak, onPrintTotal advplrt.Value
	lastVal               advplrt.Value
}

// Métodos legítimos sem efeito na saída de colunas fixas (aparência, tela
// de configuração, régua de progresso, filtro de usuário): os nomes vêm da
// documentação das classes e do uso real no corpus.
var (
	trReportSemEfeito = metodos(
		"SetMeter", "IncMeter", "DisableOrientation", "ParamReadOnly", "OnPageBreak",
		"SetLeftMargin", "HideHeader", "ShowHeader", "HideFooter", "ShowFooter",
		"HideParamPage", "ShowParamPage", "CancelPrint", "SetGCVPerg", "SetUseGC",
		"PageHeight", "PageWidth", "PrtRight", "PrtLeft", "PrtCenter", "SetPageNumber",
		"SetCustomText", "Line", "Box", "SayBitmap", "FillRect", "SetEnvironment",
		"SetPreview", "SetEdit", "SetLineHeight", "LineHeight", "SetMsgPrint", "GetParam",
		"SetParam", "NoUserFilter", "SetRow", "SetFile", "End", "SetPageFooter",
		"Char2Pix", "SetPaperSize", "SetMargin", "SetCopies", "SetViewPDF", "SetDynamic",
		"SetXlsxRowSize", "SetEmail", "SetClassifFields", "SetColPos", "PageBreak",
		// grafia da própria TOTVS, em uso em centenas de fontes
		"DisableOrietation", "SetTotalText", "Preview", "Setup", "Init", "Finish",
		"SetSize", "Hide", "SetResolution", "SetFont", "SetOrientation", "SetStartPage",
	)
	trSectionSemEfeito = metodos(
		"SetLineBreak", "SetLeftMargin", "SetCharSeparator", "Printing", "SetPercentage",
		"SetEditCell", "SetReadOnly", "SetEdit", "SetHeaderBreak", "SetAutoSize",
		"ResetCellPos", "SetNoFilter", "ForceLineStyle", "Hide", "Show", "Disable", "Enable",
		"SetCols", "SetFilter", "SetLinesBefore", "CloseQuery", "SetCellBorder",
		"SetUseQuery", "SetLineConditional", "SetClrBack", "SetClrFore", "PageBreak",
		"SetOrder", "SetIdxOrder", "SetTotalPrint", "SetRelation",
		"SetLineHeight", "PrintHeader", "NoUserFilter",
	)
	trCellSemEfeito = metodos(
		"SetCellBreak", "SetLineBreak", "SetAutoSize", "ColPos", "Execute", "SetBorder",
		"SetClrBack", "SetClrFore", "SetBold", "SetColSpace", "SetEdit",
	)
	// ponytail: TRFunction aceita também os métodos de aparência do TRCell
	// (inferido do uso: os mesmos Set* chamados nos dois); não medido.
	trFuncSemEfeito = metodos(
		"HideHeader", "ShowHeader", "SetTotalInLine", "SetTitle", "SetAlign",
		"SetCellBreak", "SetHeaderAlign", "SetNegative", "SetHeaderPage", "SetHeaderSection",
		"SetHeaderBreak", "SetPageBreak", "SetLineStyle", "SetLinesBefore", "SetPercentage",
		"SetAutoSize", "ResetCellPos", "SetCols", "SetColSpace", "SetLineHeight",
		"SetTotalText", "SetCondition", "SetCellBorder", "SetCharSeparator",
		"SetCellBreak", "SetLineBreak", "SetBorder", "SetClrBack", "SetClrFore", "SetBold", "SetEdit",
	)
	trBreakSemEfeito = metodos("HideHeader", "ShowHeader", "Execute")
	trPageSemEfeito  = metodos("PageHeight", "PageWidth", "IsLandscape", "SetPageNumber")
)

func (v *VM) l8dTReport(r *trReport, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "SETTOTALINLINE":
		// Totais em linha (.T., padrão) ou um por linha (.F.) em todas as
		// seções que não definiram o próprio.
		r.l8d.totalInLine, r.l8d.tilSet = optBool(args, 0, true), true
		return advplrt.Nil, nil
	case "CANCELED": // sem tela de impressão não há cancelamento
		return advplrt.False, nil
	case "GETORDER":
		return advplrt.NewNumber(1), nil
	case "SETCOLSPACE":
		r.l8d.colSpace, r.l8d.colSet = int(advplrt.ToFloat(getArg(args, 0))), true
		return advplrt.Nil, nil
	case "GETFUNCTION":
		nome := strings.TrimSpace(getArgString(args, 0, ""))
		for _, s := range allSections(r.sections) {
			for _, f := range s.funcs {
				if strings.EqualFold(f.name, nome) {
					return f.obj, nil
				}
			}
		}
		return advplrt.Nil, nil
	}
	return semEfeitoVal(r.obj, method, trReportSemEfeito)
}

func (v *VM) l8dTRSection(s *trSection, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "CANCEL": // o cancelamento é do relatório (TReport:Cancel)
		return advplrt.NewBool(s.rep != nil && s.rep.cancel), nil
	case "SETTOTALINLINE":
		s.l8d.totalInLine, s.l8d.tilSet = optBool(args, 0, true), true
	case "SETPAGEBREAK":
		s.l8d.pageBreak = optBool(args, 0, true)
	case "SETHEADERPAGE":
		s.l8d.headerPage = optBool(args, 0, true)
	case "SETLINESTYLE":
		s.l8d.lineStyle = optBool(args, 0, true)
	case "SETCOLSPACE":
		s.l8d.colSpace, s.l8d.colSet = int(advplrt.ToFloat(getArg(args, 0))), true
	case "SETLINECONDITION":
		s.l8d.lineCond = getArg(args, 0)
	case "ONPRINTLINE":
		s.l8d.onPrintLine = getArg(args, 0)
	case "SETPARENTQUERY":
		s.l8d.parentQuery = optBool(args, 0, true)
	case "SETPARENTFILTER":
		s.l8d.parentFilter, s.l8d.parentPa = getArg(args, 0), getArg(args, 1)
	case "GETADVPLEXP", "GETSQLEXP":
		// Filtro do usuário (tela de personalização): o X-Polio não tem a
		// tela, então não há filtro — texto vazio.
		return advplrt.NewString(""), nil
	case "GETBREAK":
		nome := strings.TrimSpace(getArgString(args, 0, ""))
		for _, b := range s.breaks {
			if nome == "" || strings.EqualFold(b.l8d.nome, nome) || strings.EqualFold(strings.TrimSpace(b.title), nome) {
				return b.obj, nil
			}
		}
		return advplrt.Nil, nil
	default:
		return semEfeitoVal(s.obj, method, trSectionSemEfeito)
	}
	return advplrt.Nil, nil
}

// l8dTRBreakNew: TRBreak():New(oParent, uBreak, uTitle, lTotalInLine,
// cName, lPageBreak) — os três últimos, quando informados com o tipo certo.
func l8dTRBreakNew(b *trBreak, args []advplrt.Value) {
	if x, ok := getArg(args, 3).(*advplrt.BoolValue); ok {
		b.l8d.totalInLine, b.l8d.tilSet = x.Val, true
	}
	if x, ok := getArg(args, 4).(*advplrt.StringValue); ok {
		b.l8d.nome = strings.TrimSpace(x.Val)
	}
	if x, ok := getArg(args, 5).(*advplrt.BoolValue); ok {
		b.l8d.pageBreak = x.Val
	}
}

func (v *VM) l8dTRCell(c *trCell, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "SETHEADERALIGN":
		c.l8d.headerAlign = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	case "SETCANPRINT":
		c.l8d.canPrint = getArg(args, 0)
	case "SETNEGATIVE":
		c.l8d.negative = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	case "GETSIZE", "GETCELLSIZE":
		return advplrt.NewNumber(float64(c.width())), nil
	case "ENABLED":
		return advplrt.NewBool(!c.hidden), nil
	case "NAME":
		return advplrt.NewString(c.name), nil
	case "PICTURE":
		return advplrt.NewString(c.pic), nil
	case "GETTEXT":
		x, err := v.cellValue(c)
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewString(v.formatValue(x, c.pic)), nil
	case "GETFIELDINFO":
		// Título, picture e tamanho do campo no dicionário (SX3).
		campo := strings.TrimSpace(getArgString(args, 0, c.name))
		if t := strings.TrimSpace(v.sx3Value(campo, "X3_TITULO")); t != "" {
			c.title = t
		}
		if p := v.sx3Value(campo, "X3_PICTURE"); strings.TrimSpace(p) != "" {
			c.pic = p
		}
		if r, err := v.callNat("TAMSX3", advplrt.NewString(campo)); err == nil {
			if a := arr(r); len(a) > 0 && advplrt.ToFloat(a[0]) > 0 {
				c.size = int(advplrt.ToFloat(a[0]))
				c.obj.SetProp("NSIZE", advplrt.NewNumber(float64(c.size)))
			}
		}
	default:
		return semEfeitoVal(c.obj, method, trCellSemEfeito)
	}
	return advplrt.Nil, nil
}

func (v *VM) l8dTRFunc(f *trFunc, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "SECTIONVALUE":
		return advplrt.NewNumber(f.secAcc.result(f.fn)), nil
	case "REPORTVALUE":
		return advplrt.NewNumber(f.rep.result(f.fn)), nil
	case "PAGEVALUE":
		return advplrt.NewNumber(f.l8d.page.result(f.fn)), nil
	case "RESETSECTION":
		f.secAcc = trAcc{}
	case "RESETREPORT":
		f.rep = trAcc{}
	case "GETLASTVALUE":
		if f.l8d.hasLast {
			return advplrt.NewNumber(f.l8d.last), nil
		}
		return advplrt.NewNumber(f.secAcc.result(f.fn)), nil
	case "DISABLE":
		f.l8d.disabled = true
	case "ENABLE":
		f.l8d.disabled = false
	case "SETPICTURE":
		f.pic = advplrt.ToString(getArg(args, 0))
	case "SETFORMULA":
		f.formula = getArg(args, 0)
	default:
		return semEfeitoVal(f.obj, method, trFuncSemEfeito)
	}
	return advplrt.Nil, nil
}

func (v *VM) l8dTRBreak(b *trBreak, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "SETTOTALTEXT":
		b.l8d.totalText = advplrt.ToString(getArg(args, 0))
	case "SETTOTALINLINE":
		b.l8d.totalInLine, b.l8d.tilSet = optBool(args, 0, true), true
	case "SETPAGEBREAK":
		b.l8d.pageBreak = optBool(args, 0, true)
	case "ONBREAK":
		b.l8d.onBreak = getArg(args, 0)
	case "ONPRINTTOTAL":
		b.l8d.onPrintTotal = getArg(args, 0)
	case "GETLASTVALUE":
		if b.l8d.lastVal == nil {
			return advplrt.Nil, nil
		}
		return b.l8d.lastVal, nil
	case "PRINTTOTAL":
		if b.sec != nil && b.started {
			v.trBreakTotal(b.sec, b)
		}
	default:
		return semEfeitoVal(b.obj, method, trBreakSemEfeito)
	}
	return advplrt.Nil, nil
}

// l8dTRSemEstado: objetos da família sem estado nativo (TRPage, o oPage do
// TReport).
func l8dTRSemEstado(obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if obj.ClassName == "TRPage" && method == "SETPAPERSIZE" {
		obj.SetProp("NPAPERSIZE", getArg(args, 0))
		return advplrt.Nil, nil
	}
	if obj.ClassName == "TRPage" {
		return semEfeitoVal(obj, method, trPageSemEfeito)
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// sep: espaço entre colunas (SetColSpace, em caracteres; padrão 1).
func (s *trSection) sep() string {
	n := 1
	if s.l8d.colSet {
		n = s.l8d.colSpace
	} else if s.rep != nil && s.rep.l8d.colSet {
		n = s.rep.l8d.colSpace
	}
	if n < 0 {
		n = 0
	}
	return strings.Repeat(" ", n)
}

// totalInLine: a quebra em curso, a seção e o relatório, nesta ordem.
func (s *trSection) totalInLine() bool {
	if b := s.l8d.brk; b != nil && b.l8d.tilSet {
		return b.l8d.totalInLine
	}
	if s.l8d.tilSet {
		return s.l8d.totalInLine
	}
	if s.rep != nil && s.rep.l8d.tilSet {
		return s.rep.l8d.totalInLine
	}
	return true
}

// fitHeader: título da coluna com o alinhamento de SetHeaderAlign.
func (c *trCell) fitHeader(t string) string {
	w := c.width()
	switch c.l8d.headerAlign {
	case "RIGHT":
		return fit(t, w, true)
	case "LEFT":
		return fit(t, w, false)
	case "CENTER":
		r := []rune(t)
		if len(r) >= w {
			return string(r[:w])
		}
		esq := (w - len(r)) / 2
		return strings.Repeat(" ", esq) + t + strings.Repeat(" ", w-len(r)-esq)
	}
	return fit(t, w, c.right())
}

// l8dLinhaImprime: SetLineCondition e OnPrintLine; .F. em qualquer um pula
// a linha.
func (v *VM) l8dLinhaImprime(s *trSection) (bool, error) {
	for _, b := range []advplrt.Value{s.l8d.lineCond, s.l8d.onPrintLine} {
		if !isBlock(b) {
			continue
		}
		r, err := v.callBlockSync(b)
		if err != nil {
			return false, err
		}
		if bv, ok := r.(*advplrt.BoolValue); ok && !bv.Val {
			return false, nil
		}
	}
	return true, nil
}

// l8dImprimeCelulas: linha da seção (ou uma célula por linha com
// SetLineStyle); SetCanPrint em branco deixa a célula vazia.
func (v *VM) l8dImprimeCelulas(s *trSection, vals []advplrt.Value) error {
	var row []string
	var cellVals []advplrt.Value
	for i, c := range s.cells {
		if c.hidden {
			continue
		}
		txt, val := v.formatValue(vals[i], c.pic), vals[i]
		if isBlock(c.l8d.canPrint) {
			r, err := v.callBlockSync(c.l8d.canPrint)
			if err != nil {
				return err
			}
			if !advplrt.ToBool(r) {
				txt, val = "", advplrt.NewString("")
			}
		}
		if s.l8d.lineStyle {
			s.rep.out.add(repLine{text: strings.TrimSpace(c.title) + ": " + txt, cells: []advplrt.Value{advplrt.NewString(strings.TrimSpace(c.title)), val}})
			continue
		}
		row = append(row, fit(txt, c.width(), c.right()))
		cellVals = append(cellVals, val)
	}
	if s.l8d.lineStyle {
		return nil
	}
	s.rep.out.add(repLine{text: strings.Join(row, s.sep()), cells: cellVals})
	return nil
}

// l8dTotalEmColuna: SetTotalInLine(.F.) — um total por linha, com o título
// da função (ou da célula).
func (v *VM) l8dTotalEmColuna(s *trSection, fs []*trFunc, acc func(*trFunc) *trAcc) {
	for _, f := range fs {
		if f.l8d.disabled {
			continue
		}
		var x advplrt.Value = advplrt.NewNumber(acc(f).result(f.fn))
		if f.fn == "ONPRINT" && isBlock(f.formula) {
			if r, err := v.callBlockSync(f.formula); err == nil {
				x = r
			}
		}
		pic := f.pic
		if pic == "" {
			pic = f.cell.pic
		}
		t := strings.TrimSpace(f.title)
		if t == "" {
			t = strings.TrimSpace(f.cell.title)
		}
		txt := v.formatValue(x, pic)
		s.rep.out.add(repLine{text: t + ": " + txt, cells: []advplrt.Value{advplrt.NewString(t), x}})
	}
}

func (v *VM) l8dValorQuebra(b *trBreak, s *trSection, vals []advplrt.Value) advplrt.Value {
	if b.cell != nil {
		for i, c := range s.cells {
			if c == b.cell {
				return vals[i]
			}
		}
	}
	return advplrt.NewString(b.last)
}

// l8dOnBreak: bloco da quebra com o valor anterior e o novo.
func (v *VM) l8dOnBreak(b *trBreak, novo string) error {
	if !isBlock(b.l8d.onBreak) {
		return nil
	}
	ant := b.l8d.lastVal
	if ant == nil {
		ant = advplrt.NewString(b.last)
	}
	_, err := v.callBlockSync(b.l8d.onBreak, ant, advplrt.NewString(novo))
	return err
}

// l8dDepoisDaQuebra: OnPrintTotal e SetPageBreak da quebra.
func (v *VM) l8dDepoisDaQuebra(s *trSection, b *trBreak) error {
	if isBlock(b.l8d.onPrintTotal) {
		if _, err := v.callBlockSync(b.l8d.onPrintTotal); err != nil {
			return err
		}
	}
	if b.l8d.pageBreak {
		s.rep.out.newPage()
	}
	return nil
}

// l8dFilhas: depois da linha da seção pai, as seções filhas com
// SetParentQuery/SetParentFilter imprimem as suas linhas. Devolve true quando
// uma filha consumiu a query do pai (o pai não deve saltar o registro).
func (v *VM) l8dFilhas(s *trSection, alias string) (bool, error) {
	consumiu := false
	for _, f := range s.children {
		if !f.l8d.parentQuery && !isBlock(f.l8d.parentFilter) {
			continue
		}
		if err := v.l8dPrintFilha(f); err != nil {
			return consumiu, err
		}
		if f.l8d.parentQuery {
			consumiu = true
		}
		if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
			return consumiu, err
		}
	}
	return consumiu, nil
}

// l8dPrintFilha: Print da seção filha. Com SetParentQuery lê a query do pai
// a partir do registro corrente enquanto o filtro (SetParentFilter) valer;
// com tabela própria percorre-a do início e imprime só as linhas do filtro.
func (v *VM) l8dPrintFilha(s *trSection) error {
	alias := s.alias
	if alias == "" && len(s.tables) > 0 {
		alias = s.tables[0]
	}
	compartilhada := s.l8d.parentQuery || alias == ""
	if compartilhada && s.parent != nil {
		alias = s.parent.alias
		if alias == "" && len(s.parent.tables) > 0 {
			alias = s.parent.tables[0]
		}
	}
	if alias == "" {
		return nil
	}
	var param advplrt.Value = advplrt.Nil
	if isBlock(s.l8d.parentPa) {
		r, err := v.callBlockSync(s.l8d.parentPa)
		if err != nil {
			return err
		}
		param = r
	}
	vale := func() (bool, error) {
		if !isBlock(s.l8d.parentFilter) {
			return true, nil
		}
		r, err := v.callBlockSync(s.l8d.parentFilter, param)
		return advplrt.ToBool(r), err
	}
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return err
	}
	if !compartilhada {
		if _, err := v.callNat("DBGOTOP"); err != nil {
			return err
		}
	}
	for v.dbEngine != nil && !v.dbEngine.EOF() && !s.rep.cancel {
		ok, err := vale()
		if err != nil {
			return err
		}
		if !ok && compartilhada {
			break
		}
		if ok {
			if err := v.trPrintLine(s); err != nil {
				return err
			}
		}
		if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
			return err
		}
		if _, err := v.callNat("DBSKIP"); err != nil {
			return err
		}
		if compartilhada && !isBlock(s.l8d.parentFilter) {
			break // sem filtro, a filha imprime só o registro corrente
		}
	}
	return v.trFinish(s)
}

// pageAdd acumula o totalizador da página corrente (PageValue).
func (f *trFuncL8d) pageAdd(x float64, pagina int) {
	if f.pageNo != pagina {
		f.page, f.pageNo = trAcc{}, pagina
	}
	f.page.add(x)
}
