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

package lexer

import (
	"testing"
)

func BenchmarkTokenizationSmall(b *testing.B) {
	src := `Function Hello()
    ConOut("Hello, World!")
Return`

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := NewLexer(src, "bench.prw")
		_, _ = l.Tokenize()
	}
}

func BenchmarkTokenizationMedium(b *testing.B) {
	src := `Function ProcessRecords()
    Local nTotal := 0
    Local aRecs := {}
    DbSelectArea("SA1")
    DbGoTop()
    Do While !Eof()
        nTotal += SA1->A1_VALOR
        aAdd(aRecs, SA1->A1_COD)
        DbSkip()
    EndDo
Return nTotal`

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := NewLexer(src, "bench.prw")
		_, _ = l.Tokenize()
	}
}

func BenchmarkTokenizationLarge(b *testing.B) {
	// Simulate a large program
	src := ""
	for i := 0; i < 100; i++ {
		src += `Function TestFunc_` + string(rune(i)) + `()
    Local nVar := ` + string(rune(i)) + `
    If nVar > 0
        ConOut("Value: " + Str(nVar))
    EndIf
Return

`
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := NewLexer(src, "bench.prw")
		_, _ = l.Tokenize()
	}
}

func BenchmarkKeywordRecognition(b *testing.B) {
	keywords := []string{
		"Function", "Local", "If", "Else", "EndIf", "Do", "While",
		"For", "To", "Step", "Next", "Return", "Break", "Continue",
		"Class", "Method", "EndClass", "Data", "Try", "Catch", "End",
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		for _, kw := range keywords {
			l := NewLexer(kw, "bench.prw")
			_, _ = l.Tokenize()
		}
	}
}

func BenchmarkStringLiteral(b *testing.B) {
	src := `"This is a string literal with some content that spans multiple tokens in a program"`

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := NewLexer(src, "bench.prw")
		_, _ = l.Tokenize()
	}
}
