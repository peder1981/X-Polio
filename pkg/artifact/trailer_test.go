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

package artifact

import (
	"crypto/sha3"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/pqc"
)

func sampleChain() []*pqc.Certificate {
	return []*pqc.Certificate{
		{
			Version:            2,
			ID:                 "0011223344556677",
			Issuer:             "sha3-256:aa",
			Subject:            "builder-leaf",
			SubjectAlgorithm:   "ML-DSA-65+Ed25519",
			SubjectPublicKey:   "cGs=",
			NotBefore:          "2026-01-01T00:00:00Z",
			NotAfter:           "2027-01-01T00:00:00Z",
			SignatureAlgorithm: "ML-DSA-65+Ed25519",
			Signature:          "c2ln",
		},
		{
			Version:            2,
			ID:                 "8899aabbccddeeff",
			Issuer:             "sha3-256:bb",
			Subject:            "builder-root",
			SubjectAlgorithm:   "ML-DSA-87",
			SubjectPublicKey:   "cGs=",
			NotBefore:          "2026-01-01T00:00:00Z",
			NotAfter:           "2030-01-01T00:00:00Z",
			SignatureAlgorithm: "ML-DSA-87",
			Signature:          "c2ln",
		},
	}
}

func sampleTrailer(payload []byte) *Trailer {
	return &Trailer{
		Flags:         0,
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
		Sigs: []SigEntry{
			{
				Algorithm: "ML-DSA-65+Ed25519",
				Signature: []byte{0x01, 0x02, 0x03, 0x04},
				Chain:     sampleChain(),
			},
			{
				Algorithm: "SLH-DSA-SHA2-128s",
				Signature: []byte{0xde, 0xad},
				Chain:     sampleChain()[:1],
			},
		},
	}
}

// mustContextDigest devolve o contextDigest de tr — o 2º bloco coberto
// pela assinatura (flags efetivos || ENCBLOCK canônico). Depende só de
// Flags/Enc, então pode ser computado antes de preencher tr.Sigs.
func mustContextDigest(t *testing.T, tr *Trailer) [32]byte {
	t.Helper()
	c, err := contextDigest(tr)
	if err != nil {
		t.Fatalf("contextDigest: %v", err)
	}
	return c
}

func mustMarshal(t *testing.T, tr *Trailer) []byte {
	t.Helper()
	b, err := marshalTrailer(tr)
	if err != nil {
		t.Fatalf("marshalTrailer: %v", err)
	}
	return b
}

// sigblockStart devolve o offset onde o SIGBLOCK começa num arquivo sem
// ENCBLOCK: exatamente payload_len bytes após o início.
func sigblockStart(t *testing.T, data []byte, payloadLen uint64) int {
	t.Helper()
	p := int(payloadLen)
	if p+4 > len(data) {
		t.Fatalf("payload_len %d fora do arquivo de %d bytes", payloadLen, len(data))
	}
	return p
}

func marshalToFile(t *testing.T, dir, name string, payload []byte, tr *Trailer) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, append(append([]byte{}, payload...), mustMarshal(t, tr)...), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestParseTrailerSemMagic(t *testing.T) {
	data := []byte(`{"version":"1.0","code":[]}`)
	tr, err := ParseTrailer(data)
	if !errors.Is(err, ErrUnsigned) {
		t.Fatalf("esperava ErrUnsigned, veio %v", err)
	}
	if tr != nil {
		t.Fatalf("trailer deveria ser nil, veio %+v", tr)
	}
}

func TestParseTrailerArquivoVazioETinho(t *testing.T) {
	if _, err := ParseTrailer(nil); !errors.Is(err, ErrUnsigned) {
		t.Fatalf("arquivo vazio: esperava ErrUnsigned, veio %v", err)
	}
	// 7 bytes arbitrários, sem relação com o magic: unsigned, não malformed.
	if _, err := ParseTrailer([]byte(`{"a":1}`)); !errors.Is(err, ErrUnsigned) {
		t.Fatalf("7 bytes arbitrários: esperava ErrUnsigned, veio %v", err)
	}
}

func TestParseTrailerMagicTruncado(t *testing.T) {
	// Payload + prefixo longo do magic (faltam bytes): corrompido, não unsigned.
	data := append([]byte("payload-xyz"), TrailerMagic[:7]...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
	// Arquivo inteiro é um prefixo do magic (7 bytes "XPOLIOS").
	if _, err := ParseTrailer([]byte(TrailerMagic[:7])); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed para magic de 7 bytes, veio %v", err)
	}
	// Prefixo curto demais (< minMagicPrefix) não prova truncamento: unsigned.
	if _, err := ParseTrailer([]byte("...XPO")); !errors.Is(err, ErrUnsigned) {
		t.Fatalf("prefixo curto deveria ser ErrUnsigned, veio %v", err)
	}
}

