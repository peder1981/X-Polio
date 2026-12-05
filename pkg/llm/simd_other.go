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

//go:build !amd64

package llm

// hasAVX2 é sempre falso fora de amd64: dotI2SRow usa exclusivamente o
// caminho escalar puro em arm64 e demais arquiteturas — já validado, sem
// assembly não testável nesta máquina de desenvolvimento (só temos
// hardware/emulação amd64 disponível para verificar SIMD na prática).
const hasAVX2 = false

// hasF16CFMA segue a mesma lógica de hasAVX2 acima — MatMulF16 usa
// exclusivamente o caminho escalar (Float16ToFloat32 via tabela) fora de
// amd64.
const hasF16CFMA = false

func dotI2SBlocksAVX2(packed []byte, q []int8, nBlocks int) int32 {
	panic("llm: dotI2SBlocksAVX2 chamado fora de amd64")
}

func dotF16BlocksAVX2(rowF16 []byte, x []float32, nBlocks int) float32 {
	panic("llm: dotF16BlocksAVX2 chamado fora de amd64")
}
