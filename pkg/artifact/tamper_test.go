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

// tamper_test.go — matriz de adulteração (design §7): um artefato real
// assinado (payload .bytecode JSON + Sign via testSigner sobre a folha de
// uma cadeia folha→intermediário→raiz) é mutado byte a byte em cada região
// do trailer e a falha deve carregar a sentinela correta — adulteração de
// conteúdo (ErrTampered), autoria inválida (ErrBadSignature), formato
// (ErrMalformed) ou classificação legado (ErrUnsigned). A tabela cobre
// também os casos que hoje passam por classificação em vez de erro
// (magic removido, trailing após magic), documentando o comportamento
// real do parser.

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// tamperOffsets calcula os offsets absolutos dos campos do SIGBLOCK num
// artefato sem ENCBLOCK assinado com UMA SigEntry Ed25519 (alg_len=7,
// sig=64 bytes). A fixture é conferida no setup — se o layout mudar o
// teste quebra na preparação, não no assert.
type tamperOffsets struct {
	payloadLen int
	sigblock   int // início do SIGBLOCK (== payloadLen sem ENCBLOCK)
	flags      int // sigblock+4
	digest     int // sigblock+5 (32 bytes)
	sigCount   int // sigblock+45
	algID      int // 1º byte do alg_id
	sig        int // 1º byte da assinatura
	sigLen     int // campo u32 antes da assinatura
	chainLen   int // campo u32 antes do chain_json
	chainJSON  int // 1º byte do chain_json
	magic      int // início do magic
}

// tamperFixture grava um artefato .bytecode assinado por uma folha real e
// devolve os bytes crus, os offsets dos campos e o trust store que aceita
// a cadeia. A assinatura é Ed25519 (rápida) sobre uma cadeia completa —
// Verify exercita o pipeline inteiro (digest → sig → chain).
func tamperFixture(t *testing.T, dir string) ([]byte, *tamperOffsets, *trust.Store) {
	t.Helper()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte(`{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`)
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	tr, err := ParseTrailer(raw)
	if err != nil {
		t.Fatalf("fixture não parseia: %v", err)
	}
	if len(tr.Sigs) != 1 || tr.Sigs[0].Algorithm != "Ed25519" || len(tr.Sigs[0].Signature) != 64 {
		t.Fatalf("fixture fora do layout esperado: %+v", tr.Sigs)
	}
	p := int(tr.PayloadLen)
	o := &tamperOffsets{
		payloadLen: p,
		sigblock:   p,
		flags:      p + 4,
		digest:     p + 5,
		sigCount:   p + 45,
		algID:      p + 47,             // alg_len em p+46
		sigLen:     p + 47 + 7,         // alg "Ed25519" = 7 bytes
		sig:        p + 47 + 7 + 4,     // sig_len u32 + 64 bytes de sig
		chainLen:   p + 47 + 7 + 4 + 64, // após a assinatura
		chainJSON:  p + 47 + 7 + 4 + 64 + 4,
		magic:      len(raw) - len(TrailerMagic),
	}
	// Confere o cálculo de offsets contra os bytes reais do arquivo.
	if string(raw[o.algID:o.algID+7]) != "Ed25519" {
		t.Fatalf("alg_id não está no offset calculado: %q", raw[o.algID:o.algID+7])
	}
	if binary.LittleEndian.Uint32(raw[o.sigLen:]) != 64 {
		t.Fatalf("sig_len no offset calculado != 64")
	}
	if string(raw[o.magic:]) != TrailerMagic {
		t.Fatalf("magic não está no offset calculado")
	}
	return raw, o, verifyStore(rootKP)
}

// tamperVerify regrava data num arquivo novo e roda o Verify completo.
// Casos que esperam "carrega" verificam o resultado; os demais conferem a
// sentinela via errors.Is.
func tamperVerify(t *testing.T, dir, name string, data []byte, store *trust.Store, want error) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	res, payload, err := Verify(path, store, nil, verifyBase)
	if want == nil {
		if err != nil {
			t.Fatalf("esperava verificação OK, veio %v", err)
		}
		if res == nil || payload == nil {
			t.Fatalf("verificação OK deve devolver resultado e payload")
		}
		return
	}
	if !errors.Is(err, want) {
		t.Fatalf("esperava %v, veio %v", want, err)
	}
	if res != nil || payload != nil {
		t.Fatalf("erro %v não pode devolver payload/resultado", want)
	}
}

