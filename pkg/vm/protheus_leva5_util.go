package vm

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 5 — grupo util.

// utilPath converte o caminho AdvPL para o SO, com a mesma regra das funções
// de arquivo (normPath: "\" vira "/" e a letra de unidade sai fora do Windows).
func utilPath(s string) string {
	return filepath.FromSlash(normPath(strings.TrimSpace(s)))
}

func (v *VM) registerLeva5Util(n map[string]nativeFn) {
	// FWJsonSerialize(xValor): JSON do valor; data vira "Date(<ms UTC>)".
	n["FWJSONSERIALIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var sb strings.Builder
		utilJSON(&sb, getArg(args, 0))
		return advplrt.NewString(sb.String()), nil
	}
	mk := func(args []advplrt.Value) (advplrt.Value, error) {
		d := utilPath(getArgString(args, 0, ""))
		return advplrt.NewBool(d != "" && os.MkdirAll(d, 0o755) == nil), nil
	}
	n["FWMAKEDIR"] = mk
	n["MONTADIR"] = mk
	n["FWFILEXIST"] = func(args []advplrt.Value) (advplrt.Value, error) {
		st, err := os.Stat(utilPath(getArgString(args, 0, "")))
		return advplrt.NewBool(err == nil && !st.IsDir()), nil
	}
	n["MSFCREATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("FCREATE", advplrt.NewString(utilPath(getArgString(args, 0, ""))))
	}
	// ponytail: não medido no Protheus — com interface (web) devolve 5.
	n["GETREMOTETYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.uiProvider != nil || v.mvcUI != nil {
			return advplrt.NewNumber(5), nil
		}
		return advplrt.NewNumber(-1), nil
	}
	if _, ok := n["LASTKEY"]; !ok {
		n["LASTKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
			return advplrt.NewNumber(0), nil
		}
	}
	// ponytail: não medido no Protheus — texto "X-Polio <banco> P12".
	n["GETVERSAO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) > 0 && !advplrt.IsNil(args[0]) && !advplrt.ToBool(args[0]) {
			return advplrt.NewString("12"), nil
		}
		s := "X-Polio"
		if db := strings.TrimSpace(v.dbName()); db != "" {
			s += " " + strings.ToUpper(db)
		}
		return advplrt.NewString(s + " P12"), nil
	}
	n["EXISTFUNC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("FINDFUNCTION", getArg(args, 0))
	}
	for novo, orig := range map[string]string{"APMSGINFO": "MSGINFO", "APMSGALERT": "MSGALERT", "APMSGSTOP": "MSGSTOP"} {
		orig := orig
		n[novo] = func(args []advplrt.Value) (advplrt.Value, error) {
			return v.callNat(orig, args...)
		}
	}
	// ponytail: não medido no Protheus — sem interface devolve .F. (padrão NÃO).
	n["MSGNOYES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.uiProvider == nil {
			return advplrt.False, nil
		}
		return v.callNat("MSGYESNO", args...)
	}
	// ponytail: não medido no Protheus — o X-Polio tem só a thread própria
	// (o Protheus real devolve uma linha por conexão); delega ao GetUserInfoArray.
	n["GETUSERINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("GETUSERINFOARRAY")
	}
	n["FWWRITEPROFSTRING"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ini, err := utilIni(args)
		if err != nil {
			return advplrt.Nil, err
		}
		ok, err := iniSetKey(ini, getArgString(args, 0, ""), getArgString(args, 1, ""), getArgString(args, 2, ""))
		if err != nil {
			return advplrt.Nil, l4Err("FWWriteProfString: %v", err)
		}
		return advplrt.NewBool(ok), nil
	}
	n["FWGETPROFSTRING"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ini, err := utilIni(args)
		if err != nil {
			return advplrt.Nil, err
		}
		val, err := iniGetKey(ini, getArgString(args, 0, ""), getArgString(args, 1, ""))
		if err != nil && !os.IsNotExist(err) {
			return advplrt.Nil, l4Err("FWGetProfString: %v", err)
		}
		if val == "" {
			return advplrt.NewString(getArgString(args, 2, "")), nil
		}
		return advplrt.NewString(val), nil
	}
	// DescFun(cMat, cFil): nome do funcionário (SRA).
	n["DESCFUN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		const nao = "** Nao Cadastrado **"
		fis, err := v.mvcPhys("SRA")
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		cFil, aFil := sqlEqTrim("RA_FILIAL", getArgString(args, 1, ""))
		cMat, aMat := sqlEqTrim("RA_MAT", getArgString(args, 0, ""))
		rows, err := v.l4Rows("SELECT RA_NOME FROM "+fis+" WHERE "+cFil+" AND "+cMat+notDel(v.l4Cols(fis)), append(aFil, aMat...)...)
		if err != nil {
			return advplrt.Nil, l4Err("DescFun: %v", err)
		}
		if len(rows) == 0 {
			return advplrt.NewString(nao), nil
		}
		return advplrt.NewString(strings.TrimSpace(rowGet(rows[0], "RA_NOME"))), nil
	}
	// ConvUm(cProd, nQtd1, nQtd2, nUm): conversão 1ª/2ª unidade pelo SB1.
	n["CONVUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		fis, err := v.mvcPhys("SB1")
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		cols := v.l4Cols(fis)
		q, qa := sqlEqTrim("B1_COD", getArgString(args, 0, ""))
		q = "SELECT B1_CONV, B1_TIPCONV FROM " + fis + " WHERE " + q + notDel(cols)
		if cols["B1_FILIAL"] {
			fil, err := v.callNat("FWXFILIAL", advplrt.NewString("SB1"))
			if err != nil {
				return advplrt.Nil, catchable(err)
			}
			c, a := sqlEqTrim("B1_FILIAL", advplrt.ToString(fil))
			q += " AND " + c
			qa = append(qa, a...)
		}
		rows, err := v.l4Rows(q, qa...)
		if err != nil {
			return advplrt.Nil, l4Err("ConvUm: %v", err)
		}
		if len(rows) == 0 {
			return advplrt.NewNumber(0), nil
		}
		fator, _ := strconv.ParseFloat(strings.TrimSpace(rowGet(rows[0], "B1_CONV")), 64)
		tipo := strings.ToUpper(strings.TrimSpace(rowGet(rows[0], "B1_TIPCONV")))
		q1, q2 := advplrt.ToFloat(getArg(args, 1)), advplrt.ToFloat(getArg(args, 2))
		if fator == 0 {
			return advplrt.NewNumber(0), nil
		}
		mult := tipo != "D"
		if int(advplrt.ToFloat(getArg(args, 3))) == 2 {
			if mult {
				return advplrt.NewNumber(q1 * fator), nil
			}
			return advplrt.NewNumber(q1 / fator), nil
		}
		if mult {
			return advplrt.NewNumber(q2 / fator), nil
		}
		return advplrt.NewNumber(q2 * fator), nil
	}
}

