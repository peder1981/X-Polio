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
	"math/rand"
	"sort"
)

// SamplerConfig controla a amostragem de tokens a partir dos logits.
// Temperature <= 0 força amostragem gulosa (argmax), ignorando TopK/TopP.
type SamplerConfig struct {
	Temperature float32
	TopK        int
	TopP        float32
}

// Greedy retorna o índice do maior logit.
func Greedy(logits []float32) int32 {
	best := logits[0]
	bestI := 0
	for i, v := range logits {
		if v > best {
			best = v
			bestI = i
		}
	}
	return int32(bestI)
}

// Sample escolhe o próximo token segundo temperatura + top-k + top-p
// (nucleus sampling). Com Temperature<=0, é equivalente a Greedy.
func Sample(logits []float32, cfg SamplerConfig, rng *rand.Rand) int32 {
	if cfg.Temperature <= 0 {
		return Greedy(logits)
	}

	probs := make([]float32, len(logits))
	for i, v := range logits {
		probs[i] = v / cfg.Temperature
	}
	Softmax(probs)

	type candidate struct {
		id int
		p  float32
	}
	cand := make([]candidate, len(probs))
	for i, p := range probs {
		cand[i] = candidate{i, p}
	}
	sort.Slice(cand, func(a, b int) bool { return cand[a].p > cand[b].p })

	if cfg.TopK > 0 && cfg.TopK < len(cand) {
		cand = cand[:cfg.TopK]
	}
	if cfg.TopP > 0 && cfg.TopP < 1 {
		var cum float32
		cut := len(cand)
		for i, c := range cand {
			cum += c.p
			if cum >= cfg.TopP {
				cut = i + 1
				break
			}
		}
		cand = cand[:cut]
	}

	var sum float32
	for _, c := range cand {
		sum += c.p
	}
	r := rng.Float32() * sum
	var acc float32
	for _, c := range cand {
		acc += c.p
		if r <= acc {
			return int32(c.id)
		}
	}
	return int32(cand[len(cand)-1].id)
}
