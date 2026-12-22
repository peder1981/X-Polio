package vm

// Leva 5: cada grupo tem o seu arquivo e a sua função de registro, para os
// grupos serem feitos em paralelo sem tocar no mesmo arquivo.
func (v *VM) registerLeva5Natives(n map[string]nativeFn) {
	v.registerLeva5Datas(n)
	v.registerLeva5Dic(n)
	v.registerLeva5Util(n)
	v.registerLeva5Tela(n)
	v.registerLeva5Impr(n)
	v.registerLeva5Motor(n)
}
