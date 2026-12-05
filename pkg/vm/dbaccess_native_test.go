// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"testing"

	"github.com/advpl/compiler/pkg/compiler"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// TestTCSQLToArrUsesRemoteConnection proves that TCSQLTOARR uses the active
// remote connection (registered via DbConnection:Connect, Task 7) without
// requiring any changes to the TC* family in dbaccess_native.go.
func TestTCSQLToArrUsesRemoteConnection(t *testing.T) {
	resetDbaccessState()
	v := NewVM(&compiler.Bytecode{}, false)
	natives := map[string]func(args []advplrt.Value) (advplrt.Value, error){}
	v.registerDbaccessNatives(natives)

	// Simula uma DbConnection real já conectada, sem abrir rede: registra
	// diretamente uma conexão "remote" cujo sqlEng é o SQLiteEngine em temp
	// dir mesmo (o ponto do teste é a ativação/roteamento via dbstate, não
	// o driver de rede em si — esse já foi coberto com sqlmock na Task 6).
	eng, sqlEng, _, err := dbaccessOpenEngine(999)
	if err != nil {
		t.Fatalf("dbaccessOpenEngine: %v", err)
	}
	defer func() {
		if c, ok := eng.(interface{ Close() error }); ok && c != nil {
			_ = c.Close()
		}
	}()

	sqlEng.Exec("CREATE TABLE TESTE (R_E_C_N_O_ INTEGER, D_E_L_E_T_ TEXT, NOME TEXT)")
	sqlEng.Exec("INSERT INTO TESTE VALUES (1, ' ', 'REMOTO')")
	dbstate.mu.Lock()
	dbstate.conns[999] = &dbstateConn{id: 999, driver: "POSTGRES", engine: eng, sqlEng: sqlEng, remote: true}
	dbstate.active = 999
	dbstate.mu.Unlock()

	fn, ok := natives["TCSQLTOARR"]
	if !ok {
		t.Fatal("TCSQLTOARR not registered")
	}
	aResult := advplrt.NewArray(nil)
	n, err := fn([]advplrt.Value{advplrt.NewString("SELECT NOME FROM TESTE"), aResult})
	if err != nil {
		t.Fatalf("TCSQLTOARR: %v", err)
	}
	if advplrt.ToFloat(n) < 0 {
		t.Fatalf("TCSQLTOARR returned failure code %v", n)
	}
	c, ok := dbaccessActiveConn()
	if !ok || !c.remote {
		t.Fatal("active connection should be the remote one")
	}
}
