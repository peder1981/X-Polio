package vm

// Leva 4 de compatibilidade Protheus: dicionário (FWVetByDic, ChkFile,
// AliasInDic, FWSX3Util, GetAdvFVal), usuários (PswOrder/PswSeek/PswRet,
// UsrRetName), módulo (SetModulo), moeda (xMoeda, RecMoeda), GetMark,
// FWJsonDeserialize, FWFileReader e utilitários de tela sem efeito.
// Comportamento medido no Protheus real (build 7.00.210324P); ver a nota
// Joplin "Protheus real — comportamento medido de PswRet, SetModulo...".

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// leva4State guarda o estado por VM das funções da leva 4.
type leva4State struct {
	pswOrder int
	pswRow   map[string]string // registro do último PswSeek (nil: não achou)
	pswID    string
}

func (v *VM) l4() *leva4State {
	if v.leva4 == nil {
		v.leva4 = &leva4State{pswOrder: 1}
	}
	return v.leva4
}

func padR(s string, n int) string {
	s = strings.TrimRight(s, " ")
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}

func l4Num(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

// l4Rows roda a consulta no banco da VM (nil sem banco).
func (v *VM) l4Rows(q string, args ...any) ([]map[string]string, error) {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil, nil
	}
	return l4Query(eng, q, args...)
}

// l4Query/l4Exec trocam cada ? por literal escapado: o DBAccess não aceita
// parâmetros, e o literal funciona nos quatro bancos.
func l4Query(eng SQLEngine, q string, args ...any) ([]map[string]string, error) {
	return eng.QueryRows(inlineArgsBS(q, args, engBackslash(eng)))
}

func l4Exec(eng SQLEngine, q string, args ...any) error {
	return eng.Exec(inlineArgsBS(q, args, engBackslash(eng)))
}

// engBackslash: o servidor do motor trata "\\" como escape em literal?
func engBackslash(eng SQLEngine) bool {
	b, ok := eng.(db.BackslashEscaper)
	return ok && b.BackslashEscapes()
}

func inlineArgs(q string, args []any) string { return inlineArgsBS(q, args, false) }

