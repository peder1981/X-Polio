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
)

func TestChildVMLocalEngineKeepsFactory(t *testing.T) {
	resetDbaccessState()
	parent := NewVM(&compiler.Bytecode{}, false)
	calls := 0
	parent.SetDBFactory(func() DBEngine { calls++; return &fakeEngine{} })
	child, done, err := parent.newChildVM()
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	if child.dbEngine == nil || calls != 2 {
		t.Fatalf("filha com engine local deveria abrir via dbFactory (calls=%d)", calls)
	}
}

func TestChildVMInheritsRDD(t *testing.T) {
	resetDbaccessState()
	parent := NewVM(&compiler.Bytecode{}, false)
	parent.dbGenStateFor().defaultRDD = "TOPCONN"
	child, done, err := parent.newChildVM()
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	if child.dbGenStateFor().defaultRDD != "TOPCONN" {
		t.Fatal("filha deveria herdar o RDD padrao do pai")
	}
}

// Engine remoto do pai: a filha recebe um clone PRÓPRIO (nunca o do pai),
// registrado como conexão dela e fechado no done().
func TestChildVMClonesRemote(t *testing.T) {
	resetDbaccessState()
	parentEng := &fakeEngine{}
	var cloned *fakeEngine
	old := cloneRemote
	cloneRemote = func(e DBEngine) (DBEngine, bool, error) {
		if e != DBEngine(parentEng) {
			return nil, false, nil
		}
		cloned = &fakeEngine{}
		return cloned, true, nil
	}
	defer func() { cloneRemote = old }()

	parent := NewVM(&compiler.Bytecode{}, false)
	parent.dbEngine = parentEng
	child, done, err := parent.newChildVM()
	if err != nil {
		t.Fatal(err)
	}
	if child.dbEngine == DBEngine(parentEng) || child.dbEngine != DBEngine(cloned) {
		t.Fatal("filha deveria usar o clone, nao a conexao do pai")
	}
	child.applyRDDEngine("TOPCONN")
	if child.dbEngine != DBEngine(cloned) {
		t.Fatal("DBSetDriver TOPCONN na filha deveria manter o clone dela")
	}
	done()
	if !cloned.closed || parentEng.closed {
		t.Fatal("done() deveria fechar so o clone da filha")
	}
}

// VM sem conexão própria nunca pega a conexão de outra VM (falha fechada).
func TestApplyRDDNoOwnConnDoesNotTakeOthers(t *testing.T) {
	resetDbaccessState()
	a := NewVM(&compiler.Bytecode{}, false)
	b := NewVM(&compiler.Bytecode{}, false)
	eb := &fakeEngine{}
	b.registerOwnedConn(eb, "POSTGRES", "h", 1)
	a.applyRDDEngine("TOPCONN")
	if a.dbEngine == DBEngine(eb) {
		t.Fatal("VM sem conexao propria pegou a conexao de outra VM")
	}
}

// Avaliação síncrona de bloco (EVAL/AEVAL/MSDIALOG) reaproveita o engine
// do pai — não abre conexão nova por avaliação.
func TestSharedChildVMDoesNotClone(t *testing.T) {
	resetDbaccessState()
	parentEng := &fakeEngine{}
	clones := 0
	old := cloneRemote
	cloneRemote = func(e DBEngine) (DBEngine, bool, error) { clones++; return &fakeEngine{}, true, nil }
	defer func() { cloneRemote = old }()
	parent := NewVM(&compiler.Bytecode{}, false)
	parent.dbEngine = parentEng
	child, done := parent.newChildVMShared()
	done()
	if clones != 0 || child.dbEngine != DBEngine(parentEng) {
		t.Fatalf("filha compartilhada deveria usar o engine do pai sem clonar (clones=%d)", clones)
	}
	if parentEng.closed {
		t.Fatal("done() da filha compartilhada nao pode fechar o engine do pai")
	}
}

// done() libera o estado DB* da filha (dbGenStates é um mapa global).
func TestChildVMDoneReleasesState(t *testing.T) {
	resetDbaccessState()
	parent := NewVM(&compiler.Bytecode{}, false)
	child, done, err := parent.newChildVM()
	if err != nil {
		t.Fatal(err)
	}
	done()
	dbGenStatesMu.Lock()
	_, ok := dbGenStates[child]
	dbGenStatesMu.Unlock()
	if ok {
		t.Fatal("estado da filha continua em dbGenStates apos done()")
	}
}
