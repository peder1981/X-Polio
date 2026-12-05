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

package main

import (
	"flag"
	"github.com/advpl/compiler/pkg/p2p"
	"log"
	"net"
)

func cmdPeer(args []string) {
	fs := flag.NewFlagSet("peer", flag.ExitOnError)
	listenAddr := fs.String("listen", "0.0.0.0:9000", "Listen address")
	_ = fs.String("bootstrap", "", "Bootstrap peer address")

	fs.Parse(args)

	addr, err := net.ResolveUDPAddr("udp", *listenAddr)
	if err != nil {
		log.Fatalf("resolve listen: %v", err)
	}

	peer := p2p.NewPeer("my-peer", addr)

	transport, err := p2p.NewTransport(addr)
	if err != nil {
		log.Fatalf("transport: %v", err)
	}
	defer transport.Close()

	go transport.Listen()

	log.Printf("Peer %s listening on %s", peer.ID, peer.Addr)

	// TODO: Bootstrap if specified
	// TODO: Join ring
	// TODO: Serve indefinitely

	for msg := range transport.Received {
		log.Printf("Received: %s", msg.Type)
	}
}
