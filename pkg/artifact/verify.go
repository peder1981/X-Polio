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
	"encoding/base64"
	"fmt"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// SignerInfo descreve uma assinatura que verificou: algoritmo declarado no
// SigEntry, fingerprint canônico da chave do signatário (mesmo formato de
// Certificate.Issuer e das roots do trust store) e o subject da folha da
// cadeia. Fingerprint é o identificador estável para logs e auditoria —
// Subject é display, não identidade.
type SignerInfo struct {
	Algorithm   string
	Fingerprint string // "sha3-256:"+hex, pqc.PublicKeyFingerprint
	Subject     string // subject da folha da cadeia; "" se sem cadeia
}

// VerifyResult é o resultado de uma verificação bem-sucedida. Signers tem
// uma entrada por assinatura verificada (ordem do trailer); Unsigned marca
// artefato legado v0 aceito pela política.
type VerifyResult struct {
	Signers []SignerInfo
	// Unsigned é true quando o artefato não tem trailer (ou o manifesto
	// não tem assinaturas) e a política o aceitou (warn-allow/allow/
	// vazio). É O sinal para o caller advertir o operador (ex.: warning
	// no stderr na CLI) — este pacote é biblioteca e não faz I/O de
	// console.
	Unsigned bool
	// Extras lista arquivos regulares do diretório verificado que não
	// constam no manifesto — divergência não-fatal produzida só por
	// VerifyManifest (o manifesto cobre presença, não exclusividade); o
	// caller decide se avisa ou falha. Sempre nil em Verify de trailer.
	Extras []string
}

// Verify é o gate fail-closed do pipeline de carregamento: autentica o
// artefato em path contra o trust store e as CRLs no instante at (testes
// usam instante fixo; a CLI usa time.Now()). Em QUALQUER erro retorna
// resultado e payload nil — nunca payload parcial.
//
// Pipeline (curto-circuito no primeiro erro):
//
//  1. ExtractPayload: formato e digest — ErrMalformed/ErrTampered propagam.
//  2. Sem trailer (legado v0): aplica store.Policy.Unsigned — "deny" e
//     qualquer valor desconhecido fecham a porta (ErrUnsigned);
//     "warn-allow"/"allow"/vazio aceitam com Unsigned=true. Store nil é
//     tratado como política desconhecida: fail-closed.
//  3. Com trailer: fail-closed total, independente da política unsigned —
//     a. Signatários distintos < max(1, policy.min_signatures) →
//     ErrInsufficientSigs. min_signatures conta FINGERPRINTS distintos
//     (pqc.PublicKeyFingerprint da folha): o mesmo signatário assinando
//     duas vezes continua sendo um só para a política — todas as
//     entradas verificam, mas a contagem é por identidade. A checagem
//     barata (len(Sigs) < min) vem antes do loop; a contagem distinta,
//     depois de verificar — falha de assinatura/cadeia é diagnóstico
//     melhor que falta de quorum.
//     b. Cada SigEntry: cadeia vazia → ErrUntrusted (assinatura sem cadeia
//     não é verificável por trust store — política explícita); a
//     assinatura é verificada sobre signaturePayload(alg, digest,
//     contextDigest) com a chave de subject da folha → ErrBadSignature; e a cadeia é
//     verificada por trust.ChainVerify → erros tipados de pkg/trust
//     (ErrBadChain/ErrUntrusted/ErrExpired/ErrRevoked/ErrCRLMissing/
//     ErrInvalidCRL). Política conjuntiva: TODAS as assinaturas devem
//     verificar; min_signatures só exige quantidade de signatários.
//  4. flags.encrypted (bit0): checado DEPOIS das assinaturas — autenticidade
//     antes de decifragem. Set → ErrEncrypted: o caller precisa de um
//     keystore.Decrypter (caminho de decifragem da Task 12).
//
// flagRequiresSig (bit7) não muda o Verify — ele já é fail-closed por
// definição; o bit existe para o loader distinguir "assinado" de
// "assinado+obrigatório".
func Verify(path string, store *trust.Store, crls []*trust.CRL, at time.Time) (*VerifyResult, []byte, error) {
	payload, trailer, err := ExtractPayload(path)
	if err != nil {
		return nil, nil, err // leitura, ErrMalformed, ErrTampered propagam
	}
	if trailer == nil {
		return verifyUnsigned(payload, store)
	}

	// min_signatures: minSignaturesResolve sobe o piso de 1 para o valor
	// da política — falhar fechado pedindo MAIS assinaturas nunca abre
	// porta.
	minSigs := minSignaturesResolve(store)
	if len(trailer.Sigs) < minSigs {
		return nil, nil, fmt.Errorf("artifact: %d assinatura(s) no trailer, política exige >= %d signatário(s) distinto(s): %w",
			len(trailer.Sigs), minSigs, ErrInsufficientSigs)
	}

	// contextDigest do trailer parseado: a assinatura vincula flags +
	// ENCBLOCK canônico — strip de ENCBLOCK ou virada de flag diverge o
	// digest e a sig morre em ErrBadSignature. Re-serialização de um
	// trailer já validado não falha; se falhar, propaga o ErrMalformed.
	ctxDigest, err := contextDigest(trailer)
	if err != nil {
		return nil, nil, err
	}

	res := &VerifyResult{Signers: make([]SignerInfo, 0, len(trailer.Sigs))}
	distinct := make(map[string]struct{}, len(trailer.Sigs))
	for i, entry := range trailer.Sigs {
		info, err := verifySigEntry(i, entry, trailer.PayloadDigest, ctxDigest, store, crls, at)
		if err != nil {
			return nil, nil, err
		}
		res.Signers = append(res.Signers, info)
		distinct[info.Fingerprint] = struct{}{}
	}
	// min_signatures conta signatários DISTINTOS: N entradas do mesmo
	// signatário verificam, mas não satisfazem quorum de N — a política
	// exige aprovações independentes, não repetição da mesma chave.
	if len(distinct) < minSigs {
		return nil, nil, fmt.Errorf("artifact: %d signatário(s) distinto(s) no trailer, política exige >= %d: %w",
			len(distinct), minSigs, ErrInsufficientSigs)
	}

	if trailer.Flags&flagEncrypted != 0 {
		return nil, nil, fmt.Errorf("artifact: %w", ErrEncrypted)
	}
	return res, payload, nil
}

