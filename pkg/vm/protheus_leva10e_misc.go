package vm

// Leva 10 (frente E) — utilitários pequenos medidos no Protheus.

import (
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

func (v *VM) registerLeva10eMisc(n map[string]nativeFn) {
	str := advplrt.NewString

	// ExtractPath("\a\b\c.txt") = "\a\b\": até a última barra, inclusive.
	n["EXTRACTPATH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		i := strings.LastIndexAny(s, `\/`)
		return str(s[:i+1]), nil
	}
	// ChgFileExt("a.txt", ".bak") = "a.bak".
	n["CHGFILEEXT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		base := s[strings.LastIndexAny(s, `\/`)+1:]
		if i := strings.LastIndexByte(base, '.'); i >= 0 {
			s = s[:len(s)-len(base)+i]
		}
		return str(s + getArgString(args, 1, "")), nil
	}
	// LastYDate(dData): 31/12 do ano da data.
	n["LASTYDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, ok := l10eDeref(args, 0).(*advplrt.DateValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "D", l10eDeref(args, 0), "year")
		}
		return advplrt.NewDate(time.Date(d.Val.Year(), 12, 31, 0, 0, 0, 0, d.Val.Location())), nil
	}
	// FWIsNumeric("12") = .T., "1a" e "a" = .F.
	n["FWISNUMERIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		ok := s != ""
		for _, c := range []byte(s) {
			ok = ok && c >= '0' && c <= '9'
		}
		return advplrt.NewBool(ok), nil
	}
	// LetterOrNum(cChar): letra ou dígito ("a" e "1" = .T., "-" = .F.).
	n["LETTERORNUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		ok := s != ""
		for _, c := range []byte(s) {
			ok = ok && (c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z')
		}
		return advplrt.NewBool(ok), nil
	}
	// ArrayCompare(aA, aB): mesmos elementos na mesma ordem (subarrays também).
	n["ARRAYCOMPARE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(l10eIgual(l10eDeref(args, 0), l10eDeref(args, 1))), nil
	}
	// Str2Arr("a;b;;c", ";"): separa e mantém os vazios; sem separador, o
	// espaço (medido: "a b" = {"a","b"}).
	n["STR2ARR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		sep := " "
		if x := l10eDeref(args, 1); l6IsStr(x) && advplrt.ToString(x) != "" {
			sep = advplrt.ToString(x)
		}
		var out []advplrt.Value
		for _, p := range strings.Split(getArgString(args, 0, ""), sep) {
			out = append(out, str(p))
		}
		return advplrt.NewArray(out), nil
	}
	n["HELPLOG"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	// FWAllGrpCompany(): códigos de empresa do SM0, sem repetir.
	n["FWALLGRPCOMPANY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var out []advplrt.Value
		if fis := v.sm0Phys(); fis != "" {
			have := v.l4Cols(fis)
			rows, err := v.l4Rows("SELECT DISTINCT M0_CODIGO FROM " + fis + " WHERE 1 = 1" + notDel(have) + " ORDER BY M0_CODIGO")
			if err != nil {
				return advplrt.Nil, advplrt.NewError("FWAllGrpCompany: " + err.Error())
			}
			for _, r := range rows {
				out = append(out, str(strings.TrimSpace(rowGet(r, "M0_CODIGO"))))
			}
		}
		return advplrt.NewArray(out), nil
	}
}

func l10eIgual(a, b advplrt.Value) bool {
	x, ok1 := a.(*advplrt.ArrayValue)
	y, ok2 := b.(*advplrt.ArrayValue)
	if ok1 != ok2 {
		return false
	}
	if !ok1 {
		return a.Equals(b)
	}
	if len(x.Elements) != len(y.Elements) {
		return false
	}
	for i := range x.Elements {
		if !l10eIgual(advplrt.Deref(x.Elements[i]), advplrt.Deref(y.Elements[i])) {
			return false
		}
	}
	return true
}
