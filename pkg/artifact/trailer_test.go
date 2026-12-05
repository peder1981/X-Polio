package artifact

import (
	"crypto/sha3"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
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
	if err := os.WriteFile(path, append(append([]byte{}, payload...), marshalTrailer(tr)...), 0644); err != nil {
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
	data := append(append([]byte{}, payload...), marshalTrailer(tr)...)

	p := sigblockStart(t, data, tr.PayloadLen)
	data[p] ^= 0xFF // corrompe o byte baixo de sigblock_len
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed, veio %v", err)
	}
}

func TestParseTrailerPayloadLenDivergente(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), marshalTrailer(tr)...)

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
	data := append(append([]byte{}, payload...), marshalTrailer(tr)...)
	if _, err := ParseTrailer(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed para sig_count=0, veio %v", err)
	}
}

func TestParseTrailerEncryptedSemEncblock(t *testing.T) {
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	data := append(append([]byte{}, payload...), marshalTrailer(tr)...)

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
	base := append(append([]byte{}, payload...), marshalTrailer(tr)...)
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
	data := append(append([]byte{}, payload...), marshalTrailer(want)...)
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
	data := append(append([]byte{}, payload...), marshalTrailer(want)...)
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
