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

package llm

import (
	"math"
	"os"
	"testing"
)

// TestForwardRealModel roda um passo de inferência completo no Falcon3-3B-
// 1.58bit e confere que os logits são finitos e não degenerados. Ainda
// carrega o modelo inteiro (2.2GB) do disco a cada execução — pulado com
// `go test -short`.
func TestForwardRealModel(t *testing.T) {
	if testing.Short() {
		t.Skip("lento: carrega o modelo (2.2GB) do disco")
	}
	if _, err := os.Stat(falcon3Path); err != nil {
		t.Skipf("modelo de teste não disponível: %v", err)
	}

	m, err := LoadModel(falcon3Path)
	if err != nil {
		t.Fatalf("LoadModel: %v", err)
	}
	defer m.Close()

	if m.NLayer != 22 || m.NHead != 12 || m.NHeadKV != 4 || m.HeadDim != 256 {
		t.Fatalf("hparams = layer=%d head=%d headKV=%d headDim=%d, want 22/12/4/256",
			m.NLayer, m.NHead, m.NHeadKV, m.HeadDim)
	}

	ctx := NewContext(m)
	logits, err := ctx.Forward(11) // token bos/eos deste modelo
	if err != nil {
		t.Fatalf("Forward: %v", err)
	}
	if len(logits) != m.VocabSize {
		t.Fatalf("len(logits) = %d, want %d", len(logits), m.VocabSize)
	}

	maxV, minV := logits[0], logits[0]
	for _, v := range logits {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			t.Fatalf("logit inválido: %v", v)
		}
		if v > maxV {
			maxV = v
		}
		if v < minV {
			minV = v
		}
	}
	if maxV == minV {
		t.Fatal("todos os logits são idênticos — forward pass provavelmente quebrado")
	}

	// um segundo passo (pos=1) precisa continuar funcionando com o KV cache
	// já populado pela primeira chamada.
	if _, err := ctx.Forward(11); err != nil {
		t.Fatalf("Forward (segundo passo): %v", err)
	}
	if ctx.pos != 2 {
		t.Fatalf("ctx.pos = %d, want 2", ctx.pos)
	}
}
