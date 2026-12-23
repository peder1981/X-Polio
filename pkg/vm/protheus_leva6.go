package vm

// Leva 6: um arquivo por grupo, cada um com dono próprio.
func (v *VM) registerLeva6Natives(n map[string]nativeFn) {
	v.registerLeva6Area(n)
	v.registerLeva6Texto(n)
	v.registerLeva6Usuario(n)
	v.registerLeva6Dic(n)
	v.registerLeva6Email(n)
	v.registerLeva6Tela(n)
	v.registerLeva6Impr(n)
	v.registerLeva6Sistema(n)
	v.registerLeva6Motor(n)
	v.registerLeva6Resto(n)
	v.registerLeva6Rpc(n)
	v.registerLeva6bBin(n)
	v.registerLeva6bDicsis(n)
	v.registerLeva6bImpr(n)
	v.registerLeva6bTexto(n)
	v.registerLeva6bWeb(n)
	v.registerLeva8d(n)
	v.registerLeva6Conviv(n) // depois das versões locais, que viram o caminho sem License Server
}