func TestTamperMatrix(t *testing.T) {
	dir := t.TempDir()
	raw, o, store := tamperFixture(t, dir)

	// Sanidade da fixture: o artefato íntegro verifica.
	t.Run("íntegro verifica", func(t *testing.T) {
		tamperVerify(t, dir, "integro.bytecode", raw, store, nil)
	})

	casos := []struct {
		nome   string
		mutate func(d []byte)
		want   error
	}{
		{"flip byte no payload", func(d []byte) {
			d[0] ^= 0xFF
		}, ErrTampered},
		{"flip byte no payload_digest", func(d []byte) {
			d[o.digest] ^= 0xFF
		}, ErrTampered},
		{"flip byte no payload_len", func(d []byte) {
			// payload_len diverge do tamanho real → ErrMalformed no parser
			// (o digest nem chega a ser conferido — o parser rejeita).
			d[o.sigblock+37] ^= 0xFF
		}, ErrMalformed},
		{"flip byte numa assinatura", func(d []byte) {
			d[o.sig+10] ^= 0xFF
		}, ErrBadSignature},
		{"flip byte no alg_id", func(d []byte) {
			// "Ed25519" → "Ed2551X": alg não é mais o da folha → a entrada
			// de assinatura morre no check explícito → ErrBadSignature.
			d[o.algID+6] ^= 0xFF
		}, ErrBadSignature},
		{"flip byte no sigblock_len", func(d []byte) {
			d[o.sigblock] ^= 0xFF
		}, ErrMalformed},
		{"flip byte no alg_len", func(d []byte) {
			d[o.algID-1] ^= 0xFF
		}, ErrMalformed},
		{"flip byte no sig_len", func(d []byte) {
			d[o.sigLen] ^= 0xFF
		}, ErrMalformed},
		{"flip byte no chain_len", func(d []byte) {
			d[o.chainLen] ^= 0xFF
		}, ErrMalformed},
		{"ligar flags.encrypted sem ENCBLOCK", func(d []byte) {
			// bit0 set → o parser espera ENCBLOCK entre payload_len e o
			// SIGBLOCK; a região tem 0 bytes < 4 → rejeitado como
			// ErrMalformed (a assinatura nem é consultada — divergência de
			// contextDigest só seria observável se o trailer ainda
			// parseasse).
			d[o.flags] |= flagEncrypted
		}, ErrMalformed},
		{"sig_count incrementado", func(d []byte) {
			d[o.sigCount]++
		}, ErrMalformed},
		{"sig_count zerado", func(d []byte) {
			// sig_count=0 sem flags.encrypted não é trailer válido.
			d[o.sigCount] = 0
		}, ErrMalformed},
		{"chain_json corrompido", func(d []byte) {
			d[o.chainJSON] = '!'
		}, ErrMalformed},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			d := append([]byte{}, raw...)
			tc.mutate(d)
			tamperVerify(t, dir, "mut.bytecode", d, store, tc.want)
		})
	}

	// Cortes e extensões de arquivo — operam no tamanho, não num byte.
	t.Run("truncar arquivo no meio do trailer", func(t *testing.T) {
		// Remove os 3 últimos bytes do magic: o arquivo termina em
		// "XPOLIOSI" — prefixo do magic ≥ minMagicPrefix → ErrMalformed.
		d := raw[:len(raw)-3]
		tamperVerify(t, dir, "trunc-magic.bytecode", d, store, ErrMalformed)
	})

	t.Run("truncar arquivo dentro do SIGBLOCK", func(t *testing.T) {
		// Corte mais profundo: magic inteiro + parte do trailer somem. O
		// fim do arquivo cai em bytes arbitrários do chain_json — sem
		// magic nem prefixo de magic, o arquivo é classificado legado v0
		// (ErrUnsigned). Comportamento real e esperado do formato: um
		// trailer só é detectável pelo magic no EOF; sem ele não há como
		// distinguir "trailer cortado além do magic" de "artefato v0".
		d := raw[:o.magic-5]
		if _, err := ParseTrailer(d); !errors.Is(err, ErrUnsigned) {
			t.Fatalf("corte dentro do SIGBLOCK: esperava ErrUnsigned, veio %v", err)
		}
		// Sob política deny o loader ainda fecha a porta; sob warn-allow
		// carrega como legado — a classificação é a mesma, a política decide.
		storeDeny := trust.DefaultStore()
		storeDeny.Policy.Unsigned = trust.UnsignedDeny
		tamperVerify(t, dir, "trunc-deep.bytecode", d, storeDeny, ErrUnsigned)
	})

	t.Run("append de bytes após o magic", func(t *testing.T) {
		// COMPORTAMENTO REAL (gap de spec): o parser ancora no sufixo do
		// arquivo — bytes após o magic removem o trailer de vista e o
		// artefato assinado é rebaixado a legado v0 (ErrUnsigned). Sob
		// warn-allow carrega como unsigned; a mitigação é policy=deny.
		// NÃO é ErrMalformed — não há detecção de trailing data no
		// formato v1. Documentado em docs como limitação do trailer ancorado.
		d := append(append([]byte{}, raw...), 0xDE, 0xAD, 0xBE, 0xEF)
		if _, err := ParseTrailer(d); !errors.Is(err, ErrUnsigned) {
			t.Fatalf("append após magic: esperava ErrUnsigned, veio %v", err)
		}
		storeDeny := trust.DefaultStore()
		storeDeny.Policy.Unsigned = trust.UnsignedDeny
		tamperVerify(t, dir, "appended.bytecode", d, storeDeny, ErrUnsigned)
	})

	t.Run("append de bytes terminando em novo magic", func(t *testing.T) {
		// Trailing que termina num segundo magic: o parser ancora nele,
		// o fixpoint do SIGBLOCK original não fecha mais (o end mudou) e
		// nenhum candidato válido existe → ErrMalformed.
		d := append(append([]byte{}, raw...), 'X', 'Y')
		d = append(d, TrailerMagic...)
		tamperVerify(t, dir, "appended-magic.bytecode", d, store, ErrMalformed)
	})

	t.Run("remover o magic", func(t *testing.T) {
		// Strip do magic: trailer vira bytes de payload — classificação
		// legado (ErrUnsigned no parser). A política unsigned decide:
		// deny rejeita com ErrUnsigned; warn-allow carrega (downgrade
		// possível — comportamento de compatibilidade do spec §6, não
		// um bug: sem magic não há trailer a honrar).
		d := raw[:o.magic]
		storeDeny := trust.DefaultStore()
		storeDeny.Policy.Unsigned = trust.UnsignedDeny
		tamperVerify(t, dir, "nomagic-deny.bytecode", d, storeDeny, ErrUnsigned)

		path := filepath.Join(dir, "nomagic-warn.bytecode")
		if err := os.WriteFile(path, d, 0o644); err != nil {
			t.Fatal(err)
		}
		res, payload, err := Verify(path, trust.DefaultStore(), nil, verifyBase)
		if err != nil {
			t.Fatalf("warn-allow: esperava aceitar, veio %v", err)
		}
		if !res.Unsigned {
			t.Fatalf("artefato sem magic deveria ser reportado como unsigned")
		}
		if !reflect.DeepEqual(payload, d) {
			t.Fatalf("payload legado deveria ser o arquivo inteiro")
		}
	})

	t.Run("trocar alg_id por outro suportado", func(t *testing.T) {
		// SigEntry passa a declarar "ML-DSA-44" (algoritmo suportado,
		// tamanho diferente → rebuild do trailer). A sig continua sendo
		// Ed25519 válida sobre o mesmo objeto — quem falha é o binding
		// alg_declarado × subject_algorithm da folha → ErrBadSignature.
		tr, err := ParseTrailer(raw)
		if err != nil {
			t.Fatal(err)
		}
		mut := *tr
		mut.Sigs = append([]SigEntry{}, tr.Sigs...)
		mut.Sigs[0].Algorithm = "ML-DSA-44"
		payload := raw[:o.payloadLen]
		bad := marshalToFile(t, dir, "alg-swap.bytecode", payload, &mut)
		res, pl, err := Verify(bad, store, nil, verifyBase)
		requireVerifyErr(t, err, ErrBadSignature)
		if res != nil || pl != nil {
			t.Fatalf("erro não pode devolver payload/resultado")
		}
	})

	t.Run("ENCBLOCK strip em artefato cifrado e assinado", func(t *testing.T) {
		// Cobertura já existe (TestVerifyStripEncblockEFlag); mantida na
		// matriz para registro completo: strip do ENCBLOCK + flag num
		// artefato cifrado+assinado diverge o contextDigest → ErrBadSignature.
		chain2, rootKP2, _, leafKP2 := buildVerifyChain(t)
		payload := []byte("bytecode secreto")
		encPath := writeLegacy(t, dir, "enc.bytecode", payload, 0o644)
		d := newTestDecrypter(t, testKEMAlg)
		if err := Encrypt(encPath, d.Algorithm(), d.Public()); err != nil {
			t.Fatalf("Encrypt: %v", err)
		}
		if err := Sign(encPath, &testSigner{leafKP2}, chain2, SignOptions{}); err != nil {
			t.Fatalf("Sign: %v", err)
		}
		ct, tr, err := ExtractPayload(encPath)
		if err != nil {
			t.Fatalf("ExtractPayload: %v", err)
		}
		stripped := *tr
		stripped.Enc = nil // marshalTrailer desliga flags.encrypted
		bad := marshalToFile(t, dir, "enc-strip.bytecode", ct, &stripped)
		if _, _, err := Verify(bad, verifyStore(rootKP2), nil, verifyBase); !errors.Is(err, ErrBadSignature) {
			t.Fatalf("strip ENCBLOCK: esperava ErrBadSignature, veio %v", err)
		}
	})
}

