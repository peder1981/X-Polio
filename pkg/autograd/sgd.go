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

package autograd

// SGD é o gradiente descendente estocástico simples: p := p - lr·grad(p).
type SGD struct {
	params []*Variable
	lr     float32
}

// NewSGD performs a core operation.
func NewSGD(params []*Variable, lr float32) *SGD {
	return &SGD{params: params, lr: lr}
}

// Step atualiza cada parâmetro in-place (mantém a identidade do tensor de valor).
func (o *SGD) Step() {
	for _, p := range o.params {
		if p.Grad == nil {
			continue
		}
		upd := p.Grad.MulScalar(o.lr)
		nv, err := p.Value.Sub(upd)
		if err == nil {
			copy(p.Value.Data, nv.Data)
		}
	}
}

// ZeroGrad zera os gradientes dos parâmetros antes do próximo backward.
func (o *SGD) ZeroGrad() {
	for _, p := range o.params {
		p.Grad = nil
	}
}
