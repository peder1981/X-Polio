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

package sync

import (
	"github.com/advpl/compiler/pkg/contract"
)

// SummaryDeltaSync represents a core AdvPP type.
type SummaryDeltaSync struct {
	contract *contract.Contract
	merge    contract.MergeOp
}

// NewSummaryDeltaSync performs a core operation.
func NewSummaryDeltaSync(c *contract.Contract, merge contract.MergeOp) *SummaryDeltaSync {
	return &SummaryDeltaSync{
		contract: c,
		merge:    merge,
	}
}

func (s *SummaryDeltaSync) Summarize(state []byte) []byte {
	return state
}

func (s *SummaryDeltaSync) GetDelta(myState, peerSummary []byte) []byte {
	if string(myState) != string(peerSummary) {
		return peerSummary
	}
	return []byte{}
}

func (s *SummaryDeltaSync) ApplyDelta(myState, delta []byte) []byte {
	if len(delta) == 0 {
		return myState
	}

	return s.merge.Merge(myState, delta)
}
