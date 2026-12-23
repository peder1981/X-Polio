package vm

import (
	"os"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// FWSX1Util:ExistPergunte(cPergunte) -> .T. quando o grupo existe no SX1.
// ponytail: não documentado no TDN local; semântica pelo nome e pelo uso
// (If FWSX1Util():ExistPergunte(cPerg)).
func (v *VM) l8dExistPergunte(args []advplrt.Value) (advplrt.Value, error) {
	g := strings.TrimSpace(getArgString(args, 0, ""))
	have := v.l4Cols("SX1")
	if g == "" || !have["X1_GRUPO"] {
		return advplrt.False, nil
	}
	rows, err := v.l4Rows("SELECT X1_GRUPO FROM SX1 WHERE RTRIM(X1_GRUPO) = ?"+notDel(have), g)
	if err != nil {
		return advplrt.Nil, catchable(l4Err("FWSX1Util: %w", err))
	}
	return advplrt.NewBool(len(rows) > 0), nil
}

// FWSM0Util:setSM0PositionBycFilAnt(): posiciona o SM0 no registro de
// cEmpAnt/cFilAnt, sem trocar a área corrente. Devolve se achou.
// ponytail: não documentado no TDN local; retorno lógico não medido.
func (v *VM) l8dSM0PosFilAnt() error {
	fis := v.sm0Phys()
	have := v.l4Cols(fis)
	if fis == "" || !have["R_E_C_N_O_"] {
		v.push(advplrt.False)
		return nil
	}
	rows, err := v.l4Rows("SELECT R_E_C_N_O_ FROM "+fis+" WHERE RTRIM(M0_CODIGO) = ? AND RTRIM(M0_CODFIL) = ?"+notDel(have),
		strings.TrimSpace(v.dynStr("CEMPANT")), strings.TrimSpace(v.dynStr("CFILANT")))
	if err != nil {
		return catchable(l4Err("FWSM0Util: %w", err))
	}
	if len(rows) == 0 {
		v.push(advplrt.False)
		return nil
	}
	ant, _ := v.callNat("ALIAS")
	_, err = v.callNat("DBSELECTAREA", advplrt.NewString("SM0"))
	if err == nil {
		_, err = v.callNat("DBGOTO", advplrt.NewNumber(l4Num(rowGet(rows[0], "R_E_C_N_O_"))))
	}
	if a := strings.TrimSpace(advplrt.ToString(ant)); a != "" {
		_, _ = v.callNat("DBSELECTAREA", advplrt.NewString(a))
	}
	if err != nil {
		return err
	}
	v.push(advplrt.True)
	return nil
}

// l8dXML: métodos do TXMLManager que faltavam (documentação da classe):
// Save2File, ResetErrors, XPathAddAttArray, XPathAddNs e XPathDelAllAtt.
func (m *l6xState) l8dXML(obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	sArg := func(i int) string { return getArgString(args, i, "") }
	switch method {
	case "SAVE2FILE":
		if m.doc == nil || sArg(0) == "" {
			return advplrt.False, nil
		}
		var sb strings.Builder
		sb.WriteString("<?xml version=\"1.0\"?>\n")
		m.doc.elems()[0].write(&sb)
		sb.WriteString("\n")
		return advplrt.NewBool(os.WriteFile(sArg(0), []byte(sb.String()), 0o644) == nil), nil
	case "READ": // Read(cXml, [cURL], [cEncoding], [nOptions]) -> lRet
		return m.NativeCallMethod(nil, obj, "PARSE", args)
	case "READFILE":
		return m.NativeCallMethod(nil, obj, "PARSEFILE", args)
	case "XPATHHASATT":
		n := m.unico(sArg(0))
		return advplrt.NewBool(n != nil && len(n.attrs) > 0), nil
	case "XPATHREGISTERNSLIST": // {{cPrefixo, cEndereco}, ...}
		for _, e := range arr(getArg(args, 0)) {
			a := arr(e)
			if _, err := m.NativeCallMethod(nil, obj, "XPATHREGISTERNS", []advplrt.Value{at(a, 0), at(a, 1)}); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.True, nil
	case "RESETERRORS":
		m.err = ""
		m.sync(obj)
		return advplrt.Nil, nil
	case "XPATHADDATTARRAY", "XPATHADDNS", "XPATHDELALLATT":
		n := m.unico(sArg(0))
		if n == nil {
			return advplrt.False, nil
		}
		defer m.sync(obj)
		switch method {
		case "XPATHADDATTARRAY": // {{cNome, cValor}, ...}
			for _, e := range arr(getArg(args, 1)) {
				a := arr(e)
				n.attrs = append(n.attrs, [2]string{advplrt.ToString(at(a, 0)), advplrt.ToString(at(a, 1))})
			}
		case "XPATHADDNS": // XPathAddNs(cXPath, cPrefixo, cEndereco)
			if sArg(1) == "" || sArg(2) == "" {
				return advplrt.False, nil
			}
			n.attrs = append(n.attrs, [2]string{"xmlns:" + sArg(1), sArg(2)})
		default:
			if len(n.attrs) == 0 {
				return advplrt.False, nil
			}
			n.attrs = nil
		}
		return advplrt.True, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// l8dUtil: classes utilitárias de framework sem estado, chamadas no estilo
// Classe():Metodo(...).
//   - FwXlsxPrinterConfig: MakeFormat()/MakeFont() devolvem um JsonObject
//     vazio que o programa preenche (o FWPrinterXlsx não gera o arquivo sem
//     o printer.exe).
//   - FwCustomMetrics: métricas de uso enviadas à TOTVS; sem efeito aqui.
//   - FwProtectedDataUtil: sem controle de dados protegidos (LGPD)
//     configurado, nenhum campo é restrito.
//
// ponytail: retornos inferidos do uso; não medidos no Protheus.
type l8dUtil struct{ classe string }

func (u l8dUtil) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if method == "NEW" {
		return obj, nil
	}
	switch u.classe + ":" + method {
	case "FwXlsxPrinterConfig:MAKEFORMAT", "FwXlsxPrinterConfig:MAKEFONT":
		return advplrt.NewObject("JsonObject", nil), nil
	case "FwCustomMetrics:SETAVERAGEMETRIC", "FwCustomMetrics:SETMETRIC":
		return advplrt.True, nil
	case "FwProtectedDataUtil:ISFIELDINLIST":
		return advplrt.False, nil
	case "FwProtectedDataUtil:USRNOACCESSFIELDSINLIST":
		return advplrt.NewArray(nil), nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

func l8dRegistraUtil(n map[string]nativeFn) {
	for _, c := range []string{"FwXlsxPrinterConfig", "FwCustomMetrics", "FwProtectedDataUtil"} {
		c := c
		n[strings.ToUpper(c)] = func(args []advplrt.Value) (advplrt.Value, error) {
			o := advplrt.NewObject(c, nil)
			o.Native = l8dUtil{classe: c}
			return o, nil
		}
	}
}
