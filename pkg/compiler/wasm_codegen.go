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

// pkg/compiler/wasm_codegen.go
package compiler

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// WasmModule represents a core AdvPP type.
type WasmModule []byte

// CompileToWasm takes AdvPL source and returns a minimal valid WASM module.
// MVP: returns a WASM module that exports no functions (valid but empty).
func CompileToWasm(source string) (WasmModule, error) {
	if source == "" {
		return nil, fmt.Errorf("empty source")
	}

	// Compile to bytecode first (reuse existing compiler)
	compiler := New()
	bc, err := compiler.Compile(source)
	if err != nil {
		return nil, fmt.Errorf("bytecode compilation failed: %w", err)
	}

	// MVP WASM module (magic + version + empty sections)
	buf := new(bytes.Buffer)

	// WASM magic number
	buf.Write([]byte{0x00, 0x61, 0x73, 0x6d})

	// WASM version (1)
	buf.Write([]byte{0x01, 0x00, 0x00, 0x00})

	// No sections for now (empty module)
	// Later: type section, function section, code section, etc.

	_ = bc // Use bc to prevent unused import; merge logic will follow
	_ = binary.LittleEndian // Import for future use in WASM encoding

	return buf.Bytes(), nil
}
