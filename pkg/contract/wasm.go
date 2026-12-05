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

package contract

import (
	"fmt"
	"sync"
)

// ContractRuntime manages WASM contract loading and execution.
type ContractRuntime struct {
	mu        sync.RWMutex
	contracts map[string]*Contract // Key → Contract
}

// NewContractRuntime creates a new contract runtime.
func NewContractRuntime() *ContractRuntime {
	return &ContractRuntime{
		contracts: make(map[string]*Contract),
	}
}

// LoadContract loads a contract into the runtime.
func (cr *ContractRuntime) LoadContract(c *Contract) error {
	if c == nil || len(c.Code) == 0 {
		return fmt.Errorf("invalid contract: nil or empty code")
	}

	cr.mu.Lock()
	defer cr.mu.Unlock()

	cr.contracts[c.Key] = c
	return nil
}

// GetContract retrieves a contract by key.
func (cr *ContractRuntime) GetContract(key string) *Contract {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	return cr.contracts[key]
}

// ExecuteContract calls a function in a contract (stub for now).
func (cr *ContractRuntime) ExecuteContract(key, fn string, args []interface{}) (interface{}, error) {
	cr.mu.RLock()
	contract := cr.contracts[key]
	cr.mu.RUnlock()

	if contract == nil {
		return nil, fmt.Errorf("contract not found: %s", key)
	}

	// TODO: instantiate WASM and call function via wasmtime
	return nil, fmt.Errorf("execution not yet implemented")
}
