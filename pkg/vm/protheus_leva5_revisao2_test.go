package vm

import "testing"

// LockByName esquecido sai no fim da execução (CloseOwnedConnections).
func TestLeva5LockByNameSaiNoFim(t *testing.T) {
	v := &VM{}
	if !tryNameLock("FIM", v) {
		t.Fatal("trava livre")
	}
	v.CloseOwnedConnections()
	if !tryNameLock("FIM", new(int)) {
		t.Fatal("a trava deveria sair com a execução")
	}
	releaseNameLocksOf(nil)
	nameLocks.Lock()
	delete(nameLocks.dono, "FIM")
	nameLocks.Unlock()
}