func TestParseTrailerMagicSemSigblock(t *testing.T) {
	// Magic presente mas sem bytes de SIGBLOCK: malformado.
	if _, err := ParseTrailer([]byte(TrailerMagic)); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
	// Magic + lixo insuficiente para um SIGBLOCK.
	data := append([]byte("lixo"), TrailerMagic...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerSigblockLenMentiroso(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), mustMarshal(t, tr)...)

	p := sigblockStart(t, data, tr.PayloadLen)
	data[p] ^= 0xFF // corrompe o byte baixo de sigblock_len
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerPayloadLenDivergente(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), mustMarshal(t, tr)...)

	// payload_len está no offset 37 dentro do SIGBLOCK.
	p := sigblockStart(t, data, tr.PayloadLen)
	data[p+37] ^= 0xFF
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerSigCountZero(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	tr.Sigs = nil // decisão de formato: sig_count == 0 não é trailer válido
	data := append(append([]byte{}, payload...), mustMarshal(t, tr)...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed para sig_count=0, veio %v", err)
	}
}

func TestParseTrailerEncryptedSemEncblock(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), mustMarshal(t, tr)...)

	// Liga flags.encrypted à força sem inserir ENCBLOCK.
	p := sigblockStart(t, data, tr.PayloadLen)
	data[p+4] |= flagEncrypted
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerBoundsHostis(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	base := append(append([]byte{}, payload...), mustMarshal(t, tr)...)
	p := sigblockStart(t, base, tr.PayloadLen)

	casos := []struct {
		nome string
		mut  func([]byte)
	}{
		{"alg_id_len estoura", func(d []byte) {
			// alg_id_len é o 1º byte após o header fixo (offset 46).
			d[p+46] = 0xFF
		}},
		{"sig_len estoura", func(d []byte) {
			// 1ª sig: alg_len(1)+"ML-DSA-65+Ed25519"(16) → sig_len em 46+17.
			binary.LittleEndian.PutUint32(d[p+46+17:], 0xFFFFFFFF)
		}},
		{"chain_len estoura", func(d []byte) {
			// sig_len em 46+17 = 4 bytes + sig(4) → chain_len em 46+17+4+4.
			binary.LittleEndian.PutUint32(d[p+46+17+4+4:], 0xFFFFFFFF)
		}},
		{"chain_json inválido", func(d []byte) {
			// sobrescreve 1º byte do chain_json por '!' — JSON inválido.
			d[p+46+17+4+4+4] = '!'
		}},
		{"sig_count acima das entradas", func(d []byte) {
			d[p+45] = 200
		}},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			d := append([]byte{}, base...)
			tc.mut(d)
			if _, err := ParseTrailer(d); !errors.Is(err, ErrMalformed) {
				t.Fatalf("esperava ErrMalformed, veio %v", err)
			}
		})
	}
}

func TestRoundTripMarshalParse(t *testing.T) {
	payload := []byte("payload original \x00\x01\x02")
	want := sampleTrailer(payload)
	want.Flags = 0x80 | flagEncrypted // bits arbitrários preservados
	want.Enc = &EncBlock{
		Algorithm: "ML-KEM-768+X25519",
		Envelope: &pqc.EncryptionEnvelope{
			Version:       1,
			Algorithm:     "ML-KEM-768+X25519",
			KEMCiphertext: "a2Vt",
			Nonce:         "bm9uY2U=",
			Ciphertext:    "Y2lwaGVy",
			CreatedAt:     "2026-12-04T00:00:00Z",
		},
	}
	data := append(append([]byte{}, payload...), mustMarshal(t, want)...)
	got, err := ParseTrailer(data)
	if err != nil {
		t.Fatalf("ParseTrailer: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip divergiu:\n got %+v\nwant %+v", got, want)
	}
}

func TestRoundTripSemEncblock(t *testing.T) {
	payload := []byte("abc")
	want := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), mustMarshal(t, want)...)
	got, err := ParseTrailer(data)
	if err != nil {
		t.Fatalf("ParseTrailer: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip divergiu:\n got %+v\nwant %+v", got, want)
	}
}

func TestExtractPayloadLegado(t *testing.T) {
	dir := t.TempDir()
	payload := []byte(`{"version":"1.0","code":[]}`)
	path := filepath.Join(dir, "legado.bytecode")
	if err := os.WriteFile(path, payload, 0644); err != nil {
		t.Fatal(err)
	}
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr != nil {
		t.Fatalf("trailer deveria ser nil, veio %+v", tr)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("payload divergiu")
	}
}

func TestExtractPayloadArquivoVazio(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vazio.bytecode")
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr != nil || len(got) != 0 {
		t.Fatalf("esperava payload vazio e trailer nil, veio %d bytes e %+v", len(got), tr)
	}
}

func TestExtractPayloadBytecodeAssinado(t *testing.T) {
	dir := t.TempDir()
	// Fixture realista: .bytecode é JSON; o loader precisa do payload puro.
	payload := []byte(`{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`)
	tr := sampleTrailer(payload)
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	got, parsed, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("payload extraído difere do original")
	}
	var bf map[string]any
	if err := json.Unmarshal(got, &bf); err != nil {
		t.Fatalf("payload extraído não é JSON válido: %v", err)
	}
	if parsed.PayloadLen != uint64(len(payload)) {
		t.Fatalf("PayloadLen %d, esperado %d", parsed.PayloadLen, len(payload))
	}
	if len(parsed.Sigs) != 2 {
		t.Fatalf("esperava 2 assinaturas, veio %d", len(parsed.Sigs))
	}
}

func TestExtractPayloadAdulterado(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("conteúdo original")
	tr := sampleTrailer(payload)
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 0xFF // adultera 1 byte do payload
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ExtractPayload(path); !errors.Is(err, ErrTampered) {
		t.Fatalf("esperava ErrTampered, veio %v", err)
	}
}

func TestExtractPayloadArquivoInexistente(t *testing.T) {
	if _, _, err := ExtractPayload(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Fatalf("esperava erro de leitura")
	}
}

func TestDigestSHA3(t *testing.T) {
	if got := Digest(nil); got != sha3.Sum256(nil) {
		t.Fatalf("Digest não é SHA3-256")
	}
}

func TestParseTrailerFlagsDesconhecidos(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	base := append(append([]byte{}, payload...), mustMarshal(t, tr)...)
	p := sigblockStart(t, base, tr.PayloadLen)

	for _, flag := range []byte{0x02, 0x40} {
		d := append([]byte{}, base...)
		d[p+4] = flag // bit1 e bit6 não existem no formato: fail-closed
		if _, err := ParseTrailer(d); !errors.Is(err, ErrMalformed) {
			t.Fatalf("flag 0x%02x: esperava ErrMalformed, veio %v", flag, err)
		}
	}

	// flagRequiresSig (bit7) é flag conhecido: aceito e preservado.
	tr.Flags = flagRequiresSig
	data := append(append([]byte{}, payload...), mustMarshal(t, tr)...)
	got, err := ParseTrailer(data)
	if err != nil {
		t.Fatalf("flagRequiresSig rejeitado: %v", err)
	}
	if got.Flags != flagRequiresSig {
		t.Fatalf("flags 0x%02x, esperado 0x%02x", got.Flags, flagRequiresSig)
	}
}

func TestMarshalTrailerGuardasOverflow(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)

	muitos := *tr
	muitos.Sigs = make([]SigEntry, 256)
	for i := range muitos.Sigs {
		muitos.Sigs[i] = SigEntry{Algorithm: "A", Signature: []byte{1}}
	}
	if _, err := marshalTrailer(&muitos); !errors.Is(err, ErrMalformed) {
		t.Fatalf("sig_count>255: esperava ErrMalformed, veio %v", err)
	}

	algLongo := *tr
	algLongo.Sigs = []SigEntry{{Algorithm: strings.Repeat("A", 256), Signature: []byte{1}}}
	if _, err := marshalTrailer(&algLongo); !errors.Is(err, ErrMalformed) {
		t.Fatalf("alg_id>255: esperava ErrMalformed, veio %v", err)
	}

	kemLongo := *tr
	kemLongo.Enc = &EncBlock{
		Algorithm: strings.Repeat("K", 256),
		Envelope:  &pqc.EncryptionEnvelope{Version: 1},
	}
	if _, err := marshalTrailer(&kemLongo); !errors.Is(err, ErrMalformed) {
		t.Fatalf("kem_alg>255: esperava ErrMalformed, veio %v", err)
	}
}

// buildRawSigblock monta um SIGBLOCK à mão (header fixo + sig_count=1 +
// entry crua) para exercitar caminhos que marshalTrailer nunca geraria.
func buildRawSigblock(flags byte, payloadLen uint64, entry []byte) []byte {
	sb := []byte{0, 0, 0, 0, flags}
	sb = append(sb, make([]byte, 32)...)
	var num [8]byte
	binary.LittleEndian.PutUint64(num[:], payloadLen)
	sb = append(sb, num[:]...)
	sb = append(sb, 1) // sig_count
	sb = append(sb, entry...)
	binary.LittleEndian.PutUint32(sb[:4], uint32(len(sb)))
	return sb
}

func rawEntry(alg string, sig, chainJSON []byte) []byte {
	e := []byte{byte(len(alg))}
	e = append(e, alg...)
	e = appendU32(e, uint32(len(sig)))
	e = append(e, sig...)
	e = appendU32(e, uint32(len(chainJSON)))
	e = append(e, chainJSON...)
	return e
}

func TestParseTrailerChainJSONComTrailing(t *testing.T) {
	payload := []byte("payload-123")
	chain := []byte(`[{"version":2,"id":"x","issuer":"a","subject":"s","subject_algorithm":"ML-DSA-65","subject_public_key":"eA==","not_before":"2026-01-01T00:00:00Z","not_after":"2027-01-01T00:00:00Z"}] null`)
	entry := rawEntry("A", []byte{1, 2}, chain)
	sb := buildRawSigblock(0, uint64(len(payload)), entry)
	data := append(append(append([]byte{}, payload...), sb...), TrailerMagic...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("chain_json com trailing data: esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerEnvelopeJSONComTrailing(t *testing.T) {
	payload := []byte("payload-123")
	envJSON := []byte(`{"version":1,"algorithm":"K","kem_ciphertext":"a2Vt","nonce":"bg==","ciphertext":"Yw==","created_at":"2026-12-04T00:00:00Z"} junk`)
	var eb []byte
	eb = append(eb, 0, 0, 0, 0)
	eb = append(eb, byte(len("K")))
	eb = append(eb, "K"...)
	eb = appendU32(eb, uint32(len(envJSON)))
	eb = append(eb, envJSON...)
	binary.LittleEndian.PutUint32(eb[:4], uint32(len(eb)))

	chain := []byte(`[]`)
	entry := rawEntry("A", []byte{1}, chain)
	sb := buildRawSigblock(flagEncrypted, uint64(len(payload)), entry)
	data := append(append(append(append([]byte{}, payload...), eb...), sb...), TrailerMagic...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("envelope_json com trailing data: esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerFalsoEmbutidoNoPayload(t *testing.T) {
	// Um trailer completo e válido embutido no payload nunca vence: não é
	// fixpoint (seu sigblock_len não aponta o bloco até o magic real) e,
	// mesmo que fosse, o trailer mais interno — adjacente ao magic — é
	// testado primeiro. Autenticidade é trabalho do Verify (Task 10).
	fake := &Trailer{
		Flags:         0,
		PayloadDigest: Digest([]byte("FALSO")),
		PayloadLen:    3,
		Sigs:          []SigEntry{{Algorithm: "FAKE", Signature: []byte{9}, Chain: sampleChain()[:1]}},
	}
	payload := append(append([]byte("início-"), mustMarshal(t, fake)...), []byte("-fim")...)

	real := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), mustMarshal(t, real)...)
	got, err := ParseTrailer(data)
	if err != nil {
		t.Fatalf("ParseTrailer: %v", err)
	}
	if got.PayloadLen != uint64(len(payload)) || got.PayloadDigest != real.PayloadDigest {
		t.Fatalf("parser devolveu trailer errado: len=%d digest=%x", got.PayloadLen, got.PayloadDigest)
	}

	// Variante: fixpoint forjado no fim do payload (u32 == tamanho até o
	// magic), com bloco inválido — a validação estrita o descarta e o
	// trailer real continua vencendo.
	sbReal := mustMarshal(t, real)
	payload2 := append([]byte{}, payload[:len(payload)-4]...)
	var num [4]byte
	binary.LittleEndian.PutUint32(num[:], uint32(len(sbReal)+4))
	payload2 = append(payload2, num[:]...)
	data2 := append(append([]byte{}, payload2...), sbReal...)
	got, err = ParseTrailer(data2)
	if err != nil {
		t.Fatalf("ParseTrailer com fixpoint forjado: %v", err)
	}
	if got.PayloadDigest != real.PayloadDigest {
		t.Fatalf("fixpoint forjado sequestrou o parse: %x", got.PayloadDigest)
	}
}
