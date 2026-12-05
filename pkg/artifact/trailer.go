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

// Package artifact define o container de artefato X-Polio: o payload
// compilado (ex. .bytecode, que é JSON) seguido de um trailer binário
// versionado — ENCBLOCK opcional, SIGBLOCK e o magic "XPOLIOSIG\x01" no EOF.
//
// O trailer não altera a posição do payload: artefatos legados v0 (sem magic)
// continuam carregáveis, e ExtractPayload devolve apenas a região do payload
// para que json.Unmarshal não seja corrompido pelos bytes do trailer.
//
// Layout do arquivo (todos os inteiros little-endian):
//
//	payload … | ENCBLOCK? | SIGBLOCK | "XPOLIOSIG\x01" (magic, 10 bytes, EOF)
//
//	SIGBLOCK v1:
//	  uint32 sigblock_len        # tamanho total do SIGBLOCK, incluindo este campo
//	  uint8  flags               # bit0: encrypted (ENCBLOCK presente)
//	  uint8[32] payload_digest   # SHA3-256(payload)
//	  uint64 payload_len         # bytes do payload
//	  uint8  sig_count           # N assinaturas (>= 1; 0 só com flags.encrypted —
//	                             # artefato cifrado aguardando assinatura)
//	  por sig i:
//	    uint8  alg_id_len | alg_id bytes         # ex. "ML-DSA-65+Ed25519"
//	    uint32 sig_len | sig bytes
//	    uint32 chain_len | chain_json bytes      # []pqc.Certificate, folha→raiz
//
//	ENCBLOCK (somente se flags.encrypted, imediatamente antes do SIGBLOCK):
//	  uint32 encblock_len        # tamanho total do ENCBLOCK, incluindo este campo
//	  uint8  kem_alg_len | kem_alg bytes
//	  uint32 envelope_len | envelope_json bytes  # pqc.EncryptionEnvelope com
//	                             # ciphertext detacado ("") — o corpo cifrado
//	                             # é a própria região de payload (Task 12)
//
// O objeto coberto por cada assinatura é
// signaturePayload(alg, payload_digest, contextDigest): domínio +
// algoritmo + digest do payload + contextDigest — SHA3-256 dos flags
// efetivos concatenados aos bytes canônicos do ENCBLOCK. Flags e ENCBLOCK
// são portanto vinculados pela sig: strip do ENCBLOCK ou de um flag num
// artefato assinado invalida a verificação (ErrBadSignature).
//
// O parser ancora no magic do EOF e caminha de trás pra frente: sigblock_len
// é o primeiro campo do bloco, logo o início do SIGBLOCK é um fixpoint — o
// offset p onde uint32(data[p:p+4]) == (fim_do_sigblock - p). Cada candidato
// é validado estritamente (consumo exato do bloco + consistência de
// payload_len/ENCBLOCK); o mais interno que valida é o trailer real.
package artifact

import (
	"bytes"
	"crypto/sha3"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"

	"github.com/advpl/compiler/pkg/pqc"
)

const (
	// TrailerMagic é o sufixo fixo que identifica um artefato assinado.
	// O byte \x01 final é a versão do trailer (trailerVersion).
	TrailerMagic = "XPOLIOSIG\x01"

	trailerVersion = 1

	// flagEncrypted indica payload cifrado e presença de ENCBLOCK.
	flagEncrypted = 1 << 0
	// flagRequiresSig é reservado para Sign marcar artefatos que exigem
	// assinatura válida na política do loader (bit7).
	flagRequiresSig = 1 << 7

	// minSigblockLen é o SIGBLOCK mínimo possível: sigblock_len(4) +
	// flags(1) + digest(32) + payload_len(8) + sig_count(1).
	minSigblockLen = 4 + 1 + 32 + 8 + 1

	// minMagicPrefix é o menor sufixo do arquivo igual a um prefixo do
	// magic que classifica o arquivo como "magic truncado" (ErrMalformed)
	// em vez de unsigned. "XPOL" (4 bytes) já é evidência suficiente; um
	// payload legítimo que termine em 'X' isolada não deve ser rejeitado.
	minMagicPrefix = 4
)

