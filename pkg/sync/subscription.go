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
	"sync"
	"time"
)

// Subscription represents a core AdvPP type.
type Subscription struct {
	PeerID    string
	StartedAt time.Time
	ExpiresAt time.Time
}

// SubscriptionTree represents a core AdvPP type.
type SubscriptionTree struct {
	mu            sync.RWMutex
	contractKey   string
	subscriptions map[string]*Subscription
}

// NewSubscriptionTree performs a core operation.
func NewSubscriptionTree(contractKey string) *SubscriptionTree {
	return &SubscriptionTree{
		contractKey:   contractKey,
		subscriptions: make(map[string]*Subscription),
	}
}

func (st *SubscriptionTree) Subscribe(peerID string) *Subscription {
	st.mu.Lock()
	defer st.mu.Unlock()

	sub := &Subscription{
		PeerID:    peerID,
		StartedAt: time.Now(),
		ExpiresAt: time.Now().Add(8 * time.Minute),
	}

	st.subscriptions[peerID] = sub
	return sub
}

func (st *SubscriptionTree) IsSubscribed(peerID string) bool {
	st.mu.RLock()
	defer st.mu.RUnlock()

	sub, exists := st.subscriptions[peerID]
	if !exists {
		return false
	}

	return sub.ExpiresAt.After(time.Now())
}

func (st *SubscriptionTree) GetSubscribers() []string {
	st.mu.RLock()
	defer st.mu.RUnlock()

	var result []string
	now := time.Now()

	for peerID, sub := range st.subscriptions {
		if sub.ExpiresAt.After(now) {
			result = append(result, peerID)
		}
	}

	return result
}

func (st *SubscriptionTree) ClearExpired() {
	st.mu.Lock()
	defer st.mu.Unlock()

	now := time.Now()
	for peerID, sub := range st.subscriptions {
		if sub.ExpiresAt.Before(now) {
			delete(st.subscriptions, peerID)
		}
	}
}

func (st *SubscriptionTree) RenewLease(peerID string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	sub, exists := st.subscriptions[peerID]
	if !exists {
		return nil
	}

	sub.ExpiresAt = time.Now().Add(8 * time.Minute)
	return nil
}