// utilIni: arquivo .ini no diretório de perfil (ADVPP_PROFILE_DIR).
// ponytail: não medido no Protheus — o Protheus grava em arquivo de perfil
// do usuário; aqui, <perfil>/ini/<nome>.
func utilIni(args []advplrt.Value) (string, error) {
	dir := os.Getenv("ADVPP_PROFILE_DIR")
	if dir == "" {
		if b, err := os.UserConfigDir(); err == nil {
			dir = filepath.Join(b, "x-polio", "profile")
		}
	}
	nome := profKeyRe.ReplaceAllString(getArgString(args, 3, "fwprofile.ini"), "_")
	d := filepath.Join(dir, "ini")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", l4Err("perfil: %v", err)
	}
	return filepath.Join(d, nome), nil
}

func utilJSON(sb *strings.Builder, val advplrt.Value) {
	switch x := val.(type) {
	case *advplrt.DateValue:
		// meia-noite UTC do dia (medido: a hora do Date() não entra)
		jsonEscalar(sb, "Date("+itoa64(l5DayNum(x.Val)*86400000)+")")
	case *advplrt.ObjectValue:
		sb.WriteByte('{')
		for i, k := range x.Keys {
			if i > 0 {
				sb.WriteByte(',')
			}
			jsonEscalar(sb, k)
			sb.WriteByte(':')
			utilJSON(sb, x.Props[k])
		}
		sb.WriteByte('}')
	case *advplrt.ArrayValue:
		sb.WriteByte('[')
		for i, e := range x.Elements {
			if i > 0 {
				sb.WriteByte(',')
			}
			utilJSON(sb, e)
		}
		sb.WriteByte(']')
	default:
		jsonTexto(sb, val)
	}
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }
