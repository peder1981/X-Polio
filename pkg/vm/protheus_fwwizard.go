package vm

// FWWizardControl / FWWizardStep: assistente por passos do framework. Métodos
// tirados do uso real nos fontes de cliente.

import advplrt "github.com/advpl/compiler/pkg/runtime"

type fwWizard struct {
	passos []*advplrt.ObjectValue
}

type fwPasso struct {
	constr, next, prev, cancel, nextWhen, prevWhen, cancelWhen advplrt.Value
}

func (v *VM) registerFWWizard(n map[string]nativeFn) {
	n["FWWIZARDCONTROL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWWizardControl", nil)
		o.Native = &fwWizard{}
		return o, nil
	}
}

func (w *fwWizard) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "CLASSNAME":
		return advplrt.NewString(obj.ClassName), nil
	case "NEW":
		// New(oOwner, aSize)
		obj.SetProp("OOWNER", getArg(args, 0))
		obj.SetProp("ASIZE", getArg(args, 1))
		return obj, nil
	case "ADDSTEP":
		// AddStep(cId, bConstruction)
		p := advplrt.NewObject("FWWizardStep", nil)
		p.Native = &fwPasso{constr: getArg(args, 1)}
		p.SetProp("CID", getArg(args, 0))
		p.SetProp("CDESCRIPTION", advplrt.NewString(""))
		w.passos = append(w.passos, p)
		return p, nil
	case "ACTIVATE":
		return advplrt.Nil, w.ativa(v)
	case "ACTIVEUISTEPS", "DESTROY":
		return advplrt.Nil, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// ativa: sem tela para o usuário clicar, percorre os passos como se ele
// avançasse em cada um (não medido no Protheus, mesma regra do APWizard):
// monta o painel (SetConstruction) e roda NextWhen e NextAction; um deles
// devolvendo .F. segura o assistente naquele passo.
func (w *fwWizard) ativa(v *VM) error {
	for _, o := range w.passos {
		p := o.Native.(*fwPasso)
		if isBlock(p.constr) {
			if _, err := v.callBlockSync(p.constr, l8Novo("TPanel")); err != nil {
				return err
			}
		}
		for _, b := range []advplrt.Value{p.nextWhen, p.next} {
			if !isBlock(b) {
				continue
			}
			r, err := v.callBlockSync(b)
			if err != nil {
				return err
			}
			if !advplrt.ToBool(r) {
				return nil
			}
		}
	}
	return nil
}

func (p *fwPasso) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	x := getArg(args, 0)
	switch method {
	case "CLASSNAME":
		return advplrt.NewString(obj.ClassName), nil
	case "SETSTEPDESCRIPTION":
		obj.SetProp("CDESCRIPTION", x)
	case "SETCONSTRUCTION":
		p.constr = x
	case "SETNEXTACTION":
		p.next = x
	case "SETPREVACTION":
		p.prev = x
	case "SETCANCELACTION":
		p.cancel = x
	case "SETNEXTWHEN":
		p.nextWhen = x
	case "SETPREVWHEN":
		p.prevWhen = x
	case "SETCANCELWHEN":
		p.cancelWhen = x
	default:
		return advplrt.Nil, errSemMetodo(obj, method)
	}
	return advplrt.Nil, nil
}
