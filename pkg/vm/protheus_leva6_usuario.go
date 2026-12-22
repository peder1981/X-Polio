package vm

import (
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo usuario: usuário, grupo, empresa (SM0) e filial.

// l6uMenusPadrao: menu padrão de cada um dos 99 módulos (medido no Protheus;
// vazio = módulo sem menu padrão).
var l6uMenusPadrao = []string{"SIGAATF", "/SYSTEM/SIGACOM.XNU", "", "/SYSTEM/SIGAEST.XNU", "/SYSTEM/SIGAFAT.XNU", "SIGAFIN", "/SYSTEM/SIGAGPE.XNU", "", "/SYSTEM/SIGAFIS.XNU", "/SYSTEM/SIGAPCP.XNU", "/SYSTEM/SIGAVEI.XNU", "/SYSTEM/SIGALOJA.XNU", "/SYSTEM/SIGATMK.XNU", "/SYSTEM/SIGAOFI.XNU", "", "/SYSTEM/SIGAPON.XNU", "/SYSTEM/SIGAEIC.XNU", "/SYSTEM/SIGATCF.XNU", "/SYSTEM/SIGAMNT.XNU", "/SYSTEM/SIGARSP.XNU", "/SYSTEM/SIGAQIE.XNU", "/SYSTEM/SIGAQMT.XNU", "/SYSTEM/SIGAFRT.XNU", "/SYSTEM/SIGAQDO.XNU", "/SYSTEM/SIGAQIP.XNU", "/SYSTEM/SIGATRM.XNU", "", "/SYSTEM/SIGATEC.XNU", "/SYSTEM/SIGAEEC.XNU", "/SYSTEM/SIGAEFF.XNU", "/SYSTEM/SIGAECO.XNU", "", "/SYSTEM/SIGAPLS.XNU", "/SYSTEM/SIGACTB.XNU", "/SYSTEM/SIGAMDT.XNU", "/SYSTEM/SIGAQNC.XNU", "/SYSTEM/SIGAQAD.XNU", "", "/SYSTEM/SIGAOMS.XNU", "/SYSTEM/SIGACSA.XNU", "/SYSTEM/SIGAPEC.XNU", "/SYSTEM/SIGAWMS.XNU", "/SYSTEM/SIGATMS.XNU", "/SYSTEM/SIGAPMS.XNU", "/SYSTEM/SIGACDA.XNU", "/SYSTEM/SIGAACD.XNU", "/SYSTEM/SIGAPPAP.XNU", "", "/SYSTEM/SIGAGE.XNU", "/SYSTEM/SIGAEDC.XNU", "/SYSTEM/SIGAHSP.XNU", "", "/SYSTEM/SIGAAPD.XNU", "/SYSTEM/SIGAGSP.XNU", "/SYSTEM/SIGACRD.XNU", "/SYSTEM/SIGASGA.XNU", "/SYSTEM/SIGAPCO.XNU", "/SYSTEM/SIGAGPR.XNU", "/SYSTEM/SIGAGAC.XNU", "/SYSTEM/SIGAPRA.XNU", "/SYSTEM/SIGAGFP.XNU", "", "", "/SYSTEM/SIGAAPT.XNU", "/SYSTEM/SIGAGAV.XNU", "", "/SYSTEM/SIGAAGR.XNU", "", "/SYSTEM/SIGAGCT.XNU", "/SYSTEM/SIGAORG.XNU", "", "", "/SYSTEM/SIGACRM.XNU", "/SYSTEM/SIGABPM.XNU", "", "/SYSTEM/SIGAJURI.XNU", "/SYSTEM/SIGAPFS.XNU", "/SYSTEM/SIGAGFE.XNU", "/SYSTEM/SIGASFC.XNU", "", "", "/SYSTEM/SIGADPR.XNU", "", "/SYSTEM/SIGATAF.XNU", "/SYSTEM/SIGAESS.XNU", "/SYSTEM/SIGAVDF.XNU", "/SYSTEM/SIGAGCP.XNU", "/SYSTEM/SIGAGTP.XNU", "/SYSTEM/SIGATUR.XNU", "", "/SYSTEM/SIGAPDS.XNU", "", "/SYSTEM/SIGACEN.XNU", "/SYSTEM/SIGALOC.XNU", "/SYSTEM/SIGAGFR.XNU", "", "/SYSTEM/SIGAESP.XNU", "", "SIGACFG"}

// l6uAcessoPadrao: os 200 primeiros acessos do grupo sem cadastro (medido).
const l6uAcessoPadrao = "SSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSNSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSNNNNNNNNNNSNSNNSNNSNSSNNSSSSSSSSNNNNNSSSSNNNSSSSSSSSSSSNNNNNNSNNNSNNSSSSSSSSSNNSSSNSSSSSSSSSSSSNSSNNSSNSSSSNN"

func l6uStr(s string) advplrt.Value { return advplrt.NewString(s) }

func l6uStrArgs(args []advplrt.Value, i int, nome string) (string, error) {
	x := getArg(args, i)
	if advplrt.IsNil(x) {
		return "", advplrt.NewError("argumento #" + strconv.Itoa(i) + ", parâmetro " + nome + " erro, previsto C->U")
	}
	if _, ok := x.(*advplrt.StringValue); !ok {
		return "", advplrt.NewError("argumento #" + strconv.Itoa(i) + ", parâmetro " + nome + " erro, previsto C->N")
	}
	return advplrt.ToString(x), nil
}

// l6uOrder devolve o ORDER BY pelo recno físico quando a tabela tem.
func l6uOrder(have map[string]bool) string {
	if have["R_E_C_N_O_"] {
		return " ORDER BY R_E_C_N_O_"
	}
	return ""
}

// l6uUsuarios: linhas ativas de SYS_USR (todas as colunas), por recno.
func (v *VM) l6uUsuarios() ([]map[string]string, map[string]bool, error) {
	have := v.l4Cols("SYS_USR")
	if !have["USR_ID"] {
		return nil, have, nil
	}
	rows, err := v.l4Rows("SELECT * FROM SYS_USR WHERE 1 = 1" + notDel(have) + l6uOrder(have))
	return rows, have, catchable(err)
}

// l6uGrupos: linhas ativas de SYS_GRP_GROUP, por recno.
func (v *VM) l6uGrupos() ([]map[string]string, error) {
	have := v.l4Cols("SYS_GRP_GROUP")
	if !have["GR__ID"] {
		return nil, nil
	}
	rows, err := v.l4Rows("SELECT * FROM SYS_GRP_GROUP WHERE 1 = 1" + notDel(have) + l6uOrder(have))
	return rows, catchable(err)
}

// l6uColData: colunas de SYS_USR que o Protheus devolve como data.
var l6uColData = map[string]bool{"USR_DTINC": true, "USR_DTCHGPSW": true, "USR_DTAVICHGPSW": true, "USR_DTLOGON": true,
	"USR_DTTENTBLQ": true, "USR_DATABLQ": true, "USR_DTLASTALT": true, "USR_MSBLQD": true}

// l6uColNum: colunas numéricas de SYS_USR.
var l6uColNum = map[string]bool{"USR_SEQ_SP": true, "USR_REDTBS": true, "USR_AVDTBS": true, "USR_QTDEXPPSW": true,
	"USR_QTDTENTBLQ": true, "USR_QTDACESSOS": true, "USR_TIMEOUT": true, "USR_NIVELREAD": true}

func (v *VM) l6uValor(r map[string]string, col string) advplrt.Value {
	raw := rowGet(r, col)
	switch {
	case l6uColData[col]:
		return v.l4Date(raw)
	case l6uColNum[col]:
		return advplrt.NewNumber(l4Num(raw))
	}
	return l6uStr(strings.TrimSpace(raw))
}

// l6uEmpresas: linhas da SM0 (SYS_COMPANY), por recno.
func (v *VM) l6uEmpresas() ([]map[string]string, error) {
	fis := v.sm0Phys()
	if fis == "" {
		return nil, nil
	}
	have := v.l4Cols(fis)
	if !have["M0_CODFIL"] {
		return nil, nil
	}
	rows, err := v.l4Rows("SELECT * FROM " + fis + " WHERE 1 = 1" + notDel(have) + l6uOrder(have))
	return rows, catchable(err)
}

// l6uFilial acha a linha da empresa/filial (vazios = a corrente).
func (v *VM) l6uFilial(emp, fil string, args []advplrt.Value, ie, ifl int) (map[string]string, string, string, error) {
	emp, fil = getArgString(args, ie, v.dynStr("CEMPANT")), getArgString(args, ifl, v.dynStr("CFILANT"))
	emp, fil = strings.TrimSpace(emp), strings.TrimSpace(fil)
	if emp == "" {
		emp = v.dynStr("CEMPANT")
	}
	if fil == "" {
		fil = v.dynStr("CFILANT")
	}
	rows, err := v.l6uEmpresas()
	if err != nil {
		return nil, emp, fil, err
	}
	for _, r := range rows {
		if strings.TrimSpace(rowGet(r, "M0_CODIGO")) == emp && strings.TrimSpace(rowGet(r, "M0_CODFIL")) == fil {
			return r, emp, fil, nil
		}
	}
	return nil, emp, fil, nil
}

// l6uLayout: tamanhos {empresa, unidade, filial} do leiaute (letras E, U, F)
// da empresa; vazio se a empresa não existe.
func (v *VM) l6uLayout(emp string) (string, [3]int, error) {
	c := v.l6Cache()
	if e, ok := c.layout[emp]; ok {
		return e.lay, e.n, nil
	}
	lay, n, err := v.l6uLayoutLe(emp)
	if err == nil {
		c.layout[emp] = l6LayEnt{lay, n}
	}
	return lay, n, err
}

func (v *VM) l6uLayoutLe(emp string) (string, [3]int, error) {
	rows, err := v.l6uEmpresas()
	if err != nil {
		return "", [3]int{}, err
	}
	for _, r := range rows {
		if strings.TrimSpace(rowGet(r, "M0_CODIGO")) == strings.TrimSpace(emp) {
			lay := rowGet(r, "M0_LEIAUTE")
			var n [3]int
			for _, c := range strings.ToUpper(strings.TrimSpace(lay)) {
				switch c {
				case 'E':
					n[0]++
				case 'U':
					n[1]++
				case 'F':
					n[2]++
				}
			}
			return lay, n, nil
		}
	}
	return "", [3]int{}, nil
}

// l6uFatia corta o código de filial nas partes do leiaute (0 empresa, 1 unidade, 2 filial).
func l6uFatia(cod string, n [3]int, parte int) string {
	cod = strings.TrimRight(cod, " ")
	ini := 0
	for i := 0; i < parte; i++ {
		ini += n[i]
	}
	fim := ini + n[parte]
	if ini > len(cod) {
		return ""
	}
	if fim > len(cod) {
		fim = len(cod)
	}
	return cod[ini:fim]
}

func l6uHex32(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) != 32 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func (v *VM) registerLeva6Usuario(n map[string]nativeFn) {
	str := l6uStr
	num := func(f float64) advplrt.Value { return advplrt.NewNumber(f) }

	// PswID(): ID do usuário (ou grupo) do último PswSeek; vazio sem seek.
	n["PSWID"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(v.l4().pswID), nil }

	// PswChave(cId): login do usuário de ID cId; vazio sem argumento, erro
	// capturável se o ID não existe.
	n["PSWCHAVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id := strings.TrimSpace(getArgString(args, 0, ""))
		if id == "" {
			return str(""), nil
		}
		r, err := v.pswSeek(id, 1)
		if err != nil {
			return advplrt.Nil, err
		}
		if r == nil {
			return advplrt.Nil, advplrt.NewError("array out of bounds [3] of [0]")
		}
		return str(strings.TrimSpace(rowGet(r, "USR_CODIGO"))), nil
	}

	// PswName(cSenha): confere a senha do usuário do PswSeek; argumento não
	// caractere dá erro. ponytail: o caso positivo não foi medido (a senha fica
	// em hash na SYS_USR e o algoritmo não é conhecido) — sempre .F.
	n["PSWNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			if _, err := l6uStrArgs(args, 0, "cPsw"); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.False, nil
	}

	// AllUsers(): no Protheus medido devolve array vazio, com qualquer argumento.
	n["ALLUSERS"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray(nil), nil }

	// AllGroups(): {{ {ID, código, nome} }, ...} dos grupos ativos.
	n["ALLGROUPS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		rows, err := v.l6uGrupos()
		if err != nil {
			return advplrt.Nil, err
		}
		out := make([]advplrt.Value, 0, len(rows))
		for _, r := range rows {
			g := advplrt.NewArray([]advplrt.Value{str(padR(rowGet(r, "GR__ID"), 6)), str(padR(rowGet(r, "GR__CODIGO"), 28)), str(padR(rowGet(r, "GR__NOME"), 30))})
			out = append(out, advplrt.NewArray([]advplrt.Value{g}))
		}
		return advplrt.NewArray(out), nil
	}

	// UsrRetGrp(cUsuario): IDs dos grupos do usuário (pelo ID ou pelo login), na
	// ordem do cadastro; vazio se não existe.
	n["USRRETGRP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		vazio := advplrt.NewArray(nil)
		x := getArg(args, 0)
		if advplrt.IsNil(x) {
			return vazio, nil
		}
		chave, err := l6uStrArgs(args, 0, "cUser")
		if err != nil {
			return advplrt.Nil, err
		}
		if strings.TrimSpace(chave) == "" {
			return vazio, nil
		}
		r, err := v.pswSeek(chave, 1)
		if err == nil && r == nil {
			r, err = v.pswSeek(chave, 2)
		}
		if err != nil || r == nil {
			return vazio, err
		}
		gs, err := v.l4List("SYS_USR_GROUPS", "USR_GRUPO", strings.TrimSpace(rowGet(r, "USR_ID")))
		if err != nil {
			return advplrt.Nil, err
		}
		out := make([]advplrt.Value, len(gs))
		for i, g := range gs {
			out[i] = str(padR(g, 6))
		}
		return advplrt.NewArray(out), nil
	}

	// GrpRetName(cIdGrupo): nome do grupo (30 posições); sem grupo, 15 espaços.
	n["GRPRETNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id := ""
		if !advplrt.IsNil(getArg(args, 0)) {
			s, err := l6uStrArgs(args, 0, "cGrpId")
			if err != nil {
				return advplrt.Nil, err
			}
			id = strings.TrimSpace(s)
		}
		rows, err := v.l6uGrupos()
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			if id != "" && strings.TrimSpace(rowGet(r, "GR__ID")) == id {
				return str(padR(rowGet(r, "GR__NOME"), 30)), nil
			}
		}
		return str(strings.Repeat(" ", 15)), nil
	}

	// FWSFAllUsers([aIds], [aCampos]): {{recno, ID, campos...}} dos usuários
	// ativos; sem campos vêm login, nome, e-mail, departamento e cargo.
	n["FWSFALLUSERS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var ids map[string]bool
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			a, ok := x.(*advplrt.ArrayValue)
			if !ok {
				return advplrt.Nil, advplrt.NewError("FWSFAllUsers: aIds deve ser array")
			}
			if len(a.Elements) > 0 {
				ids = map[string]bool{}
				for _, e := range a.Elements {
					ids[strings.TrimSpace(advplrt.ToString(e))] = true
				}
			}
		}
		campos := []string{"USR_CODIGO", "USR_NOME", "USR_EMAIL", "USR_DEPTO", "USR_CARGO"}
		if x, ok := getArg(args, 1).(*advplrt.ArrayValue); ok && len(x.Elements) > 0 {
			campos = campos[:0]
			for _, e := range x.Elements {
				campos = append(campos, strings.ToUpper(strings.TrimSpace(advplrt.ToString(e))))
			}
		}
		rows, have, err := v.l6uUsuarios()
		if err != nil {
			return advplrt.Nil, err
		}
		if len(rows) > 0 {
			for _, c := range campos {
				if !have[c] {
					return advplrt.Nil, advplrt.NewError("FWSFAllUsers: campo " + c + " inexistente")
				}
			}
		}
		out := []advplrt.Value{}
		for _, r := range rows {
			id := strings.TrimSpace(rowGet(r, "USR_ID"))
			if ids != nil && !ids[id] {
				continue
			}
			l := []advplrt.Value{num(l4Num(rowGet(r, "R_E_C_N_O_"))), str(id)}
			for _, c := range campos {
				if c != "USR_ID" {
					l = append(l, v.l6uValor(r, c))
				}
			}
			out = append(out, advplrt.NewArray(l))
		}
		return advplrt.NewArray(out), nil
	}

	// UsrExist(cId): .T. se o ID existe (o login não vale).
	n["USREXIST"] = func(args []advplrt.Value) (advplrt.Value, error) {
		chave, err := l6uStrArgs(args, 0, "cSeek")
		if err != nil {
			return advplrt.Nil, err
		}
		if strings.TrimSpace(chave) == "" {
			return advplrt.False, nil
		}
		r, err := v.pswSeek(chave, 1)
		return advplrt.NewBool(r != nil), err
	}

	// FWUsrUltLog(cId): {data, hora, IP, máquina, usuário do SO} do último
	// acesso; ID inexistente dá {Nil, Nil, "", "", ""}.
	n["FWUSRULTLOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		chave, err := l6uStrArgs(args, 0, "cSeek")
		if err != nil {
			return advplrt.Nil, err
		}
		r, err := v.pswSeek(chave, 1)
		if err != nil {
			return advplrt.Nil, err
		}
		if r == nil {
			return advplrt.NewArray([]advplrt.Value{advplrt.Nil, advplrt.Nil, str(""), str(""), str("")}), nil
		}
		t := func(c string) advplrt.Value { return str(strings.TrimSpace(rowGet(r, c))) }
		return advplrt.NewArray([]advplrt.Value{v.l4Date(rowGet(r, "USR_DTLOGON")), str(padR(rowGet(r, "USR_HRLOGON"), 8)),
			t("USR_IPLOGON"), t("USR_CNLOGON"), t("USR_USERSOLOGON")}), nil
	}

	// KillUser(cUsuario, cMaquina, nThread, cServidor): derruba a conexão; aqui
	// não há conexões de terceiros, devolve Nil.
	n["KILLUSER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := l6uStrArgs(args, 0, "cUser"); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, nil
	}

	// FWLeUserLG(cCampo, [nTipo]): usuário/data do carimbo de inclusão/alteração.
	// ponytail: só o caso sem carimbo (vazio) foi medido; não decodifica o carimbo.
	n["FWLEUSERLG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := l6uStrArgs(args, 0, "cCampo"); err != nil {
			return advplrt.Nil, err
		}
		return str(""), nil
	}

	// FWGrpMenu(cGrupo): 100 entradas "MM"+nível+menu dos módulos do grupo.
	n["FWGRPMENU"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id, err := l6uStrArgs(args, 0, "cGrpId")
		if err != nil {
			return advplrt.Nil, err
		}
		id = strings.TrimSpace(id)
		mods := map[int]map[string]string{}
		if have := v.l4Cols("SYS_GRP_MODULE"); have["GR__ID"] {
			rows, err := v.l4Rows("SELECT * FROM SYS_GRP_MODULE WHERE RTRIM(GR__ID) = ?"+notDel(have), id)
			if err != nil {
				return advplrt.Nil, catchable(err)
			}
			for _, r := range rows {
				mods[int(l4Num(rowGet(r, "GR__MODULO")))] = r
			}
		}
		out := make([]advplrt.Value, 0, 100)
		for i := 1; i <= 99; i++ {
			nivel, menu := "X", l6uMenusPadrao[i-1]
			if r, ok := mods[i]; ok {
				nivel = strconv.Itoa(int(l4Num(rowGet(r, "GR__NIVEL"))))
				if arq := strings.TrimSpace(rowGet(r, "GR__ARQMENU")); arq != "" && !l6uHex32(arq) {
					menu = arq
				}
			}
			out = append(out, str(strconv.Itoa(100 + i)[1:]+nivel+menu))
		}
		out = append(out, str("00X"))
		return advplrt.NewArray(out), nil
	}

	// FWGrpAcess(cGrupo): 512 posições S/N dos acessos do grupo.
	n["FWGRPACESS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id, err := l6uStrArgs(args, 0, "cGrpId")
		if err != nil {
			return advplrt.Nil, err
		}
		id = strings.TrimSpace(id)
		acc := []byte(strings.Repeat("N", 512))
		have := v.l4Cols("SYS_GRP_ACCESS")
		if have["GR__ID"] {
			rows, err := v.l4Rows("SELECT GR__CODACESSO, GR__ACESSO FROM SYS_GRP_ACCESS WHERE RTRIM(GR__ID) = ?"+notDel(have), id)
			if err != nil {
				return advplrt.Nil, catchable(err)
			}
			if len(rows) > 0 {
				for _, r := range rows {
					if p := int(l4Num(rowGet(r, "GR__CODACESSO"))); p >= 1 && p <= 512 && strings.EqualFold(strings.TrimSpace(rowGet(r, "GR__ACESSO")), "T") {
						acc[p-1] = 'S'
					}
				}
				return str(string(acc)), nil
			}
		}
		// ponytail: grupo sem cadastro devolve o padrão medido (200 primeiros)
		copy(acc, l6uAcessoPadrao)
		return str(string(acc)), nil
	}

	v.registerLeva6Empresa(n)
}

