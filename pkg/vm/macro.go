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
	"fmt"
	"sort"
	"strings"

	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/lexer"
	"github.com/advpl/compiler/pkg/parser"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// evalMacroString implementa a semântica real do operador `&` (macro
// substitution) do Clipper/AdvPL: o conteúdo em runtime da string é
// lexado, parseado e compilado como uma expressão isolada, e executado
// contra o MESMO estado de VM (dynEnv compartilhado, para que a macro
// enxergue variáveis Private/Public correntes). Sem Local: é o caminho das
// funções internas (Type, MacroExp de dicionário...), que no Protheus não
// enxergam as Local de ninguém. O operador & usa evalMacroLocais.
//
// A expressão compila acrescentada ao bytecode do programa (CompileInto):
// chama as funções do programa e os codeblocks criados nela seguem
// chamáveis depois que a macro termina.
func (v *VM) evalMacroString(src string) (advplrt.Value, error) {
	return v.evalMacroLocais(src, nil)
}

// evalMacroLocais avalia a macro enxergando as Local do frame de quem a
// executa, como o & do Protheus (medido: lê, atribui, e o bloco criado na
// macro também as vê). As Local entram como parâmetros por referência da
// função que a macro compila.
// ponytail: só as Local do frame; as variáveis de fora capturadas por um
// codeblock (upvalues) não entram, ampliar se aparecer uso.
func (v *VM) evalMacroLocais(src string, caller *CallFrame) (advplrt.Value, error) {
	var nomes []string
	var slots []int
	if caller != nil {
		if ci, ok := v.bc.Functions[caller.FuncName]; ok {
			for n, i := range ci.LocalNames {
				if macroNomeOk(n) && i < len(caller.Locals) {
					nomes = append(nomes, n)
				}
			}
			sort.Strings(nomes)
			for _, n := range nomes {
				slots = append(slots, ci.LocalNames[n])
			}
		}
	}
	chave := src
	if len(nomes) > 0 {
		chave = src + "\x00" + strings.Join(nomes, ",")
	}
	fnName, ok := v.macroCache[chave]
	if _, still := v.bc.Functions[fnName]; !ok || !still {
		v.macroSeq++
		fnName = fmt.Sprintf("__ADVPPMACROEVAL_%d", v.macroSeq)
		wrapped := "Function " + fnName + "(" + strings.Join(nomes, ", ") + ")\nReturn (" + src + ")\n"
		tokens, err := lexer.Tokenize(wrapped, "&macro")
		if err != nil {
			return advplrt.Nil, err
		}
		prog, err := parser.NewParser(tokens, "&macro", nil).Parse()
		if err != nil {
			return advplrt.Nil, err
		}
		// A macro compila acrescentada ao bytecode do programa: chama as
		// funções dele (U_X() num X3_VLDUSER) e os codeblocks que cria
		// continuam chamáveis depois. Na 1ª macro a VM faz a sua cópia do
		// bytecode (o original pode estar compartilhado com outras VMs);
		// depois acrescenta nela mesma.
		// ponytail: a cópia é do bytecode inteiro, uma vez por VM que usa
		// macro; bytecode com cópia sob demanda por função se pesar.
		nb, err := compiler.CompileInto(v.bc, prog, 1_000_000_000+v.macroSeq*10_000, v.bcOwned.Load())
		if err != nil {
			return advplrt.Nil, err
		}
		v.bc = nb
		v.bcOwned.Store(true)
		if v.macroCache == nil {
			v.macroCache = map[string]string{}
		}
		v.macroCache[chave] = fnName
	}
	info, ok := v.bc.Functions[fnName]
	if !ok {
		return advplrt.Nil, fmt.Errorf("macro: função de avaliação não gerada")
	}

	frame := &CallFrame{
		FuncName:  fnName,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    make([]advplrt.Value, info.NumLocals),
		StackBase: len(v.stack),
	}
	for i, slot := range slots {
		if r, ok := caller.Locals[slot].(*advplrt.RefValue); ok {
			frame.Locals[i] = r // já é referência (parâmetro @): repassa
		} else {
			frame.Locals[i] = advplrt.RefTo(&caller.Locals[slot])
		}
	}

	// runLoop() é reentrante em v.frames/v.current: ele roda até v.current
	// virar nil, o que só acontece quando TODOS os frames empilhados
	// retornam. Isola a macro numa pilha de frames própria (só ela), roda
	// até esvaziar, e restaura a pilha do chamador depois.
	savedFrames, savedCurrent := v.frames, v.current
	v.frameBase += len(savedFrames) // profundidade absoluta (transações)
	v.frames = []*CallFrame{frame}
	v.current = frame
	v.macroFora = append(v.macroFora, savedFrames) // ProcName enxerga o chamador
	result, err := v.runLoop()
	v.macroFora = v.macroFora[:len(v.macroFora)-1]
	v.frames, v.current = savedFrames, savedCurrent
	v.frameBase -= len(savedFrames)
	return result, err
}

// macroNomeOk: só identificador AdvPL vira parâmetro da macro (o compilador
// guarda também temporários internos nas Local).
func macroNomeOk(n string) bool {
	if n == "" || strings.HasPrefix(n, "__") {
		return false
	}
	for i, r := range n {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