// TestTamperFlipComponentesSeparadamente é o item "flip em componente trad
// e PQ do trailer separadamente" da matriz §7: numa assinatura composite
// ML-DSA-65+Ed25519, adulterar só a parte tradicional (prefixo Ed25519, 64
// bytes) ou só a parte PQ (sufixo ML-DSA-65) deve falhar em
// ErrBadSignature — composite é conjuntivo.
func TestTamperFlipComponentesSeparadamente(t *testing.T) {
	dir := t.TempDir()
	rootKP, err := pqc.GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	interKP, err := pqc.GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	leafKP, err := pqc.GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	nb := verifyBase.Add(-time.Hour)
	root := verifyIssue(t, rootKP, "CN=raiz-comp", rootKP.Public, nb, verifyTTL)
	inter := verifyIssue(t, rootKP, "CN=inter-comp", interKP.Public, nb, verifyTTL)
	leaf := verifyIssue(t, interKP, "CN=folha-comp", leafKP.Public, nb, verifyTTL)
	chain := []*pqc.Certificate{leaf, inter, root}

	payload := []byte("payload composite")
	path := signedArtifact(t, dir, "comp.bytecode", payload, leafKP, chain)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := ParseTrailer(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Sigs) != 1 || len(tr.Sigs[0].Signature) != 64+3309 {
		t.Fatalf("fixture: sig composite com %d bytes, esperado %d",
			len(tr.Sigs[0].Signature), 64+3309)
	}
	// Offset da sig dentro do arquivo: sigblock@payloadLen, header 46 +
	// alg_len(1) + "ML-DSA-65+Ed25519"(17) + sig_len(4).
	sigOff := tr.PayloadLen + 46 + 1 + 17 + 4
	store := verifyStore(rootKP)

	t.Run("componente Ed25519", func(t *testing.T) {
		d := append([]byte{}, raw...)
		d[sigOff] ^= 0xFF // 1º byte = Ed25519 (componente trad vem primeiro)
		tamperVerify(t, dir, "flip-trad.bytecode", d, store, ErrBadSignature)
	})
	t.Run("componente ML-DSA-65", func(t *testing.T) {
		d := append([]byte{}, raw...)
		d[sigOff+64+100] ^= 0xFF // após os 64 bytes Ed25519 → parte ML-DSA
		tamperVerify(t, dir, "flip-pq.bytecode", d, store, ErrBadSignature)
	})
}
