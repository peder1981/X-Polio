package vm

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

// Casos conferidos contra um gerador de referência (versão, nível e máscara
// fixos): o hash é o SHA-256 da matriz em texto ("#" escuro, "." claro).
func TestQRCodificadorContraReferencia(t *testing.T) {
	casos := []struct {
		dados        []byte
		ecl, mascara int
		versao       int
		hash         string
	}{
		{[]byte("ABC"), 0, 2, 1, "853cfbdf92716cfa"},
		{[]byte("https://exemplo.com/a?b=1"), 1, 5, 2, "b113b7040684b6d7"},
		{[]byte("01234567890123456789012345678901234567890123456789012345678901234567890123456789"), 2, 3, 7, "369096d0a83e8008"},
		{[]byte("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxy"), 3, 6, 14, "ba8843b1a413c0e0"},
		{bytes.Repeat([]byte{0xE9}, 70), 1, 0, 5, "761490c8dfac36ba"},
	}
	for i, c := range casos {
		m, err := qrCodifica(c.dados, c.ecl, c.mascara)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		if want := 17 + 4*c.versao; len(m) != want {
			t.Errorf("caso %d: lado %d, quero %d", i, len(m), want)
			continue
		}
		h := fmt.Sprintf("%x", sha256.Sum256([]byte(qrTexto(m))))[:16]
		if h != c.hash {
			t.Errorf("caso %d: hash %s, quero %s\n%s", i, h, c.hash, qrTexto(m))
		}
	}
}

func TestQRCodificadorLimites(t *testing.T) {
	if _, err := qrCodifica(bytes.Repeat([]byte("a"), 3000), qrL, -1); err == nil {
		t.Fatal("texto de 3000 bytes não cabe no QR Code")
	}
	m, err := qrCodifica(bytes.Repeat([]byte("a"), 2953), qrL, -1)
	if err != nil || len(m) != 177 {
		t.Fatalf("2953 bytes em L cabem na versão 40: %v (lado %d)", err, len(m))
	}
}