// SigEntry é uma assinatura do digest do payload, com a cadeia de
// certificados do signatário embutida como transporte (folha→raiz). A raiz
// confiável nunca sai daqui — vem do trust store local na verificação.
type SigEntry struct {
	Algorithm string
	Signature []byte
	Chain     []*pqc.Certificate
}

// EncBlock carrega o contexto de decifragem do payload cifrado (envelope
// produzido por pqc.Seal, com o ciphertext detacado — o corpo AEAD é a
// própria região de payload). Presente apenas quando flags.encrypted está
// set.
type EncBlock struct {
	Algorithm string
	Envelope  *pqc.EncryptionEnvelope
}

// Trailer é o SIGBLOCK parseado.
type Trailer struct {
	Flags         uint8
	PayloadDigest [32]byte
	PayloadLen    uint64
	Sigs          []SigEntry
	Enc           *EncBlock
}

// Digest devolve SHA3-256(data) — o digest gravado no trailer.
func Digest(data []byte) [32]byte {
	return sha3.Sum256(data)
}

// ParseTrailer localiza e parseia o trailer no conteúdo completo do arquivo.
//
// Retorna ErrUnsigned (classificação, não falha fatal) quando o magic está
// ausente, e ErrMalformed quando o magic existe — ou parece truncado — mas o
// SIGBLOCK/ENCBLOCK não valida. Parser adversarial: todo slice é precedido
// de bounds check e cada campo de comprimento é conferido contra o restante.
func ParseTrailer(data []byte) (*Trailer, error) {
	const magicLen = len(TrailerMagic)
	if len(data) < magicLen || !bytes.Equal(data[len(data)-magicLen:], []byte(TrailerMagic)) {
		if hasTruncatedMagic(data) {
			return nil, fmt.Errorf("%w: magic truncado no fim do arquivo", ErrMalformed)
		}
		return nil, ErrUnsigned
	}
	end := len(data) - magicLen // offset onde o SIGBLOCK termina

	// sigblock_len é o 1º campo do SIGBLOCK: o início p satisfaz
	// uint32(data[p:p+4]) == end-p. Varremos de trás pra frente para achar
	// o candidato mais interno (o trailer real é sempre o mais próximo do
	// magic); validação estrita elimina falsos positivos.
	for p := end - minSigblockLen; p >= 0; p-- {
		l := end - p
		if l > math.MaxUint32 {
			continue
		}
		if binary.LittleEndian.Uint32(data[p:p+4]) != uint32(l) {
			continue
		}
		if t, ok := parseSigblock(data, p, end); ok {
			return t, nil
		}
	}
	return nil, fmt.Errorf("%w: SIGBLOCK inexistente ou inconsistente", ErrMalformed)
}

// hasTruncatedMagic detecta arquivo terminando em prefixo do magic com 4+
// bytes — evidência de trailer cortado (ErrMalformed), não de artefato v0.
func hasTruncatedMagic(data []byte) bool {
	const magicLen = len(TrailerMagic)
	n := len(data)
	if n > magicLen-1 {
		n = magicLen - 1
	}
	for k := n; k >= minMagicPrefix; k-- {
		if bytes.Equal(data[len(data)-k:], []byte(TrailerMagic[:k])) {
			return true
		}
	}
	return false
}

