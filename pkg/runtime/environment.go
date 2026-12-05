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

package advplrt

import "fmt"

// Environment holds variable bindings for a scope (function, block, etc.).
type Environment struct {
	variables  map[string]Value
	parent     *Environment
	scope      string
	isFunction bool
}

// NewEnvironment creates a new environment with the given parent.
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		variables:  make(map[string]Value),
		parent:     parent,
		scope:      "local",
		isFunction: false,
	}
}

// NewFunctionEnv creates a new environment for a function scope.
func NewFunctionEnv() *Environment {
	return &Environment{
		variables:  make(map[string]Value),
		parent:     nil,
		scope:      "local",
		isFunction: true,
	}
}

func (e *Environment) Define(name string, value Value) {
	e.variables[normalizeName(name)] = value
}

func (e *Environment) Get(name string) (Value, error) {
	key := normalizeName(name)
	if val, ok := e.variables[key]; ok {
		return val, nil
	}
	if e.parent != nil {
		return e.parent.Get(name)
	}
	return nil, fmt.Errorf("variable %s does not exist", name)
}

func (e *Environment) Set(name string, value Value) error {
	key := normalizeName(name)
	if _, ok := e.variables[key]; ok {
		e.variables[key] = value
		return nil
	}
	if e.parent != nil {
		return e.parent.Set(name, value)
	}
	e.variables[key] = value
	return nil
}

func (e *Environment) Has(name string) bool {
	key := normalizeName(name)
	if _, ok := e.variables[key]; ok {
		return true
	}
	if e.parent != nil {
		return e.parent.Has(name)
	}
	return false
}

func (e *Environment) Parent() *Environment { return e.parent }

func normalizeName(name string) string { return upper(name) }

func upper(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 32
		}
		result[i] = c
	}
	return string(result)
}
