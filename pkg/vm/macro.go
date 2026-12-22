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

	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/lexer"
	"github.com/advpl/compiler/pkg/parser"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// evalMacroString implementa a semântica real do operador `&` (macro
// substitution) do Clipper/AdvPL: o conteúdo em runtime da string é
// lexado, parseado e compilado como uma expressão isolada, e executado
// contra o MESMO estado de VM (dynEnv compartilhado, para que a macro
// enxergue variáveis Private/Public correntes — Locals não são visíveis,
// igual ao Clipper real, já que Locals não existem por nome em runtime).
//
// A expressão compila acrescentada ao bytecode do programa (CompileInto):
// chama as funções do programa e os codeblocks criados nela seguem
// chamáveis depois que a macro termina.
func (v *VM) evalMacroString(src string) (advplrt.Value, error) {
	fnName, ok := v.macroCache[src]
	if _, still := v.bc.Functions[fnName]; !ok || !still {
		v.macroSeq++
		fnName = fmt.Sprintf("__ADVPPMACROEVAL_%d", v.macroSeq)
		wrapped := "Function " + fnName + "()\nReturn (" + src + ")\n"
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
		v.macroCache[src] = fnName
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
