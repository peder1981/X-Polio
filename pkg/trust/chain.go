package trust

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
)

// maxChainLinks limita a cadeia em folha + intermediário + raiz. Cadeias
// mais longas não existem no escopo do laboratório e o cap fecha a porta
// para cadeias patologicamente profundas.
const maxChainLinks = 3

// ChainVerify valida a cadeia folha→…→raiz contra o trust store no
// instante at. chain[0] é a folha e o último elo é a raiz, que DEVE ser
// autoassinada e ter o fingerprint do seu Issuer ancorado em store.
//
// Ordem e decisões de verificação:
//
//  1. Tamanho: 1 a 3 elos; elo nil é malformação (ErrBadChain).
//  2. Assinaturas: cada elo i < len-1 é verificado com a chave de subject
//     do elo i+1 via pqc.VerifyCertificate — que já confere a binding
//     Issuer↔chave, a janela de validade em at e a assinatura. Falha fora
//     de janela vira ErrExpired; qualquer outra vira ErrBadChain com a
//     posição do elo.
//  3. Raiz (último elo): o fingerprint de cert.Issuer deve estar em
//     store.IsTrustedRoot(fp, at) — senão ErrUntrusted. A raiz TAMBÉM deve
//     ser criptograficamente autoassinada: verificada com a própria chave
//     de subject. Decisão: pinning de fingerprint sozinho não basta —
//     exigir a autoassinatura verificável impede que um certificado
//     emitido por terceiros seja aceito como raiz só porque declara
//     Issuer=pinned. Raiz não autoassinada ou com assinatura quebrada →
//     ErrBadChain.
//  4. Revogação: o fingerprint do subject de CADA elo (raiz incluída —
//     revogar a raiz equivale a distrust) é consultado em IsRevoked;
//     presente → ErrRevoked. Com policy revocation=required, cada elo deve
//     ser coberto por ao menos uma CRL emitida pelo emissor do elo
//     (crl.Issuer == cert.Issuer — a binding Issuer↔chave já foi provada
//     pelo passo 2); elo sem CRL aplicável → ErrCRLMissing. Com
//     best-effort, ausência de CRL não falha.
func ChainVerify(chain []*pqc.Certificate, store *Store, crls []*CRL, at time.Time) error {
	if len(chain) == 0 || len(chain) > maxChainLinks {
		return fmt.Errorf("trust: cadeia com %d elos, esperado entre 1 e %d: %w", len(chain), maxChainLinks, ErrBadChain)
	}

	// Passo 1: decodifica a chave de subject de cada elo uma única vez —
	// serve para montar a KeyPair do emissor do elo anterior e para o
	// fingerprint de revogação.
	subjectFPs := make([]string, len(chain))
	subjectKeys := make([]*pqc.KeyPair, len(chain))
	for i, cert := range chain {
		if cert == nil {
			return fmt.Errorf("trust: elo %d da cadeia ausente: %w", i, ErrBadChain)
		}
		pk, err := base64.StdEncoding.DecodeString(cert.SubjectPublicKey)
		if err != nil {
			return fmt.Errorf("trust: elo %d com subject_public_key ilegível: %v: %w", i, err, ErrBadChain)
		}
		subjectFPs[i] = pqc.PublicKeyFingerprint(cert.SubjectAlgorithm, pk)
		subjectKeys[i] = &pqc.KeyPair{Algorithm: cert.SubjectAlgorithm, Public: pk}
	}

	// Passo 2: assinatura de cada elo com a chave de subject do elo emissor.
	for i := 0; i < len(chain)-1; i++ {
		if err := pqc.VerifyCertificate(chain[i], subjectKeys[i+1], at); err != nil {
			return linkError(i, chain[i], at, err)
		}
	}

	// Passo 3: raiz — pinning primeiro (a resposta "não confio" é mais
	// informativa que "malformada"), depois a autoassinatura real.
	root := chain[len(chain)-1]
	if !store.IsTrustedRoot(root.Issuer, at) {
		return fmt.Errorf("trust: raiz %q com issuer %s não ancorada no trust store: %w",
			root.Subject, root.Issuer, ErrUntrusted)
	}
	if err := pqc.VerifyCertificate(root, subjectKeys[len(chain)-1], at); err != nil {
		return linkError(len(chain)-1, root, at, err)
	}

	// Passo 4: revogação — subject de cada elo, raiz incluída.
	required := store != nil && store.Policy.Revocation == RevocationRequired
	for i, cert := range chain {
		if IsRevoked(subjectFPs[i], crls) {
			return fmt.Errorf("trust: elo %d (%q) revogado: %w", i, cert.Subject, ErrRevoked)
		}
		if required && !crlCoversIssuer(cert.Issuer, crls) {
			return fmt.Errorf("trust: elo %d (%q) sem CRL aplicável do emissor %s: %w",
				i, cert.Subject, cert.Issuer, ErrCRLMissing)
		}
	}
	return nil
}

// linkError classifica a falha de VerifyCertificate no elo i: janela de
// validade parseável com `at` fora dela vira ErrExpired; todo o resto —
// assinatura quebrada, binding de emissor, campo malformado — vira
// ErrBadChain com a posição do elo na mensagem.
func linkError(i int, cert *pqc.Certificate, at time.Time, cause error) error {
	if outsideValidityWindow(cert, at) {
		return fmt.Errorf("trust: elo %d (%q) fora da janela de validade: %w", i, cert.Subject, ErrExpired)
	}
	return fmt.Errorf("trust: elo %d (%q) falhou na verificação: %v: %w", i, cert.Subject, cause, ErrBadChain)
}

// outsideValidityWindow reporta se o certificado tem janela RFC3339
// parseável e `at` está fora dela — o mesmo critério [nb, na) de
// pqc.VerifyCertificate. Janela ilegível ou invertida é malformação, não
// expiração, e cai em ErrBadChain pelo retorno false.
func outsideValidityWindow(cert *pqc.Certificate, at time.Time) bool {
	nb, errNB := time.Parse(time.RFC3339, cert.NotBefore)
	na, errNA := time.Parse(time.RFC3339, cert.NotAfter)
	if errNB != nil || errNA != nil || !na.After(nb) {
		return false
	}
	return at.Before(nb) || !at.Before(na)
}