// parseSigblock valida estritamente o SIGBLOCK em data[p:end] e o ENCBLOCK
// quando flags.encrypted. Retorna ok=false em qualquer inconsistência — o
// chamador (fixpoint scan) trata como "candidato inválido, tentar o próximo".
func parseSigblock(data []byte, p, end int) (*Trailer, bool) {
	b := data[p:end]
	l := len(b) // == sigblock_len, já conferido pelo fixpoint

	flags := b[4]
	if flags&^(flagEncrypted|flagRequiresSig) != 0 {
		return nil, false // flags desconhecidos: fail-closed, como DisallowUnknownFields
	}
	var digest [32]byte
	copy(digest[:], b[5:37])
	payloadLen := binary.LittleEndian.Uint64(b[37:45])
	sigCount := int(b[45])
	if sigCount == 0 && flags&flagEncrypted == 0 {
		// Trailer sem assinatura não faz sentido — EXCETO o artefato
		// cifrado ainda não assinado (Encrypt, Task 12): o ENCBLOCK só
		// existe dentro de um trailer, então o estágio intermediário
		// encrypt→sign carrega sig_count=0 legitimamente.
		return nil, false
	}

	pos := 46
	sigs := make([]SigEntry, 0, sigCount)
	for i := 0; i < sigCount; i++ {
		var e SigEntry
		if pos+1 > l {
			return nil, false
		}
		algLen := int(b[pos])
		pos++
		if algLen == 0 || algLen > l-pos {
			return nil, false
		}
		e.Algorithm = string(b[pos : pos+algLen])
		pos += algLen

		if pos+4 > l {
			return nil, false
		}
		sigLen := binary.LittleEndian.Uint32(b[pos : pos+4])
		pos += 4
		if uint64(sigLen) > uint64(l-pos) {
			return nil, false
		}
		e.Signature = append([]byte{}, b[pos:pos+int(sigLen)]...)
		pos += int(sigLen)

		if pos+4 > l {
			return nil, false
		}
		chainLen := binary.LittleEndian.Uint32(b[pos : pos+4])
		pos += 4
		if uint64(chainLen) > uint64(l-pos) {
			return nil, false
		}
		chainJSON := b[pos : pos+int(chainLen)]
		pos += int(chainLen)

		// Decodificação estrita: campos desconhecidos indicam certificado
		// de versão futura — fail-closed, coerente com pkg/trust.
		dec := json.NewDecoder(bytes.NewReader(chainJSON))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&e.Chain); err != nil {
			return nil, false
		}
		if dec.More() {
			return nil, false // trailing data após o JSON da cadeia
		}
		sigs = append(sigs, e)
	}
	if pos != l {
		return nil, false // bytes sobrando no SIGBLOCK
	}

	t := &Trailer{
		Flags:         flags,
		PayloadDigest: digest,
		PayloadLen:    payloadLen,
		Sigs:          sigs,
	}
	if flags&flagEncrypted != 0 {
		// ENCBLOCK ocupa [payload_len, p): payload cifrado | ENCBLOCK | SIGBLOCK.
		if payloadLen > uint64(p) || uint64(p)-payloadLen < 4 {
			return nil, false
		}
		enc, ok := parseEncBlock(data[int(payloadLen):p])
		if !ok {
			return nil, false
		}
		t.Enc = enc
	} else if payloadLen != uint64(p) {
		return nil, false // payload_len divergente do tamanho real
	}
	return t, true
}

