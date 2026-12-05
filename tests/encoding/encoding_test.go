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

// Package encoding garante a regra do projeto: todo fonte AdvPL/TLPP do
// repositório em CP-1252 (nunca UTF-8).
package encoding

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

var extFonte = map[string]bool{".prw": true, ".prx": true, ".prg": true, ".tlpp": true, ".ch": true, ".th": true}

// TestFontesEmCP1252: arquivo com bytes acima de ASCII que formam UTF-8
// válido está em UTF-8. CP-1252 com acentos quase nunca é UTF-8 válido.
func TestFontesEmCP1252(t *testing.T) {
	raiz := filepath.Join("..", "..")
	var utf8s []string
	err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "dist", ".worktrees", ".claude":
				return filepath.SkipDir
			}
			return nil
		}
		if !extFonte[strings.ToLower(filepath.Ext(p))] {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if temNaoASCII(b) && utf8.Valid(b) {
			utf8s = append(utf8s, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range utf8s {
		t.Errorf("%s está em UTF-8; converta para CP-1252 (iconv -f utf-8 -t cp1252)", p)
	}
}

func temNaoASCII(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return true
		}
	}
	return false
}
