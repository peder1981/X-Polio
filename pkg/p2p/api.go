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

package p2p

import (
	"github.com/advpl/compiler/pkg/contract"
	"github.com/advpl/compiler/pkg/storage"
)

// PeerAPI provides contract operations (Get, Put, Update) with merge semantics.
type PeerAPI struct {
	store *storage.Store
}

// NewPeerAPI creates a new peer API backed by the given store.
func NewPeerAPI(store *storage.Store) *PeerAPI {
	return &PeerAPI{
		store: store,
	}
}

// Put stores a raw contract value.
func (api *PeerAPI) Put(contractKey string, data []byte) error {
	return api.store.Put(contractKey, data)
}

// Get retrieves a contract value by key.
func (api *PeerAPI) Get(contractKey string) ([]byte, error) {
	return api.store.Get(contractKey)
}

func (api *PeerAPI) Update(contractKey string, updateData []byte, merge contract.MergeOp) error {
	current, err := api.store.Get(contractKey)
	if err != nil {
		current = merge.Identity()
	}

	merged := merge.Merge(current, updateData)

	return api.store.Put(contractKey, merged)
}
