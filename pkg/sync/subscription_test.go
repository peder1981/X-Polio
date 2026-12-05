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
	"testing"
	"time"
)

func TestSubscribeToContract(t *testing.T) {
	tree := NewSubscriptionTree("contract-key")

	_ = tree.Subscribe("peer-1")

	if !tree.IsSubscribed("peer-1") {
		t.Fatal("peer not subscribed")
	}

	if len(tree.GetSubscribers()) != 1 {
		t.Errorf("expected 1 subscriber, got %d", len(tree.GetSubscribers()))
	}
}

func TestSubscriptionLeaseExpiry(t *testing.T) {
	tree := NewSubscriptionTree("contract-key")

	sub := tree.Subscribe("peer-1")

	sub.ExpiresAt = time.Now().Add(-time.Second)

	if tree.IsSubscribed("peer-1") {
		t.Fatal("subscription should be expired")
	}

	tree.ClearExpired()

	if tree.IsSubscribed("peer-1") {
		t.Fatal("expired subscription not cleared")
	}
}
