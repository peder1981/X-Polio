package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 10, frente E3: usuário e sessão sobre SYS_USR / SYS_GRP_GROUP /
// SYS_USR_GROUPS / SM0, medidos no AppServer em job (empresa 99).

// Erros internos do Protheus em job; a descrição medida termina em quebra de
// linha (o GenCode sai na linha seguinte).
const (
	l10e3ErrScreenRes = "Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818\n"
	l10e3ErrHTTPSess  = "invalid use of httpSession in file ../../../advpl/globallst.cpp at line 357\n"
)

func (v *VM) registerLeva10e3Usr(n map[string]nativeFn) {
	str := func(s string) (advplrt.Value, error) { return advplrt.NewString(s), nil }
	vazio := func() advplrt.Value { return advplrt.NewArray([]advplrt.Value{}) }
	// seek: "N,C" obrigatório (Nil/array dão erro de parâmetro).
	seekArg := func(args []advplrt.Value, nome string) (advplrt.Value, error) {
		x := l10eDeref(args, 0)
		switch x.(type) {
		case *advplrt.StringValue, *advplrt.NumberValue:
			return x, nil
		}
		return nil, l10eFrameErr(0, nome, "N,C", x)
	}

	n["GETUSRCODE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l10eErr(l10e3ErrHTTPSess, 0)
	}
	// FWAuthAdmin/FWAuthUser: tela de login. Em job o Protheus falha; com
	// interface pede login e senha. ponytail: a senha fica em hash de
	// algoritmo desconhecido na SYS_USR (ver PswName), então nunca autentica.
	auth := func(args []advplrt.Value) (advplrt.Value, error) {
		if v.uiProvider == nil {
			return advplrt.Nil, l10eErr(l10e3ErrScreenRes, 0)
		}
		login := getArgString(args, 0, "")
		if login == "" {
			login = v.uiProvider.InputText("Usuário", "", false)
		}
		if getArg(args, 1) == nil || advplrt.IsNil(getArg(args, 1)) {
			v.uiProvider.InputText("Senha", "", true)
		}
		return advplrt.False, nil
	}
	n["FWAUTHADMIN"] = auth
	n["FWAUTHUSER"] = auth

	// FWGrpName([cGrpEmp]): nome do grupo de empresas (M0_NOME, 40 posições);
	// sem argumento, o de cEmpAnt; inexistente "".
	n["FWGRPNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		grp := v.dynStr("CEMPANT")
		if s, ok := l10e3Str(args, 0); ok {
			grp = s
		}
		grp = strings.TrimSpace(grp)
		if grp == "" {
			return str("")
		}
		rows, err := v.l6uEmpresas()
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			if strings.TrimSpace(rowGet(r, "M0_CODIGO")) == grp {
				return str(padR(rowGet(r, "M0_NOME"), 40))
			}
		}
		return str("")
	}
	n["FWLSENABLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.NumberValue); !ok {
			return advplrt.Nil, l10eFrameErr(0, "nSlot", "N", l10eDeref(args, 0))
		}
		return advplrt.False, nil // sem License Server de slots
	}
	n["GETLSKEYS"] = func(args []advplrt.Value) (advplrt.Value, error) { return vazio(), nil }
	// FWSFAllGrps([lCache]): {{nSeq, cId, cCodigo, cNome}} dos grupos ativos.
	n["FWSFALLGRPS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := l10eDeref(args, 0); !advplrt.IsNil(x) {
			if _, ok := x.(*advplrt.BoolValue); !ok {
				return advplrt.Nil, l10eFrameErr(0, "lCache", "L", x)
			}
		}
		rows, err := v.l6uGrupos()
		if err != nil {
			return advplrt.Nil, err
		}
		out := []advplrt.Value{}
		for i, r := range rows {
			out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(float64(i + 1)),
				advplrt.NewString(padR(rowGet(r, "GR__ID"), 6)), advplrt.NewString(padR(rowGet(r, "GR__CODIGO"), 28)),
				advplrt.NewString(padR(rowGet(r, "GR__NOME"), 30))}))
		}
		return advplrt.NewArray(out), nil
	}
	// FWSFGrpUsers(cGrupo): IDs dos usuários do grupo (SYS_USR_GROUPS).
	n["FWSFGRPUSERS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, err := seekArg(args, "xSeek")
		if err != nil {
			return advplrt.Nil, err
		}
		s, ok := x.(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l10e3ErrLen() // medido com número
		}
		have := v.l4Cols("SYS_USR_GROUPS")
		if !have["USR_GRUPO"] {
			return vazio(), nil
		}
		rows, err := v.l4Rows("SELECT USR_ID FROM SYS_USR_GROUPS WHERE RTRIM(USR_GRUPO) = ?"+notDel(have)+l6uOrder(have), strings.TrimSpace(s.Val))
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		var ids []string
		visto := map[string]bool{}
		for _, r := range rows {
			if id := rowGet(r, "USR_ID"); !visto[id] {
				visto[id] = true
				ids = append(ids, id)
			}
		}
		return strsArr(ids...), nil
	}
	// FWSFUsrSup(cId): superiores do usuário (SYS_USR_SUPER).
	n["FWSFUSRSUP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id, _ := l10e3Str(args, 0)
		if strings.TrimSpace(id) == "" || !v.l4Cols("SYS_USR_SUPER")["USR_SUPER"] {
			return vazio(), nil
		}
		ids, err := v.l4List("SYS_USR_SUPER", "USR_SUPER", strings.TrimSpace(id))
		if err != nil {
			return advplrt.Nil, err
		}
		return strsArr(ids...), nil
	}
	// FWUsrGrpRule(cUsrID): regra de grupo do usuário (USR_GRPRULE).
	n["FWUSRGRPRULE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eFrameErr(0, "cUsrID", "C", l10eDeref(args, 0))
		}
		r, err := v.pswSeek(id, 1)
		if err != nil || r == nil {
			return str("")
		}
		return str(strings.TrimSpace(rowGet(r, "USR_GRPRULE")))
	}
	n["PSWGETMEMO"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["PSWSERIE"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["PSWRECNO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r := v.l4().pswRow
		if r == nil {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(l4Num(rowGet(r, "R_E_C_N_O_"))), nil
	}
	// PswGoTo(nRecno): medido, não posiciona: limpa o PswSeek anterior
	// (PswID "" e PswRecno 0) e devolve Nil.
	n["PSWGOTO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !advplrt.IsNil(l10eDeref(args, 0)) {
			st := v.l4()
			st.pswRow, st.pswID = nil, ""
		}
		return advplrt.Nil, nil
	}
	// PswBlock(cId): bloqueia o usuário (USR_MSBLQL = "1"); .F. se não existe.
	n["PSWBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, err := seekArg(args, "xSeek")
		if err != nil {
			return advplrt.Nil, err
		}
		if _, ok := x.(*advplrt.StringValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", x, "upper")
		}
		r, err := v.pswSeek(advplrt.ToString(x), 1)
		if err != nil || r == nil {
			return advplrt.False, err
		}
		eng, ok := v.tcSQLEngine()
		if !ok {
			return advplrt.False, nil
		}
		if err := eng.Exec("UPDATE SYS_USR SET USR_MSBLQL = '1' WHERE RTRIM(USR_ID) = ?", strings.TrimSpace(rowGet(r, "USR_ID"))); err != nil {
			return advplrt.False, catchable(err)
		}
		return advplrt.True, nil
	}
	// PswChg(cLogin, cSenha, cNova): troca de senha. ponytail: o hash da senha
	// não é conhecido; sempre .F. (medido com usuário inexistente).
	n["PSWCHG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for i, p := range []string{"cUserLogin", "cPassword"} {
			if _, ok := l10e3Str(args, i); !ok {
				return advplrt.Nil, l10eFrameErr(i, p, "C", l10eDeref(args, i))
			}
		}
		return advplrt.False, nil
	}
	// Sessões do SmartClient/HTTP: não existem fora do AppServer.
	sessao := func(r advplrt.Value) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			if _, ok := l10e3Str(args, 0); !ok {
				return advplrt.Nil, l10e3ErrLen()
			}
			return r, nil
		}
	}
	n["PSWINFOSESSION"] = sessao(vazio())
	n["PSWISSESSION"] = sessao(advplrt.False)
	n["PSWVALIDSESSION"] = sessao(advplrt.False)
	n["PTGETSESSIONS"] = func(args []advplrt.Value) (advplrt.Value, error) { return vazio(), nil }
	n["PTKILLSESSION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := l10eDeref(args, 0); !advplrt.IsNil(x) {
			if _, ok := x.(*advplrt.StringValue); !ok {
				return advplrt.Nil, l10eArgErr(0, "C", x, "PtKillSession")
			}
		}
		return advplrt.Nil, nil
	}
	n["PTRUNINSESSION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := l10eDeref(args, 0); !advplrt.IsNil(x) {
			if _, ok := x.(*advplrt.StringValue); !ok {
				return advplrt.Nil, l10eArgErr(0, "C", x, "PtRunInSession")
			}
		}
		return vazio(), nil
	}
	// CreateSession(cId, oUserAccount, cX): só os erros de argumento foram
	// medidos; com os três válidos não há sessão HTTP para criar: .F.
	n["CREATESESSION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), "CreateSession")
		}
		if _, ok := l10eDeref(args, 1).(*advplrt.ObjectValue); !ok {
			return advplrt.Nil, l10eArgErr(1, "O", l10eDeref(args, 1), "CreateSession")
		}
		if _, ok := l10e3Str(args, 2); !ok {
			return advplrt.Nil, l10eArgErr(2, "C", l10eDeref(args, 2), "CreateSession")
		}
		return advplrt.False, nil
	}
	// Single sign-on (SYS_USR_SSIGNON): sem associação gravável medida.
	n["SSGRAVAUSER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		return advplrt.True, nil
	}
	n["SSISASSOCIATE"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["SSLISTUSER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		return vazio(), nil
	}
	n["SSREMOVUSER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.ArrayValue); !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return advplrt.True, nil
	}
	n["MPUSERACCOUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("MPUSERACCOUNT", nil)
		o.Native = &l10e3UserAcc{}
		o.SetProp("AGRPEMPRESAS", advplrt.NewArray([]advplrt.Value{}))
		o.SetProp("ASM0", advplrt.Nil)
		j, _ := v.callNat("JSONOBJECT")
		if j == nil {
			j = advplrt.Nil
		}
		o.SetProp("JFILIAIS", j)
		return o, nil
	}
}

// l10e3UserAcc: MPUserAccount como o job o mostra: sem SM0 carregado, os
// métodos que leem empresas falham com "variable is not an object" (medido).
type l10e3UserAcc struct{}

func (*l10e3UserAcc) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "ACTIVATE", "DEACTIVATE", "POLICEACTIVE":
		return advplrt.Nil, nil
	case "GETLOGINSIZE":
		return advplrt.NewNumber(150), nil
	case "GETPSWSIZE":
		return advplrt.NewNumber(25), nil
	case "AUTHENTICATION": // ponytail: hash de senha desconhecido; 0 = falhou
		return advplrt.NewNumber(0), nil
	case "GETGRPEMPRESAS", "GETEMPRESAS", "ISALLCOMPANY", "GETMODULOS", "GETRULES":
		return advplrt.Nil, l10eErr("variable is not an object ", 57)
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}