func inlineArgsBS(q string, args []any, backslash bool) string {
	if len(args) == 0 {
		return q
	}
	var b strings.Builder
	i := 0
	for _, r := range q {
		if r == '?' && i < len(args) {
			b.WriteString(sqlLit(args[i], backslash))
			i++
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func sqlLit(x any, backslash bool) string {
	switch t := x.(type) {
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return db.SQLString(fmt.Sprint(x), backslash)
}

// sqlEqTrim compara campo CHAR do Protheus (gravado com espaços à direita)
// com um valor, nos quatro bancos. Valor em branco precisa de cuidado: no
// Oracle RTRIM('  ') é NULL, e no Postgres/MSSQL/SQLite é ”.
func sqlEqTrim(col, val string) (string, []any) {
	val = strings.TrimSpace(val)
	if val == "" {
		return "(RTRIM(" + col + ") IS NULL OR RTRIM(" + col + ") = '')", nil
	}
	return "RTRIM(" + col + ") = ?", []any{val}
}

// l4Err é o erro capturável por Try/Catch (o fmt.Errorf aborta o programa).
func l4Err(format string, a ...any) error {
	return advplrt.NewError(fmt.Sprintf(strings.ReplaceAll(format, "%w", "%v"), a...))
}

// catchable torna capturável o erro do motor de banco.
func catchable(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*advplrt.ErrorValue); ok {
		return err
	}
	return advplrt.NewError(err.Error())
}

// tableExists vale também sob o DBAccess, que não lê a estrutura de tabela vazia.
func tableExists(eng SQLEngine, table string) bool {
	if len(tableCols(eng, table)) > 0 {
		return true
	}
	_, err := eng.QueryRows("SELECT COUNT(*) AS N FROM " + table)
	return err == nil
}

func (v *VM) l4Cols(table string) map[string]bool {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return map[string]bool{}
	}
	return tableCols(eng, table)
}

func notDel(cols map[string]bool) string {
	if cols["D_E_L_E_T_"] {
		return " AND D_E_L_E_T_ = ' '"
	}
	return ""
}

// --- dicionário ---

type sx3Campo struct {
	campo, tipo, descr string
	tam, dec           int
	virtual            bool
}

// sx3Campos lê os campos do alias no SX3, na ordem do X3_ORDEM.
func (v *VM) sx3Campos(alias string) ([]sx3Campo, error) {
	have := v.l4Cols("SX3")
	if !have["X3_CAMPO"] || !have["X3_ARQUIVO"] {
		return nil, nil
	}
	sel := "X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL"
	for _, c := range []string{"X3_DESCRIC", "X3_CONTEXT"} {
		if have[c] {
			sel += ", " + c
		}
	}
	order := ""
	if have["X3_ORDEM"] {
		order = " ORDER BY X3_ORDEM"
	}
	rows, err := v.l4Rows("SELECT "+sel+" FROM SX3 WHERE RTRIM(X3_ARQUIVO) = ?"+notDel(have)+order,
		strings.ToUpper(strings.TrimSpace(alias)))
	if err != nil {
		return nil, l4Err("SX3 %s: %w", alias, err)
	}
	out := make([]sx3Campo, 0, len(rows))
	for _, r := range rows {
		out = append(out, sx3FromRow(r))
	}
	return out, nil
}

func sx3FromRow(r map[string]string) sx3Campo {
	return sx3Campo{
		campo:   strings.TrimSpace(rowGet(r, "X3_CAMPO")),
		tipo:    strings.TrimSpace(rowGet(r, "X3_TIPO")),
		descr:   strings.TrimSpace(rowGet(r, "X3_DESCRIC")),
		tam:     int(l4Num(rowGet(r, "X3_TAMANHO"))),
		dec:     int(l4Num(rowGet(r, "X3_DECIMAL"))),
		virtual: strings.TrimSpace(rowGet(r, "X3_CONTEXT")) == "V",
	}
}

// sx3Campo1 lê um campo do SX3 (ok=false se não existe).
func (v *VM) sx3Campo1(campo string) (sx3Campo, bool, error) {
	have := v.l4Cols("SX3")
	if !have["X3_CAMPO"] {
		return sx3Campo{}, false, nil
	}
	sel := "X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL"
	for _, c := range []string{"X3_DESCRIC", "X3_CONTEXT"} {
		if have[c] {
			sel += ", " + c
		}
	}
	rows, err := v.l4Rows("SELECT "+sel+" FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have),
		strings.ToUpper(strings.TrimSpace(campo)))
	if err != nil {
		return sx3Campo{}, false, l4Err("SX3 %s: %w", campo, err)
	}
	if len(rows) == 0 {
		return sx3Campo{}, false, nil
	}
	return sx3FromRow(rows[0]), true, nil
}

// aliasInDic: o alias está no SX2; sem SX2, a tabela física existe.
func (v *VM) aliasInDic(alias string) (bool, error) {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	if alias == "" {
		return false, nil
	}
	if have := v.l4Cols("SX2"); have["X2_CHAVE"] {
		rows, err := v.l4Rows("SELECT X2_CHAVE FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
		if err != nil {
			return false, l4Err("SX2 %s: %w", alias, err)
		}
		return len(rows) > 0, nil
	}
	fis, err := v.mvcPhys(alias)
	if err != nil {
		return false, nil
	}
	return len(v.l4Cols(fis)) > 0, nil
}

// blankField é o valor em branco do campo conforme o SX3.
func (v *VM) blankField(campo string) (advplrt.Value, error) {
	f, ok, err := v.sx3Campo1(campo)
	if err != nil || !ok {
		return advplrt.NewString(""), err
	}
	switch f.tipo {
	case "N":
		return advplrt.NewNumber(0), nil
	case "D":
		return v.callNat("CTOD", advplrt.NewString(""))
	case "L":
		return advplrt.False, nil
	case "C":
		return advplrt.NewString(strings.Repeat(" ", f.tam)), nil
	}
	return advplrt.NewString(""), nil
}

// --- usuários (SYS_USR, tabelas globais do Protheus 12) ---

func (v *VM) pswSeek(chave string, ordem int) (map[string]string, error) {
	have := v.l4Cols("SYS_USR")
	if !have["USR_ID"] {
		return nil, nil
	}
	where := "RTRIM(USR_ID) = ?"
	arg := strings.TrimSpace(chave)
	if ordem == 2 {
		where = "UPPER(RTRIM(USR_CODIGO)) = ?"
		arg = strings.ToUpper(arg)
	}
	rows, err := v.l4Rows("SELECT * FROM SYS_USR WHERE "+where+notDel(have), arg)
	if err != nil {
		return nil, l4Err("PswSeek: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}

// pswSeekGrupo acha o grupo e o devolve com as chaves do cadastro de
// usuários (ID, código, nome, bloqueio), para o PswRet montar o aUser.
func (v *VM) pswSeekGrupo(chave string, ordem int) (map[string]string, error) {
	have := v.l4Cols("SYS_GRP_GROUP")
	if !have["GR__ID"] {
		return nil, nil
	}
	where, arg := "RTRIM(GR__ID) = ?", strings.TrimSpace(chave)
	if ordem == 2 {
		where, arg = "UPPER(RTRIM(GR__CODIGO)) = ?", strings.ToUpper(arg)
	}
	rows, err := v.l4Rows("SELECT * FROM SYS_GRP_GROUP WHERE "+where+notDel(have), arg)
	if err != nil || len(rows) == 0 {
		return nil, catchable(err)
	}
	g := rows[0]
	return map[string]string{"USR_ID": rowGet(g, "GR__ID"), "USR_CODIGO": rowGet(g, "GR__CODIGO"),
		"USR_NOME": rowGet(g, "GR__NOME"), "USR_MSBLQL": rowGet(g, "GR__MSBLQL")}, nil
}

// pswAcessos: aCfg[5], 512 posições S/N pelo SYS_USR_ACCESS (USR_CODACESSO
// é a posição); sem a linha do acesso, "N".
func (v *VM) pswAcessos(id string) (string, error) {
	acc := []byte(strings.Repeat("N", 512))
	have := v.l4Cols("SYS_USR_ACCESS")
	if have["USR_CODACESSO"] && id != "" {
		rows, err := v.l4Rows("SELECT USR_CODACESSO, USR_ACESSO FROM SYS_USR_ACCESS WHERE RTRIM(USR_ID) = ?"+notDel(have), id)
		if err != nil {
			return "", l4Err("PswRet: %w", err)
		}
		for _, r := range rows {
			if i := int(l4Num(rowGet(r, "USR_CODACESSO"))); i >= 1 && i <= len(acc) && strings.TrimSpace(rowGet(r, "USR_ACESSO")) == "T" {
				acc[i-1] = 'S'
			}
		}
	}
	return string(acc), nil
}

func (v *VM) l4Date(s string) advplrt.Value {
	s = strings.TrimSpace(s)
	if len(s) >= 10 && s[4] == '-' { // AAAA-MM-DD (coluna DATE do banco)
		s = s[:4] + s[5:7] + s[8:10]
	}
	if len(s) != 8 {
		r, _ := v.callNat("CTOD", advplrt.NewString(""))
		return r
	}
	r, _ := v.callNat("STOD", advplrt.NewString(s))
	return r
}

func strsArr(ss ...string) *advplrt.ArrayValue {
	out := make([]advplrt.Value, len(ss))
	for i, s := range ss {
		out[i] = advplrt.NewString(s)
	}
	return advplrt.NewArray(out)
}

// pswRet monta {aUser, aCfg, aMenus, aExtra} do último PswSeek.
func (v *VM) pswRet() (*advplrt.ArrayValue, error) {
	st := v.l4()
	r := st.pswRow
	str, num, empty := advplrt.NewString, func(f float64) advplrt.Value { return advplrt.NewNumber(f) }, func() advplrt.Value { return advplrt.NewArray(nil) }
	var user []advplrt.Value
	if r == nil {
		user = []advplrt.Value{str(""), str(""), str(""), str(""), empty(), v.l4Date(""), num(0), advplrt.False,
			advplrt.False, empty(), str(""), str(""), str(""), str(""), num(0), v.l4Date(""), advplrt.False, num(0),
			advplrt.False, str(""), str(""), str(""), empty(), v.l4Date(""), num(0), empty()}
	} else {
		id := strings.TrimSpace(rowGet(r, "USR_ID"))
		grupos, err := v.l4List("SYS_USR_GROUPS", "USR_GRUPO", id)
		if err != nil {
			return nil, err
		}
		vinc := strings.Repeat(" ", 20)
		if have := v.l4Cols("SYS_USR_VINCFUNC"); have["USR_ID"] {
			rows, err := v.l4Rows("SELECT * FROM SYS_USR_VINCFUNC WHERE RTRIM(USR_ID) = ?"+notDel(have), id)
			if err != nil {
				return nil, l4Err("PswRet: %w", err)
			}
			if len(rows) > 0 {
				vinc = padR(rowGet(rows[0], "USR_GRPEMP"), 2) + padR(rowGet(rows[0], "USR_FILIAL"), 12) + padR(rowGet(rows[0], "USR_CODFUNC"), 6)
			}
		}
		g := make([]advplrt.Value, len(grupos))
		for i, x := range grupos {
			g[i] = str(x)
		}
		user = []advplrt.Value{
			str(id), str(padR(rowGet(r, "USR_CODIGO"), 25)), str("******"), str(padR(rowGet(r, "USR_NOME"), 40)),
			empty(), v.l4Date(""), num(0), advplrt.True, advplrt.False, advplrt.NewArray(g),
			// ponytail: [11] superiores (SYS_USR_SUPER) vem vazio — a base medida não tinha linhas para mapear
			str(""),
			str(padR(rowGet(r, "USR_DEPTO"), 40)), str(padR(rowGet(r, "USR_CARGO"), 40)), str(padR(rowGet(r, "USR_EMAIL"), 150)),
			num(l4Num(rowGet(r, "USR_QTDACESSOS"))), v.l4Date(rowGet(r, "USR_DTCHGPSW")),
			advplrt.NewBool(strings.TrimSpace(rowGet(r, "USR_MSBLQL")) == "1"), num(l4Num(rowGet(r, "USR_ANO"))),
			advplrt.False, str(padR(rowGet(r, "USR_RAMAL"), 4)), str(strings.Repeat(" ", 7)), str(vinc),
			advplrt.NewArray([]advplrt.Value{advplrt.True, num(0), num(0)}), v.l4Date(rowGet(r, "USR_DTINC")),
			num(l4Num(rowGet(r, "USR_NIVELREAD"))), empty(),
		}
	}
	horas := make([]string, 7)
	for i := range horas {
		horas[i] = "00:00|23:59"
	}
	// ponytail: aCfg com os valores padrão medidos no Protheus (horários
	// livres, spool, driver), menos os acessos ([5], do SYS_USR_ACCESS).
	acessos, err := v.pswAcessos(st.pswID)
	if err != nil {
		return nil, err
	}
	cfg := []advplrt.Value{strsArr(horas...), num(1), str(padR(`\SPOOL\`, 100)), str(padR("EPSON.DRV", 80)),
		str(acessos), strsArr("@@@@"), str(""), num(1), num(1), num(1), advplrt.False,
		str(strings.Repeat(" ", 80)), advplrt.False}
	menus, err := v.pswMenus(st.pswID)
	if err != nil {
		return nil, err
	}
	extra := []advplrt.Value{advplrt.False, str(strings.Repeat(" ", 8)), str(strings.Repeat(" ", 8)), num(0)}
	return advplrt.NewArray([]advplrt.Value{advplrt.NewArray(user), advplrt.NewArray(cfg), menus, advplrt.NewArray(extra)}), nil
}

// l4List lê uma coluna das linhas do usuário numa tabela SYS_USR_*.
func (v *VM) l4List(table, col, id string) ([]string, error) {
	have := v.l4Cols(table)
	if !have["USR_ID"] || !have[col] {
		return nil, nil
	}
	order := ""
	if have["R_E_C_N_O_"] {
		order = " ORDER BY R_E_C_N_O_"
	}
	rows, err := v.l4Rows("SELECT "+col+" FROM "+table+" WHERE RTRIM(USR_ID) = ?"+notDel(have)+order, id)
	if err != nil {
		return nil, l4Err("%s: %w", table, err)
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = rowGet(r, col)
	}
	return out, nil
}

// pswMenus: 99 entradas StrZero(módulo,2) + nível + "/SYSTEM/<SIGAxxx>.XNU"
// (sem menu, só o prefixo; o 99 vem como prefixo + "SIGACFG").
func (v *VM) pswMenus(id string) (*advplrt.ArrayValue, error) {
	mods := map[int]map[string]string{}
	if have := v.l4Cols("SYS_USR_MODULE"); have["USR_ID"] && id != "" {
		rows, err := v.l4Rows("SELECT * FROM SYS_USR_MODULE WHERE RTRIM(USR_ID) = ?"+notDel(have), id)
		if err != nil {
			return nil, l4Err("SYS_USR_MODULE: %w", err)
		}
		for _, r := range rows {
			mods[int(l4Num(rowGet(r, "USR_MODULO")))] = r
		}
	}
	out := make([]advplrt.Value, 99)
	for i := 1; i <= 99; i++ {
		// ponytail: módulo sem linha na SYS_USR_MODULE sai com nível 5 e
		// sem menu (o padrão do Protheus para nível)
		nivel, menu := "5", ""
		if r, ok := mods[i]; ok {
			nivel = strconv.Itoa(int(l4Num(rowGet(r, "USR_NIVEL"))))
			if strings.TrimSpace(rowGet(r, "USR_ARQMENU")) != "" {
				menu = strings.TrimSpace(rowGet(r, "USR_CODMOD"))
			}
		}
		s := fmt.Sprintf("%02d%s", i, nivel)
		if menu != "" {
			if i == 99 {
				s += menu
			} else {
				s += "/SYSTEM/" + menu + ".XNU"
			}
		}
		out[i-1] = advplrt.NewString(s)
	}
	return advplrt.NewArray(out), nil
}

// usrCampo devolve a coluna do usuário (atual, se id vazio), sem espaços.
func (v *VM) usrCampo(args []advplrt.Value, col string) (advplrt.Value, error) {
	id := getArgString(args, 0, "")
	if strings.TrimSpace(id) == "" {
		r, _ := v.callNat("RETCODUSR")
		id = advplrt.ToString(r)
	}
	r, err := v.pswSeek(id, 1)
	if err != nil || r == nil {
		return advplrt.NewString(""), err
	}
	return advplrt.NewString(strings.TrimSpace(rowGet(r, col))), nil
}

// modulos é a numeração dos módulos (SYS_USR_MODULE do Protheus 12).
var modulos = strings.Fields(`SIGAATF SIGACOM SIGACON SIGAEST SIGAFAT SIGAFIN SIGAGPE SIGAFAS SIGAFIS SIGAPCP
SIGAVEI SIGALOJA SIGATMK SIGAOFI SIGARPM SIGAPON SIGAEIC SIGATCF SIGAMNT SIGARSP SIGAQIE SIGAQMT SIGAFRT
SIGAQDO SIGAQIP SIGATRM SIGAEIF SIGATEC SIGAEEC SIGAEFF SIGAECO SIGAAFV SIGAPLS SIGACTB SIGAMDT SIGAQNC
SIGAQAD SIGAQCP SIGAOMS SIGACSA SIGAPEC SIGAWMS SIGATMS SIGAPMS SIGACDA SIGAACD SIGAPPAP SIGAREP SIGAGE
SIGAEDC SIGAHSP SIGAVDOC SIGAAPD SIGAGSP SIGACRD SIGASGA SIGAPCO SIGAGPR SIGAGAC SIGAPRA SIGAGFP SIGAHHG
SIGAHPL SIGAAPT SIGAGAV SIGAICE SIGAAGR SIGAARM SIGAGCT SIGAORG SIGALVE SIGAFSM SIGACRM SIGABPM SIGAAPON
SIGAJURI SIGAPFS SIGAGFE SIGASFC SIGAACV SIGALOG SIGADPR SIGAVPON SIGATAF SIGAESS SIGAVDF SIGAGCP SIGAGTP
SIGATUR SIGAGCV SIGAPDS SIGATFL SIGACEN SIGALOC SIGAGFR SIGAESP2 SIGAESP SIGAESP1`)

func moduloNum(nome string) int {
	nome = strings.ToUpper(strings.TrimSpace(nome))
	for i, m := range modulos { // SIGACFG (99) dá 0 no SetModulo, como medido
		if m == nome {
			return i + 1
		}
	}
	return 0
}

// --- moeda (SM2) ---

func (v *VM) taxaMoeda(moeda int, data advplrt.Value) (float64, error) {
	if moeda <= 1 {
		return 1, nil
	}
	fis, err := v.mvcPhys("SM2")
	if err != nil {
		return 0, nil
	}
	col := fmt.Sprintf("M2_MOEDA%d", moeda)
	have := v.l4Cols(fis)
	if !have[col] || !have["M2_DATA"] {
		return 0, nil
	}
	d, _ := v.callNat("DTOS", data)
	rows, err := v.l4Rows("SELECT "+col+" AS T FROM "+fis+" WHERE M2_DATA = ?"+notDel(have), advplrt.ToString(d))
	if err != nil {
		return 0, l4Err("SM2: %w", err)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return l4Num(rowGet(rows[0], "T")), nil
}

// noRound trunca em dec casas: o xMoeda do Protheus deu 525.77 para
// 525.7777 com as casas padrão.
func noRound(x float64, dec int) float64 {
	p := math.Pow(10, float64(dec))
	y := x * p
	return math.Trunc(y+math.Copysign(1e-9+math.Abs(y)*1e-12, y)) / p
}

// --- GetMark ---

var markMu sync.Mutex
var markSeq int

// nextMark: próximo número da marca, único entre processos quando há banco
// (tabela de controle XPOLIO_SXE, chave "GETMARK").
func (v *VM) nextMark() (int, error) {
	markMu.Lock()
	defer markMu.Unlock()
	eng, ok := v.tcSQLEngine()
	if !ok {
		markSeq++
		return markSeq, nil
	}
	if err := sxeTable(eng); err != nil {
		return 0, err
	}
	for range 50 {
		rows, err := l4Query(eng, "SELECT NUM FROM XPOLIO_SXE WHERE CHAVE = 'GETMARK'")
		if err != nil {
			return 0, l4Err("GetMark: %w", err)
		}
		atual := 0
		for _, r := range rows {
			if n := int(l4Num(rowGet(r, "NUM"))); n > atual {
				atual = n
			}
		}
		prox := atual + 1
		// ponytail: dois processos no mesmo instante disputam o número e o
		// perdedor tenta o seguinte; no Postgres, dentro de Begin Transaction,
		// essa disputa invalidaria a transação do programa (raro).
		if l4Exec(eng, "INSERT INTO XPOLIO_SXE (CHAVE, NUM) VALUES ('GETMARK', ?)", strconv.Itoa(prox)) == nil {
			if atual > 0 { // só o último número importa: apaga o que este processo leu
				_ = l4Exec(eng, "DELETE FROM XPOLIO_SXE WHERE CHAVE = 'GETMARK' AND NUM = ?", strconv.Itoa(atual))
			}
			return prox, nil
		}
	}
	return 0, l4Err("GetMark: não conseguiu reservar marca")
}

const base36 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// --- FWFileReader ---

type fileReader struct {
	path  string
	size  int
	lines []string
	crlf  []bool
	pos   int
	err   string
}

func (v *VM) callFileReaderMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	fr, _ := obj.Native.(*fileReader)
	if fr == nil {
		return l4Err("FWFileReader: objeto sem estado interno")
	}
	var r advplrt.Value = advplrt.Nil
	switch method {
	case "NEW":
		fr.path = getArgString(args, 0, "")
		r = obj
	case "OPEN":
		data, err := os.ReadFile(normPath(fr.path))
		if err != nil {
			fr.err = "Erro na  abertura: " + fr.path + " - " + err.Error()
			r = advplrt.False
			break
		}
		fr.size, fr.pos, fr.lines, fr.crlf = len(data), 0, nil, nil
		s := string(data)
		for s != "" {
			i := strings.Index(s, "\r\n")
			if i < 0 {
				fr.lines, fr.crlf = append(fr.lines, s), append(fr.crlf, false)
				break
			}
			fr.lines, fr.crlf = append(fr.lines, s[:i]), append(fr.crlf, true)
			s = s[i+2:]
		}
		r = advplrt.True
	case "HASLINE":
		r = advplrt.NewBool(fr.pos < len(fr.lines))
	case "GETLINE":
		s := ""
		if fr.pos < len(fr.lines) {
			s = fr.lines[fr.pos]
			if advplrt.ToBool(getArg(args, 0)) && fr.crlf[fr.pos] {
				s += "\r\n"
			}
			fr.pos++
		}
		r = advplrt.NewString(s)
	case "GETALLLINES":
		r = strsArr(fr.lines[fr.pos:]...)
		fr.pos = len(fr.lines)
	case "GETFILESIZE":
		r = advplrt.NewNumber(float64(fr.size))
	case "CLOSE":
		fr.lines, fr.crlf, fr.pos = nil, nil, 0
	case "ERROR":
		e := advplrt.NewObject("FWFileWriterErrorLog", nil)
		e.SetProp("MESSAGE", advplrt.NewString(fr.err))
		r = e
	default:
		return l4Err("unknown method %s on FWFileReader", method)
	}
	v.push(r)
	return nil
}

// --- FWSX3Util ---

func (v *VM) callSX3UtilMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	var r advplrt.Value = advplrt.Nil
	switch method {
	case "NEW":
		r = obj
	case "GETFIELDTYPE", "GETDESCRIPTION", "GETFIELDSTRUCT":
		f, ok, err := v.sx3Campo1(getArgString(args, 0, ""))
		if err != nil {
			return err
		}
		switch {
		case method == "GETFIELDTYPE":
			r = advplrt.NewString(f.tipo)
		case method == "GETDESCRIPTION":
			r = advplrt.NewString(f.descr)
		case ok:
			r = advplrt.NewArray([]advplrt.Value{advplrt.NewString(padR(f.campo, 10)), advplrt.NewString(f.tipo),
				advplrt.NewNumber(float64(f.tam)), advplrt.NewNumber(float64(f.dec))})
		default:
			r = advplrt.NewArray(nil)
		}
	case "GETALLFIELDS", "GETLISTFIELDSSTRUCT":
		campos, err := v.sx3Campos(getArgString(args, 0, ""))
		if err != nil {
			return err
		}
		virtual := advplrt.IsNil(getArg(args, 1)) || advplrt.ToBool(getArg(args, 1))
		var out []advplrt.Value
		for _, f := range campos {
			if f.virtual && !virtual {
				continue
			}
			if method == "GETALLFIELDS" {
				out = append(out, advplrt.NewString(f.campo))
			} else {
				out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(f.campo), advplrt.NewString(f.tipo),
					advplrt.NewNumber(float64(f.tam)), advplrt.NewNumber(float64(f.dec))}))
			}
		}
		r = advplrt.NewArray(out)
	default:
		return l4Err("unknown method %s on FWSX3Util", method)
	}
	v.push(r)
	return nil
}

func (v *VM) registerLeva4Natives(n map[string]nativeFn) {
	str := advplrt.NewString

	// FWVetByDic(aVet, cAlias, [lItens]): ordena {campo, valor} pelo
	// X3_ORDEM; campo fora do SX3 (inclusive em minúscula) vai para o fim.
	n["FWVETBYDIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return getArg(args, 0), nil
		}
		campos, err := v.sx3Campos(getArgString(args, 1, ""))
		if err != nil {
			return advplrt.Nil, err
		}
		ordem := map[string]int{}
		for i, f := range campos {
			ordem[f.campo] = i
		}
		pos := func(e advplrt.Value) int {
			if row, ok := e.(*advplrt.ArrayValue); ok && len(row.Elements) > 0 {
				if i, ok := ordem[strings.TrimRight(advplrt.ToString(row.Elements[0]), " ")]; ok {
					return i
				}
			}
			return len(ordem)
		}
		sortRows := func(x *advplrt.ArrayValue) {
			sort.SliceStable(x.Elements, func(i, j int) bool { return pos(x.Elements[i]) < pos(x.Elements[j]) })
		}
		if advplrt.ToBool(getArg(args, 2)) {
			for _, e := range a.Elements {
				if row, ok := e.(*advplrt.ArrayValue); ok {
					sortRows(row)
				}
			}
		} else {
			sortRows(a)
		}
		return a, nil
	}
	aliasIn := func(args []advplrt.Value) (advplrt.Value, error) {
		ok, err := v.aliasInDic(getArgString(args, 0, ""))
		return advplrt.NewBool(ok), err
	}
	n["ALIASINDIC"] = aliasIn
	n["FWALIASINDIC"] = aliasIn
	// ChkFile(cAlias, [lExcl], [cNovoAlias]): abre o alias do dicionário sem
	// mudar a área atual; com cNovoAlias, abre com esse nome e o seleciona.
	n["CHKFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		ok, err := v.aliasInDic(alias)
		if err != nil || !ok {
			return advplrt.False, err
		}
		novo := strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "")))
		if novo == "" || novo == alias {
			return advplrt.True, nil
		}
		fis, err := v.mvcPhys(alias)
		if err != nil {
			return advplrt.False, err
		}
		s := v.dbGenStateFor()
		s.mu.Lock()
		s.physTable[novo] = fis
		s.mu.Unlock()
		if _, err := v.callNat("DBSELECTAREA", str(novo)); err != nil {
			return advplrt.False, err
		}
		return advplrt.True, nil
	}
	v.registerLeva4bNatives(n)
	v.registerLeva4cNatives(n)
	v.registerLeva7Natives(n)
	v.registerLeva8cNatives(n)
	v.registerLeva8aNatives(n)
	n["FWSX3UTIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewObject("FWSX3Util", nil), nil
	}
	// GetAdvFVal(cAlias, cCampo|aCampos, cChave, [nOrdem], [xPadrao]): valor
	// do(s) campo(s) no registro da chave; sem achar, o campo em branco (o
	// xPadrao é ignorado, como no Protheus). Alias, ordem e registro voltam.
	n["GETADVFVAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var campos []string
		lista, isArr := getArg(args, 1).(*advplrt.ArrayValue)
		if isArr {
			for _, e := range lista.Elements {
				campos = append(campos, advplrt.ToString(e))
			}
		} else {
			campos = []string{getArgString(args, 1, "")}
		}
		ordem := int(advplrt.ToFloat(getArg(args, 3)))
		if ordem <= 0 {
			ordem = 1
		}
		vals := make([]advplrt.Value, len(campos))
		err := v.inArea(getArgString(args, 0, ""), 0, func() error {
			rec := v.dbEngine.RecNo()
			ord, err := v.callNat("INDEXORD")
			if err != nil {
				return err
			}
			if _, err := v.callNat("DBSETORDER", advplrt.NewNumber(float64(ordem))); err != nil {
				return err
			}
			found, err := v.seekArea(getArgString(args, 2, ""))
			for i, c := range campos {
				if err != nil {
					break
				}
				if found {
					vals[i], err = v.evalMacroString(c)
				} else {
					vals[i], err = v.blankField(c)
				}
			}
			if _, e2 := v.callNat("DBSETORDER", ord); err == nil {
				err = e2
			}
			if _, e2 := v.callNat("DBGOTO", advplrt.NewNumber(float64(rec))); err == nil {
				err = e2
			}
			return err
		})
		if err != nil {
			return advplrt.Nil, err
		}
		if isArr {
			return advplrt.NewArray(vals), nil
		}
		return vals[0], nil
	}

	// --- usuários ---
	n["PSWORDER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := int(advplrt.ToFloat(getArg(args, 0)))
		if o > 0 {
			v.l4().pswOrder = o
		}
		return advplrt.NewNumber(float64(o)), nil
	}
	// PswSeek(cChave, [lUsuario]): ordem 1 pelo ID, 2 pelo login (sem
	// diferenciar maiúscula); lUsuario .F. busca o grupo (SYS_GRP_GROUP).
	n["PSWSEEK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		st := v.l4()
		seek := v.pswSeek
		if x := getArg(args, 1); !advplrt.IsNil(x) && !advplrt.ToBool(x) {
			seek = v.pswSeekGrupo
		}
		r, err := seek(getArgString(args, 0, ""), st.pswOrder)
		if err != nil {
			return advplrt.False, err
		}
		st.pswRow, st.pswID = r, ""
		if r != nil {
			st.pswID = strings.TrimSpace(rowGet(r, "USR_ID"))
		}
		return advplrt.NewBool(r != nil), nil
	}
	n["PSWRET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ret, err := v.pswRet()
		if err != nil {
			return advplrt.Nil, err
		}
		if i := int(advplrt.ToFloat(getArg(args, 0))); i >= 1 && i <= len(ret.Elements) {
			return advplrt.NewArray([]advplrt.Value{ret.Elements[i-1]}), nil
		}
		return ret, nil
	}
	n["USRRETNAME"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.usrCampo(args, "USR_CODIGO") }
	n["USRFULLNAME"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.usrCampo(args, "USR_NOME") }
	n["USRRETMAIL"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.usrCampo(args, "USR_EMAIL") }
	// SetModulo(cNome, cAbrev): cModulo := cAbrev; nModulo := número do módulo.
	n["SETMODULO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.dynEnv["CMODULO"] = str(getArgString(args, 1, ""))
		v.dynEnv["NMODULO"] = advplrt.NewNumber(float64(moduloNum(getArgString(args, 0, ""))))
		return advplrt.Nil, nil
	}

	// --- moeda ---
	// xMoeda(nValor, nDe, nPara, [dData], [nDec], [nTaxaDe], [nTaxaPara]):
	// valor * taxa(De) / taxa(Para); taxa zero ou sem cotação dá 0.
	n["XMOEDA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		val := advplrt.ToFloat(getArg(args, 0))
		de, para := int(advplrt.ToFloat(getArg(args, 1))), int(advplrt.ToFloat(getArg(args, 2)))
		if de <= 0 {
			de = 1
		}
		if para <= 0 {
			para = 1
		}
		if de == para {
			return advplrt.NewNumber(val), nil
		}
		data := getArg(args, 3)
		if advplrt.IsNil(data) {
			d, err := v.callNat("DATE")
			if err != nil {
				return advplrt.Nil, err
			}
			data = d
		}
		taxa := func(i, moeda int) (float64, error) {
			if x := getArg(args, i); !advplrt.IsNil(x) {
				return advplrt.ToFloat(x), nil
			}
			return v.taxaMoeda(moeda, data)
		}
		tDe, err := taxa(5, de)
		if err != nil {
			return advplrt.Nil, err
		}
		tPara, err := taxa(6, para)
		if err != nil {
			return advplrt.Nil, err
		}
		if tDe == 0 || tPara == 0 {
			return advplrt.NewNumber(0), nil
		}
		// casas padrão: as da moeda de destino (MV_CENT, MV_CENT2...), ou 2
		dec := 2
		par := "MV_CENT"
		if para > 1 {
			par += strconv.Itoa(para)
		}
		if x, ok, err := v.sx6Get(par); err == nil && ok {
			dec = int(advplrt.ToFloat(x))
		}
		if x := getArg(args, 4); !advplrt.IsNil(x) {
			dec = int(advplrt.ToFloat(x))
		}
		return advplrt.NewNumber(noRound(val*tDe/tPara, dec)), nil
	}
	n["RECMOEDA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, err := v.taxaMoeda(int(advplrt.ToFloat(getArg(args, 1))), getArg(args, 0))
		return advplrt.NewNumber(t), err
	}
	// Rastro(cProduto, [cTipo]): .F. se MV_RASTRO não é "S"; senão o
	// B1_RASTRO do produto ("L" lote, "S" sublote; cTipo exige o tipo).
	n["RASTRO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mv, ok, err := v.sx6Get("MV_RASTRO")
		if err != nil || !ok || strings.ToUpper(strings.TrimSpace(advplrt.ToString(mv))) != "S" {
			return advplrt.False, err
		}
		fis, err := v.mvcPhys("SB1")
		if err != nil {
			return advplrt.False, nil
		}
		have := v.l4Cols(fis)
		if !have["B1_RASTRO"] {
			return advplrt.False, nil
		}
		where, qa := "RTRIM(B1_COD) = ?"+notDel(have), []any{strings.TrimSpace(getArgString(args, 0, ""))}
		if have["B1_FILIAL"] {
			fil, err := v.callNat("XFILIAL", str("SB1"))
			if err != nil {
				return advplrt.False, err
			}
			c, a := sqlEqTrim("B1_FILIAL", advplrt.ToString(fil))
			where += " AND " + c
			qa = append(qa, a...)
		}
		rows, err := v.l4Rows("SELECT B1_RASTRO FROM "+fis+" WHERE "+where, qa...)
		if err != nil || len(rows) == 0 {
			return advplrt.False, err
		}
		tipo := strings.ToUpper(strings.TrimSpace(rowGet(rows[0], "B1_RASTRO")))
		if t := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, ""))); t != "" {
			return advplrt.NewBool(tipo == t), nil
		}
		return advplrt.NewBool(tipo == "L" || tipo == "S"), nil
	}

	// GetMark(): marca de 2 caracteres para campos de seleção (base 36),
	// nova a cada chamada, sem repetir entre processos.
	n["GETMARK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		k, err := v.nextMark()
		if err != nil {
			return advplrt.Nil, err
		}
		k %= 36 * 36
		return str(string([]byte{base36[k/36], base36[k%36]})), nil
	}
	// FWJsonDeserialize(cJson, @oObj): .T. e o objeto; JSON inválido, .F. e Nil.
	n["FWJSONDESERIALIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var x any
		if err := json.Unmarshal([]byte(getArgString(args, 0, "")), &x); err != nil {
			v.gravaRefArg(1, advplrt.Nil)
			return advplrt.False, nil
		}
		v.gravaRefArg(1, jsonToAdvplValue(x))
		return advplrt.True, nil
	}
	n["FWFILEREADER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWFileReader", nil)
		o.Native = &fileReader{}
		return o, nil
	}

	// --- tela: sem efeito fora da interface ---
	// FWGetDialogSize(oJanela): {topo, esq, fundo, dir} da janela principal;
	// sem interface, {0,0,0,0}. ponytail: com interface, a tela fixa do MsAdvSize.
	n["FWGETDIALOGSIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := []float64{0, 0, 0, 0}
		if v.uiProvider != nil || v.mvcUI != nil {
			d = []float64{0, 0, 668, 1366}
		}
		out := make([]advplrt.Value, 4)
		for i, x := range d {
			out[i] = advplrt.NewNumber(x)
		}
		return advplrt.NewArray(out), nil
	}
	n["CURSORWAIT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["CURSORARROW"] = n["CURSORWAIT"]
	// LjMsgRun(cMsg, cTitulo, bAcao): executa o bloco como o MsgRun.
	n["LJMSGRUN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !isBlock(getArg(args, 2)) {
			return advplrt.Nil, nil
		}
		_, err := v.callBlockSync(getArg(args, 2))
		return advplrt.Nil, err
	}
	// GetWSCError(n): erro do último WSClient. ponytail: o X-Polio não tem
	// cliente SOAP gerado (WSCLIENT), então não há erro a devolver.
	n["GETWSCERROR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if int(advplrt.ToFloat(getArg(args, 0))) == 3 {
			return advplrt.Nil, nil
		}
		return str(""), nil
	}
}