// minSignaturesResolve devolve o quorum efetivo de signatários distintos:
// o piso é 1; um valor de política inválido (< 1, possível em store
// montado sem Validate) não desce do piso — falhar fechado pedindo MAIS
// assinaturas nunca abre porta. Compartilhado por Verify (trailer) e
// VerifyManifest (release).
func minSignaturesResolve(store *trust.Store) int {
	minSigs := 1
	if store != nil && store.Policy.MinSignatures > minSigs {
		minSigs = store.Policy.MinSignatures
	}
	return minSigs
}

// verifyUnsigned aplica a política de artefatos sem trailer. O resultado
// Unsigned=true é o sinal para o caller advertir; a biblioteca não
// imprime nada.
func verifyUnsigned(payload []byte, store *trust.Store) (*VerifyResult, []byte, error) {
	if err := unsignedPolicyError(store, "artefato"); err != nil {
		return nil, nil, err
	}
	return &VerifyResult{Unsigned: true}, payload, nil
}

// unsignedPolicyError é a política "sem assinatura" compartilhada por
// artefato sem trailer e manifesto sem assinaturas: só os valores
// explicitamente permissivos aceitam — qualquer outro (incluindo "deny",
// lixo de configuração e store nil, sem política avaliável) fecha a
// porta com ErrUnsigned. obj é o rótulo do objeto na mensagem
// ("artefato"/"manifesto") — só cosmética, a sentinela é sempre
// ErrUnsigned.
func unsignedPolicyError(store *trust.Store, obj string) error {
	if store == nil {
		// Sem store não há política avaliável — fail-closed.
		return fmt.Errorf("artifact: trust store ausente, %s sem assinatura rejeitado: %w", obj, ErrUnsigned)
	}
	switch store.Policy.Unsigned {
	case trust.UnsignedWarnAllow, "allow", "":
		return nil
	default:
		return fmt.Errorf("artifact: política unsigned=%q rejeita %s sem assinatura: %w",
			store.Policy.Unsigned, obj, ErrUnsigned)
	}
}

// verifySigEntry autentica uma assinatura do trailer — o objeto assinado
// é signaturePayload(alg, digest, contextDigest). A pipeline em si é
// verifySignedEntry, compartilhada com VerifyManifest.
func verifySigEntry(i int, entry SigEntry, digest, ctxDigest [32]byte, store *trust.Store, crls []*trust.CRL, at time.Time) (SignerInfo, error) {
	return verifySignedEntry(i, entry.Algorithm, entry.Signature, entry.Chain,
		signaturePayload(entry.Algorithm, digest, ctxDigest), store, crls, at)
}

// verifySignedEntry autentica uma assinatura (alg, sigBytes, chain) sobre
// o objeto assinado signedPayload: exige cadeia (a confiança vem do trust
// store, não da assinatura solta), verifica a assinatura e só então a
// cadeia folha→raiz. Ordem: criptografia da assinatura ANTES de
// ChainVerify — um diagnóstico de "assinatura inválida" é mais específico
// que "cadeia quebrada" quando os dois falham, e não se gasta verificação
// de cadeia em sig já morta. É o núcleo único de verificação do trailer
// SIGBLOCK (signaturePayload) e do manifesto de release
// (manifestSignaturePayload) — só o objeto assinado muda.
func verifySignedEntry(i int, alg string, sigBytes []byte, chain []*pqc.Certificate, signedPayload []byte, store *trust.Store, crls []*trust.CRL, at time.Time) (SignerInfo, error) {
	if len(chain) == 0 {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d sem cadeia de certificados: %w", i, trust.ErrUntrusted)
	}
	leaf := chain[0]
	if leaf == nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d com folha ausente na cadeia: %w", i, trust.ErrBadChain)
	}
	pub, err := base64.StdEncoding.DecodeString(leaf.SubjectPublicKey)
	if err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: subject_public_key da folha ilegível: %v: %w", i, err, trust.ErrBadChain)
	}
	// Defense-in-depth + diagnóstico: o algoritmo declarado na entrada de
	// assinatura deve casar com o subject_algorithm da folha — o objeto
	// assinado embute o algoritmo, então divergência já quebraria a
	// verificação; o check explícito devolve um erro mais preciso.
	// ErrBadSignature (não ErrBadChain): quem falhou é a entrada de
	// assinatura — a folha pode estar íntegra e servir outra entrada.
	if alg != leaf.SubjectAlgorithm {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: algoritmo %q difere do subject_algorithm %q da folha: %w",
			i, alg, leaf.SubjectAlgorithm, ErrBadSignature)
	}
	if err := pqc.Verify(alg, pub, signedPayload, sigBytes); err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d (%s) não verifica: %v: %w", i, alg, err, ErrBadSignature)
	}
	if err := trust.ChainVerify(chain, store, crls, at); err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: %w", i, err)
	}
	return SignerInfo{
		Algorithm:   alg,
		Fingerprint: pqc.PublicKeyFingerprint(leaf.SubjectAlgorithm, pub),
		Subject:     leaf.Subject,
	}, nil
}