// parseEncBlock valida o ENCBLOCK em b, consumindo todos os bytes:
// encblock_len | kem_alg_len | kem_alg | envelope_len | envelope_json.
func parseEncBlock(b []byte) (*EncBlock, bool) {
	l := len(b)
	if uint64(binary.LittleEndian.Uint32(b[:4])) != uint64(l) {
		return nil, false // encblock_len inconsistente com o tamanho real
	}
	pos := 4
	if pos+1 > l {
		return nil, false
	}
	algLen := int(b[pos])
	pos++
	if algLen == 0 || algLen > l-pos {
		return nil, false
	}
	enc := &EncBlock{Algorithm: string(b[pos : pos+algLen])}
	pos += algLen

	if pos+4 > l {
		return nil, false
	}
	envLen := binary.LittleEndian.Uint32(b[pos : pos+4])
	pos += 4
	if uint64(envLen) > uint64(l-pos) {
		return nil, false
	}
	envJSON := b[pos : pos+int(envLen)]
	pos += int(envLen)
	if pos != l {
		return nil, false
	}
	env := &pqc.EncryptionEnvelope{}
	dec := json.NewDecoder(bytes.NewReader(envJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(env); err != nil {
		return nil, false
	}
	if dec.More() {
		return nil, false // trailing data após o JSON do envelope
	}
	enc.Envelope = env
	return enc, true
}

// ExtractPayload lê o arquivo e devolve apenas a região do payload — o
// trailer binário corromperia json.Unmarshal no .bytecode (que é JSON).
//
// Sem magic: devolve o arquivo inteiro e trailer nil (legado v0). Com magic:
// payload = data[:payload_len] e o trailer parseado; o digest SHA3-256 do
// payload é conferido — divergência é ErrTampered (adulteração), não
// ErrMalformed (formato). O payload devolvido compartilha o backing array do
// arquivo lido; não o modifique.
//
// NOTA DE SEGURANÇA: este pacote verifica apenas FORMATO e digest. A
// autenticidade do trailer vem exclusivamente da verificação de assinaturas
// (Verify, Task 10): um SIGBLOCK forjado embutido no arquivo pode sequestrar
// o parse, mas nunca passa na verificação criptográfica. Não confie em
// Trailer.Sigs antes de Verify.
func ExtractPayload(path string) (payload []byte, trailer *Trailer, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	trailer, err = ParseTrailer(data)
	if errors.Is(err, ErrUnsigned) {
		return data, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	payload = data[:int(trailer.PayloadLen)] // PayloadLen <= len(data) garantido pelo parser
	if Digest(payload) != trailer.PayloadDigest {
		return nil, nil, fmt.Errorf("%w", ErrTampered)
	}
	return payload, trailer, nil
}

// marshalTrailer serializa ENCBLOCK? + SIGBLOCK + magic, na ordem do layout.
// Determinístico: usado por Sign (Task 9) para carimbar o trailer e pelos
// testes para gerar fixtures. Se t.Enc != nil, o bit flags.encrypted é
// ligado; se t.Enc == nil, é desligado — marshal nunca emite flag órfão.
// Falha (ErrMalformed) se algum campo exceder o espaço do seu campo de
// comprimento (u8 para sig_count/alg_id/kem_alg, u32 para sig/JSON) ou se a
// serialização JSON de chain/envelope falhar.
func marshalTrailer(t *Trailer) ([]byte, error) {
	if len(t.Sigs) > 255 {
		return nil, fmt.Errorf("%w: sig_count %d excede 255", ErrMalformed, len(t.Sigs))
	}
	flags := effectiveFlags(t)

	var sb []byte
	sb = append(sb, 0, 0, 0, 0) // sigblock_len, preenchido ao final
	sb = append(sb, flags)
	sb = append(sb, t.PayloadDigest[:]...)
	var num [8]byte
	binary.LittleEndian.PutUint64(num[:], t.PayloadLen)
	sb = append(sb, num[:]...)
	sb = append(sb, byte(len(t.Sigs)))
	for _, s := range t.Sigs {
		if len(s.Algorithm) > 255 {
			return nil, fmt.Errorf("%w: alg_id de %d bytes excede 255", ErrMalformed, len(s.Algorithm))
		}
		if len(s.Signature) > math.MaxUint32 {
			return nil, fmt.Errorf("%w: assinatura de %d bytes excede uint32", ErrMalformed, len(s.Signature))
		}
		sb = append(sb, byte(len(s.Algorithm)))
		sb = append(sb, s.Algorithm...)
		sb = appendU32(sb, uint32(len(s.Signature)))
		sb = append(sb, s.Signature...)
		chain := s.Chain
		if len(chain) == 0 {
			chain = []*pqc.Certificate{} // serializa "[]" e não "null"
		}
		chainJSON, err := json.Marshal(chain)
		if err != nil {
			return nil, fmt.Errorf("%w: cadeia não serializável: %v", ErrMalformed, err)
		}
		if len(chainJSON) > math.MaxUint32 {
			return nil, fmt.Errorf("%w: cadeia JSON de %d bytes excede uint32", ErrMalformed, len(chainJSON))
		}
		sb = appendU32(sb, uint32(len(chainJSON)))
		sb = append(sb, chainJSON...)
	}
	binary.LittleEndian.PutUint32(sb[:4], uint32(len(sb)))

	var out []byte
	if t.Enc != nil {
		eb, err := marshalEncBlock(t.Enc)
		if err != nil {
			return nil, err
		}
		out = eb
	}
	out = append(out, sb...)
	out = append(out, TrailerMagic...)
	return out, nil
}

// marshalEncBlock serializa o ENCBLOCK na forma canônica gravada no
// arquivo: encblock_len | kem_alg_len | kem_alg | envelope_len |
// envelope_json. Determinístico — json.Marshal de struct fixa produz
// sempre os mesmos bytes para o mesmo Envelope. É a fonte única dos
// "bytes canônicos do ENCBLOCK" usados por marshalTrailer e por
// contextDigest (vínculo da assinatura ao contexto de decifragem).
// Falha (ErrMalformed) se algum campo exceder seu campo de comprimento
// (u8 para kem_alg, u32 para envelope_json) ou se o envelope não
// serializar.
func marshalEncBlock(e *EncBlock) ([]byte, error) {
	if len(e.Algorithm) > 255 {
		return nil, fmt.Errorf("%w: kem_alg de %d bytes excede 255", ErrMalformed, len(e.Algorithm))
	}
	envJSON, err := json.Marshal(e.Envelope)
	if err != nil {
		return nil, fmt.Errorf("%w: envelope não serializável: %v", ErrMalformed, err)
	}
	if len(envJSON) > math.MaxUint32 {
		return nil, fmt.Errorf("%w: envelope JSON de %d bytes excede uint32", ErrMalformed, len(envJSON))
	}
	var eb []byte
	eb = append(eb, 0, 0, 0, 0) // encblock_len, preenchido ao final
	eb = append(eb, byte(len(e.Algorithm)))
	eb = append(eb, e.Algorithm...)
	eb = appendU32(eb, uint32(len(envJSON)))
	eb = append(eb, envJSON...)
	binary.LittleEndian.PutUint32(eb[:4], uint32(len(eb)))
	return eb, nil
}

// effectiveFlags são os flags efetivos de t no wire: bit0 não é campo
// independente — é derivado de Enc != nil (marshalTrailer o liga/desliga
// sempre). contextDigest e marshalTrailer usam a mesma derivação para
// que o objeto assinado cubra exatamente os flags gravados.
func effectiveFlags(t *Trailer) uint8 {
	flags := t.Flags
	if t.Enc != nil {
		flags |= flagEncrypted
	} else {
		flags &^= flagEncrypted
	}
	return flags
}

// contextDigest é o segundo bloco coberto pela assinatura do trailer:
// SHA3-256( flags_efetivos || ENCBLOCK_canônico ). Vincula a assinatura ao
// contexto do trailer — flags (requires_sig, encrypted) e o ENCBLOCK
// inteiro (kem_alg, kem_ciphertext, nonce, metadados do envelope). Sem
// ele, um atacante poderia strip o ENCBLOCK ou desligar flags de um
// artefato assinado mantendo a sig válida sobre o digest do payload: o
// trailer v1 assina contexto, não só conteúdo.
//
// Os bytes digeridos são os canônicos RE-SERIALIZADOS (marshalEncBlock),
// não os crus do arquivo — o marshal é determinístico e todos os campos
// de EncryptionEnvelope sobrevivem ao round-trip parse→marshal, então
// divergência de contexto (flag virado, ENCBLOCK trocado ou assinado em
// forma não-canônica) invalida a assinatura. Com t.Enc == nil o ENCBLOCK
// contribui bytes vazios (digest de flags apenas).
func contextDigest(t *Trailer) ([32]byte, error) {
	var encBytes []byte
	if t.Enc != nil {
		b, err := marshalEncBlock(t.Enc)
		if err != nil {
			return [32]byte{}, err
		}
		encBytes = b
	}
	return sha3.Sum256(append([]byte{effectiveFlags(t)}, encBytes...)), nil
}

func appendU32(b []byte, v uint32) []byte {
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], v)
	return append(b, n[:]...)
}
