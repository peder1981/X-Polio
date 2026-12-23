package vm

// Estado das funções da leva 10, frente E3 (um por VM, criado sob demanda).
type l10e3Estado struct {
	dic  *l10e3DicEstado
	misc *l10e3MiscEstado
}

func (v *VM) l10e3E() *l10e3Estado {
	if v.l10e3 == nil {
		v.l10e3 = &l10e3Estado{}
	}
	return v.l10e3
}

// registerLeva10e3: funções de framework da leva 10, frente E3.
func (v *VM) registerLeva10e3(n map[string]nativeFn) {
	v.registerLeva10e3Texto(n)
	v.registerLeva10e3Dic(n)
	v.registerLeva10e3Misc(n)
	v.registerLeva10e3Usr(n)
	v.registerLeva10e3UI(n)
}
