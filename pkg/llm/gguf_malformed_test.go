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
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// Header GGUF hostil não pode derrubar o processo (OOM/pânico): contagens
// absurdas viram erro.
func TestOpenMalformedGGUF(t *testing.T) {
	le := binary.LittleEndian
	cases := map[string][]byte{
		"nTensors gigante": le.AppendUint64(le.AppendUint64(le.AppendUint32(le.AppendUint32(nil, ggufMagic), 3), 1<<62), 0),
		"string gigante":   le.AppendUint64(le.AppendUint64(le.AppendUint64(le.AppendUint32(le.AppendUint32(nil, ggufMagic), 3), 0), 1), 1<<62),
	}
	for name, data := range cases {
		path := filepath.Join(t.TempDir(), "x.gguf")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if g, err := Open(path); err == nil {
			g.Close()
			t.Errorf("%s: esperava erro", name)
		}
	}
}