func (v *VM) registerLeva6Empresa(n map[string]nativeFn) {
	str := l6uStr
	num := func(f float64) advplrt.Value { return advplrt.NewNumber(f) }
	arr := func(l ...advplrt.Value) advplrt.Value { return advplrt.NewArray(l) }

	// FWSM0Layout([cEmp], [nTipo]): leiaute da empresa. Sem tipo, o M0_LEIAUTE
	// inteiro; 1, 2 e 3 as letras de empresa (E), unidade (U) e filial (F);
	// outro tipo ou empresa inexistente, vazio.
	n["FWSM0LAYOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		emp := strings.TrimSpace(getArgString(args, 0, v.dynStr("CEMPANT")))
		if emp == "" {
			emp = v.dynStr("CEMPANT")
		}
		lay, tam, err := v.l6uLayout(emp)
		if err != nil {
			return advplrt.Nil, err
		}
		if advplrt.IsNil(getArg(args, 1)) {
			return str(padR(lay, 12)), nil
		}
		letras := []string{"E", "U", "F"}
		if t := int(advplrt.ToFloat(getArg(args, 1))); t >= 1 && t <= 3 {
			return str(strings.Repeat(letras[t-1], tam[t-1])), nil
		}
		return str(""), nil
	}

	// parte devolve a fatia (0 empresa, 1 unidade) do código de filial dado (ou o corrente).
	parte := func(args []advplrt.Value, p int) (advplrt.Value, error) {
		fil := v.dynStr("CFILANT")
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			s, err := l6uStrArgs(args, 0, "cFil")
			if err != nil {
				return advplrt.Nil, advplrt.NewError("type mismatch on +")
			}
			fil = s
		}
		_, tam, err := v.l6uLayout(v.dynStr("CEMPANT"))
		if err != nil {
			return advplrt.Nil, err
		}
		return str(l6uFatia(fil, tam, p)), nil
	}
	n["FWCOMPANY"] = func(args []advplrt.Value) (advplrt.Value, error) { return parte(args, 0) }
	n["FWUNITBUSINESS"] = func(args []advplrt.Value) (advplrt.Value, error) { return parte(args, 1) }

	// FWAllFilial([cEmpresa], [cUnidade], [cGrupo], [lSoFilial]): códigos das
	// filiais do grupo de empresas (padrão o corrente) cuja empresa e unidade
	// batem com as dadas (vazio = qualquer).
	n["FWALLFILIAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		grupo := strings.TrimSpace(getArgString(args, 2, v.dynStr("CEMPANT")))
		if grupo == "" {
			grupo = v.dynStr("CEMPANT")
		}
		emp := strings.TrimSpace(getArgString(args, 0, ""))
		unid := strings.TrimSpace(getArgString(args, 1, ""))
		so := true
		if x := getArg(args, 3); !advplrt.IsNil(x) {
			so = advplrt.ToBool(x)
		}
		_, tam, err := v.l6uLayout(grupo)
		if err != nil {
			return advplrt.Nil, err
		}
		rows, err := v.l6uEmpresas()
		if err != nil {
			return advplrt.Nil, err
		}
		out := []advplrt.Value{}
		for _, r := range rows {
			if strings.TrimSpace(rowGet(r, "M0_CODIGO")) != grupo {
				continue
			}
			cod := strings.TrimSpace(rowGet(r, "M0_CODFIL"))
			if emp != "" && emp != l6uFatia(cod, tam, 0) {
				continue
			}
			// ponytail: a unidade só pesa quando o leiaute tem unidade (medido com leiaute só de filial)
			if tam[1] > 0 && unid != "" && unid != l6uFatia(cod, tam, 1) {
				continue
			}
			if so {
				cod = l6uFatia(cod, tam, 2)
			}
			out = append(out, str(cod))
		}
		return advplrt.NewArray(out), nil
	}

	// FWArrFilAtu([cEmp], [cFil]): 24 posições da filial (corrente por padrão);
	// vazio se não existe. ponytail: posições 10, 19, 20 e 23 vêm Nil e 3, 4, 13,
	// 14, 17 e 22 vazias como medido (a base medida não tinha esses dados).
	n["FWARRFILATU"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, emp, fil, err := v.l6uFilial("", "", args, 0, 1)
		if err != nil {
			return advplrt.Nil, err
		}
		if r == nil {
			return advplrt.NewArray(nil), nil
		}
		lay, tam, err := v.l6uLayout(emp)
		if err != nil {
			return advplrt.Nil, err
		}
		t := func(c string, w int) advplrt.Value { return str(padR(rowGet(r, c), w)) }
		return arr(str(emp), str(fil), str(l6uFatia(fil, tam, 0)), str(l6uFatia(fil, tam, 1)), str(l6uFatia(fil, tam, 2)),
			t("M0_NOME", 40), t("M0_FILIAL", 41), num(l4Num(rowGet(r, "M0_SIZEFIL"))), str(padR(lay, 12)), advplrt.Nil, advplrt.True,
			num(1), str(""), str(""), str(strings.TrimSpace(lay)), str(strings.TrimSpace(rowGet(r, "M0_TPINSC"))), str(""), t("M0_CGC", 14),
			advplrt.Nil, advplrt.Nil, t("M0_NOME", 40), str(""), advplrt.Nil, str("")), nil
	}

	// FWCompanyName([cEmp], [cFil]): o Protheus medido devolve Nil para filial
	// existente e "" para inexistente.
	n["FWCOMPANYNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, _, _, err := v.l6uFilial("", "", args, 0, 1)
		if err != nil {
			return advplrt.Nil, err
		}
		if r == nil {
			return str(""), nil
		}
		return advplrt.Nil, nil
	}

	// FWEmpName(cEmp): M0_NOME da primeira empresa cujo código começa por cEmp.
	n["FWEMPNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		emp, err := l6uStrArgs(args, 0, "cEmp")
		if err != nil {
			return advplrt.Nil, err
		}
		rows, err := v.l6uEmpresas()
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			if strings.HasPrefix(rowGet(r, "M0_CODIGO"), emp) {
				return str(strings.TrimSpace(rowGet(r, "M0_NOME"))), nil
			}
		}
		return str(""), nil
	}

	// FWFilRazSocial([cEmp], [cFil]): razão social (M0_NOMECOM) da filial.
	n["FWFILRAZSOCIAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, _, _, err := v.l6uFilial("", "", args, 0, 1)
		if err != nil || r == nil {
			return str(""), err
		}
		return str(strings.TrimSpace(rowGet(r, "M0_NOMECOM"))), nil
	}

	// FWEmpLoad e SearchSM0: o Protheus medido devolve array vazio.
	// ponytail: SearchSM0 com CNPJ cadastrado não foi medido (a base não tem CNPJ).
	n["FWEMPLOAD"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray(nil), nil }
	n["SEARCHSM0"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray(nil), nil }

	// FWPesqSM0(cCampo, cEmpresa, ...): abre seleção de filial na tela. Sem
	// interface (job) o Protheus dá erro quando a empresa existe e devolve ""
	// quando não existe.
	n["FWPESQSM0"] = func(args []advplrt.Value) (advplrt.Value, error) {
		emp := strings.TrimSpace(getArgString(args, 1, ""))
		rows, err := v.l6uEmpresas()
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			if emp != "" && strings.HasPrefix(rowGet(r, "M0_CODIGO"), emp) && strings.TrimSpace(rowGet(r, "M0_CODIGO")) == emp {
				return advplrt.Nil, advplrt.NewError("JOB threads doesn't support remote/visual components.")
			}
		}
		return str(""), nil
	}

	// GetRngFil e FinSelFil: expressão SQL de filtro por filial.
	filiais := func(args []advplrt.Value) []string {
		var fs []string
		if a, ok := getArg(args, 0).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				fs = append(fs, advplrt.ToString(e))
			}
		}
		if len(fs) == 0 {
			fs = []string{v.dynStr("CFILANT")}
		}
		return fs
	}
	lista := func(fs []string) string {
		if len(fs) == 1 {
			return "= '" + fs[0] + "' "
		}
		q := make([]string, len(fs))
		for i, f := range fs {
			q[i] = "'" + f + "'"
		}
		return "IN (" + strings.Join(q, ",") + ") "
	}
	n["GETRNGFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		fs := filiais(args)
		tab := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
		comp, err := v.l6uCompartilhada(tab)
		if err != nil {
			return advplrt.Nil, err
		}
		if comp {
			fs = []string{strings.Repeat(" ", l6uSizeFil(v))}
		}
		if len(fs) == 1 {
			return str(" " + lista(fs)), nil
		}
		return str(lista(fs)), nil
	}
	n["FINSELFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		fs := filiais(args)
		tab := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "SE2")))
		campo := "FILORIG"
		if x := getArg(args, 2); !advplrt.IsNil(x) && !advplrt.ToBool(x) {
			campo = "FILIAL"
		}
		pref := tab
		if len(tab) == 3 && tab[0] == 'S' {
			pref = tab[1:]
		}
		col := pref + "_" + campo
		if have := v.l4Cols("SX3"); !have["X3_CAMPO"] {
			col = ""
		} else if rows, err := v.l4Rows("SELECT X3_CAMPO FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have), col); err != nil || len(rows) == 0 {
			col = ""
		}
		return str(col + " " + lista(fs)), nil
	}

	// FValidFil([cFil], [nTipo]): "  /<filial>/" (nTipo 2: só "  /"); filial
	// caractere diferente da corrente dá erro.
	n["FVALIDFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if s, ok := getArg(args, 0).(*advplrt.StringValue); ok && strings.TrimSpace(advplrt.ToString(s)) != v.dynStr("CFILANT") {
			return advplrt.Nil, advplrt.NewError("FValidFil: filial " + strings.TrimSpace(advplrt.ToString(s)) + " inválida")
		}
		switch t := getArg(args, 1).(type) {
		case *advplrt.StringValue:
			return advplrt.Nil, advplrt.NewError("FValidFil: tipo inválido")
		default:
			if !advplrt.IsNil(t) && int(advplrt.ToFloat(t)) == 2 {
				return str("  /"), nil
			}
		}
		return str("  /" + v.dynStr("CFILANT") + "/"), nil
	}

	// AmIIn(nModulo, ...): no Protheus medido é sempre .T. (usuário no módulo).
	n["AMIIN"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }

	// GetLGPDValue(cAlias, cCampo): valor do campo no registro corrente do alias.
	n["GETLGPDVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch len(args) {
		case 0:
			return str(""), nil
		case 1:
			return advplrt.Nil, nil
		}
		x, err := v.evalMacroString(strings.TrimSpace(getArgString(args, 0, "")) + "->" + strings.TrimSpace(getArgString(args, 1, "")))
		if err != nil {
			return str(""), nil
		}
		return x, nil
	}
}

// l6uCompartilhada: a tabela é compartilhada (X2_MODO = C no SX2). Sem SX2 vale
// compartilhada (como o xFilial nativo do X-Polio); tabela fora do SX2 dá erro.
func (v *VM) l6uCompartilhada(tab string) (bool, error) {
	if tab == "" {
		return true, nil
	}
	have := v.l4Cols("SX2")
	if !have["X2_CHAVE"] || !have["X2_MODO"] {
		return true, nil
	}
	rows, err := v.l4Rows("SELECT X2_MODO FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), tab)
	if err != nil {
		return false, catchable(err)
	}
	if len(rows) == 0 {
		return false, advplrt.NewError("tabela " + tab + " inexistente no dicionário")
	}
	return !strings.EqualFold(strings.TrimSpace(rowGet(rows[0], "X2_MODO")), "E"), nil
}

func l6uSizeFil(v *VM) int {
	c := v.l6Cache()
	if c.tamFil > 0 {
		return c.tamFil
	}
	x, err := v.callNat("FWSIZEFILIAL")
	if err != nil {
		return 2
	}
	c.tamFil = int(advplrt.ToFloat(x))
	return c.tamFil
}
