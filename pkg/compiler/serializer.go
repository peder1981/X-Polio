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

package compiler

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
)

// SerializeBytecode converte bytecode JSON para formato binário
func SerializeBytecode(jsonPath string) ([]byte, error) {
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("lendo bytecode: %w", err)
	}

	var bf BytecodeFile
	if err := json.Unmarshal(data, &bf); err != nil {
		return nil, fmt.Errorf("parseando bytecode: %w", err)
	}

	var buf []byte
	
	// Version
	version := []byte("1.0\x00")
	buf = append(buf, version...)
	
	// Constants
	buf = append(buf, encodeConstants(bf.Constants)...)
	
	// Functions
	buf = append(buf, encodeFunctions(bf.Functions)...)
	
	// Classes
	buf = append(buf, encodeClasses(bf.Classes)...)
	
	// Code
	buf = append(buf, encodeCode(bf.Code)...)
	
	return buf, nil
}

func encodeConstants(constants []Constant) []byte {
	var buf []byte
	
	buf = append(buf, encodeUint32(uint32(len(constants)))...)
	
	for _, c := range constants {
		var typeByte byte
		if c.Type == "string" {
			typeByte = 0
		} else if c.Type == "number" {
			typeByte = 1
		} else {
			typeByte = 2
		}
		buf = append(buf, typeByte)
		buf = append(buf, encodeUint32(uint32(c.Num))...)
		if c.Type == "string" {
			buf = append(buf, []byte(c.Str)...)
			buf = append(buf, 0)
		}
	}
	
	return buf
}

func encodeFunctions(funcs FunctionMap) []byte {
	var buf []byte
	
	buf = append(buf, encodeUint32(uint32(len(funcs)))...)
	
	for name, info := range funcs {
		buf = append(buf, []byte(name)...)
		buf = append(buf, 0)
		buf = append(buf, encodeUint32(uint32(info.Offset))...)
	}
	
	return buf
}

func encodeClasses(classes ClassMap) []byte {
	var buf []byte
	
	buf = append(buf, encodeUint32(uint32(len(classes)))...)
	
	for name := range classes {
		buf = append(buf, []byte(name)...)
		buf = append(buf, 0)
		buf = append(buf, []byte{0, 0, 0, 0}...) // offset placeholder
	}
	
	return buf
}

func encodeCode(instructions []Instruction) []byte {
	var buf []byte
	
	buf = append(buf, encodeUint32(uint32(len(instructions)))...)
	
	for _, instr := range instructions {
		buf = append(buf, byte(instr.Op))
		buf = append(buf, encodeUint32(uint32(instr.Arg))...)
		buf = append(buf, encodeUint32(uint32(instr.Arg2))...)
		if instr.Str != "" {
			buf = append(buf, []byte(instr.Str)...)
			buf = append(buf, 0)
		}
	}
	
	return buf
}

func encodeUint32(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}
