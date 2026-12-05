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

package main

// cmd_crypto.go — "advplc crypto": camada criptográfica explícita e versionada
// do X-Polio para assinaturas, certificação operacional e envelopes KEM+AEAD.
//
// Limite explícito: estes formatos são próprios do X-Polio. Eles não são
// compileToken Aquele-Que-Não-Deve-Ser-Nomeado, OpenPGP ou X.509, ainda que usem primitivas padronizadas
// e construções híbridas inspiradas pelos RFCs 9794/9980.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
	"github.com/advpl/compiler/pkg/ui"
)

// O formato de key file v1 é definido por pkg/keystore (KeyFileV1): o CLI
// delega leitura/escrita do layout para não duplicar o formato.

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

type cryptoFlags struct {
	values      map[string]string
	positionals []string
}

func parseCryptoFlags(args []string) (*cryptoFlags, error) {
	return parseFlagArgs(args, map[string]bool{
		"sig": true, "kem": true, "private-out": true, "public-out": true,
		"key": true, "in": true, "out": true, "subject": true, "subject-key": true,
		"ttl": true, "cert": true, "issuer-cert": true,
		"pass-env": true, "pass-file": true,
		"cap": true, "app-id": true, "build": true,
		"revoke": true, "reason": true,
	}, map[string]bool{"legacy-plaintext": true})
}

// parseFlagArgs é o parser de flags --nome valor / --nome=valor /
// --booleana compartilhado pelos comandos do advplc (crypto, sign,
// verify). values lista as flags que exigem valor; bools as que se
// ativam pela presença (guardadas como "true"; --bool=v também aceita).
// Flag repetida guarda o último valor; o que não é --flag vira
// posicional na ordem de entrada.
func parseFlagArgs(args []string, values, bools map[string]bool) (*cryptoFlags, error) {
	f := &cryptoFlags{values: map[string]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			f.positionals = append(f.positionals, a)
			continue
		}
		name := strings.TrimPrefix(a, "--")
		if j := strings.IndexByte(name, '='); j >= 0 {
			value := name[j+1:]
			name = name[:j]
			if !values[name] && !bools[name] {
				return nil, fmt.Errorf("flag desconhecida: --%s", name)
			}
			f.values[name] = value
			continue
		}
		if bools[name] {
			f.values[name] = "true"
			continue
		}
		if !values[name] {
			return nil, fmt.Errorf("flag desconhecida: --%s", name)
		}
		if i+1 >= len(args) {
			return nil, fmt.Errorf("flag --%s sem valor", name)
		}
		i++
		f.values[name] = args[i]
	}
	return f, nil
}

func writeCryptoKey(path, kind, algorithm string, publicKey, privateKey []byte) error {
	perm := os.FileMode(0o644)
	if len(privateKey) != 0 {
		perm = 0o600
	}
	kf := keystore.KeyFileV1{
		Version:   keystore.KeyFileV1Version,
		Kind:      kind,
		Algorithm: algorithm,
		PublicKey: base64.StdEncoding.EncodeToString(publicKey),
	}
	if len(privateKey) != 0 {
		kf.PrivateKey = base64.StdEncoding.EncodeToString(privateKey)
	}
	body, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	// Escrita atômica: tmp no mesmo diretório + rename. O tmp nasce já em
	// 0600 — sem janela em que a chave privada existe com 0644 (TOCTOU do
	// open+chmod anterior).
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cryptokey-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// readCryptoKey delega para keystore.ReadV1: o parsing do formato v1 mora
// em pkg/keystore para não duplicar o layout. O privateKey retornado é
// plaintext — callers devem zerá-lo com zeroBytes após o uso.
func readCryptoKey(path string) (kind, algorithm string, publicKey, privateKey []byte, err error) {
	return keystore.ReadV1(path)
}

func requireCryptoFlags(f *cryptoFlags, names ...string) error {
	for _, name := range names {
		if f.values[name] == "" {
			return fmt.Errorf("flag obrigatória ausente: --%s", name)
		}
	}
	return nil
}

func printCryptoUsage() {
	fmt.Println(`uso: advplc crypto <subcomando>

Subcomandos:
  list                              lista algoritmos suportados
  keygen --sig ALG|--kem ALG --private-out F --public-out F [--pass-env V|--pass-file F|--legacy-plaintext]
                                    gera par de chaves; a privada sai no
                                    formato v2 cifrado (Argon2id + XChaCha20)
                                    sob passphrase. --legacy-plaintext grava
                                    o v1 em claro (INSEGURO — só para scripts
                                    antigos). --public-out é sempre v1.
  key-migrate --in v1.json --out v2.json [--pass-env V|--pass-file F]
                                    converte key file v1 para v2 cifrado
  sign --key sig.private.json --in MSG --out SIG
                                    assina bytes da mensagem (key v1)
  verify --key sig.public.json --in MSG --sig SIG
                                    verifica assinatura
  seal --key kem.public.json --in PLAIN --out ENVELOPE.json
                                    cifra com KEM + AES-256-GCM
  open --key kem.private.json --in ENVELOPE.json --out PLAIN
                                    decifra envelope
  certify --key sig.private.json --subject NOME --subject-key sig.public.json --ttl 1h --out CERT.json
                                    emite certificado operacional assinado (key v1)
  cert-verify --key issuer.public.json --cert CERT.json
                                    verifica janela de validade e assinatura
  cert issue --key file:issuer.key.json --subject NOME --subject-key PUB.json --ttl 8760h --out CERT.json
             [--issuer-cert PAI.json] [--app-id ID] [--cap a,b] [--build '{"compiler":"..."}'] [--pass-env V|--pass-file F]
                                    emite certificado/identidade v2 (xplic)
  crl issue --key file:issuer.key.json --issuer-cert CERT.json --revoke sha3-256:FP[,FP...]
            [--reason MOTIVO] [--out CRL.json] [--pass-env V|--pass-file F]
                                    emite CRL v1 assinada (sem --out, stdout)

ATENÇÃO: formatos próprios do X-Polio. Não são compileToken Aquele-Que-Não-Deve-Ser-Nomeado, OpenPGP ou X.509.`)
}

func cmdCrypto(args []string) error {
	if len(args) == 0 {
		printCryptoUsage()
		return nil
	}
	if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printCryptoUsage()
		return nil
	}

	switch args[0] {
	case "list":
		fmt.Println("Assinaturas:")
		for _, alg := range pqc.SupportedSignatureAlgorithms() {
			fmt.Printf("  %s\n", alg)
		}
		fmt.Println("KEMs:")
		for _, alg := range pqc.SupportedKEMAlgorithms() {
			fmt.Printf("  %s\n", alg)
		}
		return nil
	case "keygen":
		return cmdCryptoKeygen(args[1:])
	case "sign":
		return cmdCryptoSign(args[1:])
	case "verify":
		return cmdCryptoVerify(args[1:])
	case "seal":
		return cmdCryptoSeal(args[1:])
	case "open":
		return cmdCryptoOpen(args[1:])
	case "certify":
		return cmdCryptoCertify(args[1:])
	case "cert-verify":
		return cmdCryptoCertVerify(args[1:])
	case "cert":
		return cmdCryptoCert(args[1:])
	case "crl":
		return cmdCryptoCRL(args[1:])
	case "key-migrate":
		return cmdCryptoKeyMigrate(args[1:])
	default:
		return fmt.Errorf("subcomando crypto desconhecido: %s", args[0])
	}
}

func cmdCryptoCert(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(`uso: advplc crypto cert <subcomando>

Subcomandos:
  issue   emite certificado/identidade v2 (xplic) — veja 'advplc crypto --help'`)
		return nil
	}
	switch args[0] {
	case "issue":
		return cmdCryptoCertIssue(args[1:])
	default:
		return fmt.Errorf("subcomando crypto cert desconhecido: %s", args[0])
	}
}

func cmdCryptoCRL(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(`uso: advplc crypto crl <subcomando>

Subcomandos:
  issue   emite CRL v1 assinada — veja 'advplc crypto --help'`)
		return nil
	}
	switch args[0] {
	case "issue":
		return cmdCryptoCRLIssue(args[1:])
	default:
		return fmt.Errorf("subcomando crypto crl desconhecido: %s", args[0])
	}
}

// passphraseBytes resolve os bytes da passphrase a partir de OpenOptions:
// Passphrase preenchida (--pass-file) ou a variável de ambiente PassEnv
// (--pass-env). Espelha keystore.OpenOptions.resolvePassphrase — o método
// não é exportado e a escrita v2 precisa dos bytes, não do Signer aberto.
func passphraseBytes(popts *keystore.OpenOptions) ([]byte, error) {
	if popts == nil {
		return nil, nil
	}
	if len(popts.Passphrase) > 0 {
		return popts.Passphrase, nil
	}
	if popts.PassEnv == "" {
		return nil, nil
	}
	v := os.Getenv(popts.PassEnv)
	if v == "" {
		return nil, fmt.Errorf("variável de ambiente %q vazia ou não definida", popts.PassEnv)
	}
	return []byte(v), nil
}

// resolvePassphraseEscrita resolve a passphrase para GRAVAR um key file
// v2 novo (keygen, key-migrate): --pass-env/--pass-file primeiro; sem
// elas, prompt TTY sem eco com confirmação; sem TTY, erro claro — nunca
// grava chave privada sem consentimento. Os bytes devolvidos são do
// caller: zerar com zeroBytes após o uso.
func resolvePassphraseEscrita(popts *keystore.OpenOptions) ([]byte, error) {
	pass, err := passphraseBytes(popts)
	if err != nil {
		return nil, err
	}
	if len(pass) > 0 {
		return pass, nil
	}
	if !ui.IsTerminal(os.Stdin) {
		return nil, errors.New("passphrase obrigatória para gravar chave v2: informe --pass-env/--pass-file, use um terminal interativo ou --legacy-plaintext (inseguro)")
	}
	fmt.Fprint(os.Stderr, "Passphrase para a nova chave: ")
	b, rerr := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if rerr != nil {
		return nil, fmt.Errorf("lendo passphrase: %w", rerr)
	}
	fmt.Fprint(os.Stderr, "Confirme a passphrase: ")
	b2, rerr := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if rerr != nil {
		zeroBytes(b)
		return nil, fmt.Errorf("lendo confirmação de passphrase: %w", rerr)
	}
	if !bytes.Equal(b, b2) {
		zeroBytes(b)
		zeroBytes(b2)
		return nil, errors.New("passphrases não coincidem")
	}
	zeroBytes(b2)
	if len(b) == 0 {
		zeroBytes(b)
		return nil, errors.New("passphrase vazia não é permitida")
	}
	return b, nil
}

// normalizaKeyURI aceita tanto URI com scheme (file:path, file:///abs)
// quanto caminho simples — caminho sem ':' vira file:<path>.
func normalizaKeyURI(key string) string {
	// Caminho com volume Windows (C:\..., \\server\...) é caminho, não
	// URI: sem este caso o ':' do drive letter faria "c" ser lido como
	// scheme e o caminho seria rejeitado. Em Unix VolumeName é sempre "".
	if filepath.VolumeName(key) != "" {
		return "file:" + key
	}
	if strings.Contains(key, ":") {
		return key
	}
	return "file:" + key
}

func cmdCryptoKeygen(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "private-out", "public-out"); err != nil {
		return err
	}
	privOut, pubOut := f.values["private-out"], f.values["public-out"]
	privAbs, err := filepath.Abs(privOut)
	if err != nil {
		return fmt.Errorf("--private-out %s: %w", privOut, err)
	}
	pubAbs, err := filepath.Abs(pubOut)
	if err != nil {
		return fmt.Errorf("--public-out %s: %w", pubOut, err)
	}
	if privAbs == pubAbs {
		return errors.New("--private-out e --public-out não podem apontar para o mesmo arquivo")
	}
	sigAlg, kemAlg := f.values["sig"], f.values["kem"]
	if (sigAlg == "") == (kemAlg == "") {
		return fmt.Errorf("escolha exatamente um de --sig ou --kem")
	}
	legacy := f.values["legacy-plaintext"] != ""
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		return err
	}
	if legacy && (f.values["pass-env"] != "" || f.values["pass-file"] != "") {
		return errors.New("--legacy-plaintext grava a chave privada em claro; --pass-env/--pass-file não se aplicam")
	}
	var pass []byte
	if !legacy {
		pass, err = resolvePassphraseEscrita(popts)
		if err != nil {
			return err
		}
		defer zeroBytes(pass)
	}
	if sigAlg != "" {
		kp, err := pqc.GenerateSignatureKeyPair(sigAlg)
		if err != nil {
			return err
		}
		defer zeroBytes(kp.Private)
		if legacy {
			if err := writeCryptoKey(privOut, "signature-private", kp.Algorithm, kp.Public, kp.Private); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "ATENÇÃO: %s gravado no formato v1 — chave privada em claro (inseguro)\n", privOut)
		} else if err := keystore.WriteSigner(privOut, "signature-private", kp, pass); err != nil {
			return err
		}
		if err := writeCryptoKey(pubOut, "signature-public", kp.Algorithm, kp.Public, nil); err != nil {
			return err
		}
	} else {
		kp, err := pqc.GenerateKEMKeyPair(kemAlg)
		if err != nil {
			return err
		}
		defer zeroBytes(kp.Private)
		if legacy {
			if err := writeCryptoKey(privOut, "kem-private", kp.Algorithm, kp.Public, kp.Private); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "ATENÇÃO: %s gravado no formato v1 — chave privada em claro (inseguro)\n", privOut)
		} else if err := keystore.WriteDecrypter(privOut, "kem-private", kp, pass); err != nil {
			return err
		}
		if err := writeCryptoKey(pubOut, "kem-public", kp.Algorithm, kp.Public, nil); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "Chaves gravadas: %s, %s\n", privOut, pubOut)
	return nil
}

// loadCertificateCLI lê um certificado JSON (formato pqc.Certificate) com
// decode estrito — a mesma postura de loadChainFile: campo desconhecido é
// erro, para que typo não passe silenciosamente.
func loadCertificateCLI(path, flagName string) (*pqc.Certificate, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler %s %s: %w", flagName, path, err)
	}
	var cert pqc.Certificate
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cert); err != nil {
		return nil, fmt.Errorf("%s %s inválido: %w", flagName, path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%s %s inválido: dados após o objeto JSON", flagName, path)
	}
	return &cert, nil
}

// confereCertSigner rejeita certificado de emissor cuja chave de subject
// não corresponde ao signer aberto — emitir/assinar com a chave errada é
// o erro operacional mais comum e produziria artefato inverificável.
func confereCertSigner(cert *pqc.Certificate, signer keystore.Signer, flagName string) error {
	if cert.SubjectAlgorithm != signer.Algorithm() {
		return fmt.Errorf("%s: subject_algorithm %q difere do signer %q", flagName, cert.SubjectAlgorithm, signer.Algorithm())
	}
	pk, err := base64.StdEncoding.DecodeString(cert.SubjectPublicKey)
	if err != nil {
		return fmt.Errorf("%s: subject_public_key ilegível: %w", flagName, err)
	}
	if !bytes.Equal(pk, signer.Public()) {
		return fmt.Errorf("%s: certificado não corresponde à chave do signer (--key)", flagName)
	}
	return nil
}

// parseCertClaims monta as claims xplic a partir de --app-id, --cap
// (lista separada por vírgula) e --build (JSON {"compiler","host",
// "commit"}). Claims ausentes devolvem nil — o cert sai sem os campos.
func parseCertClaims(f *cryptoFlags) (*pqc.CertClaims, error) {
	claims := &pqc.CertClaims{AppID: strings.TrimSpace(f.values["app-id"])}
	if caps := f.values["cap"]; caps != "" {
		for _, c := range strings.Split(caps, ",") {
			claims.Capabilities = append(claims.Capabilities, strings.TrimSpace(c))
		}
	}
	if b := f.values["build"]; b != "" {
		var build pqc.BuildClaims
		dec := json.NewDecoder(strings.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&build); err != nil {
			return nil, fmt.Errorf("--build inválido: %w", err)
		}
		if dec.More() {
			return nil, errors.New("--build inválido: dados após o objeto JSON")
		}
		claims.Build = &build
	}
	if claims.AppID == "" && len(claims.Capabilities) == 0 && claims.Build == nil {
		return nil, nil
	}
	return claims, nil
}

// cmdCryptoCertIssue implementa "crypto cert issue": emissão de
// certificado/identidade v2. --key é a URI do signer do emissor (v1 ou v2
// cifrado, passphrase via --pass-env/--pass-file/prompt TTY); sem
// --issuer-cert emite raiz/self (subject deve usar o algoritmo do
// emissor); com --issuer-cert emite elo sob o emissor declarado, com
// subject podendo usar outro algoritmo (cross-algorithm).
func cmdCryptoCertIssue(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "subject", "subject-key", "ttl", "out"); err != nil {
		return err
	}
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		return err
	}
	signer, err := abreSignerCLI(normalizaKeyURI(f.values["key"]), popts)
	if err != nil {
		return err
	}
	subjectKind, subjectAlg, subjectPub, _, err := readCryptoKey(f.values["subject-key"])
	if err != nil {
		return err
	}
	if subjectKind != "signature-public" && subjectKind != "signature-private" {
		return fmt.Errorf("--subject-key deve ser uma chave de assinatura")
	}
	if len(subjectPub) == 0 {
		return fmt.Errorf("--subject-key %s não contém chave pública", f.values["subject-key"])
	}
	ttl, err := time.ParseDuration(f.values["ttl"])
	if err != nil {
		return fmt.Errorf("--ttl inválido: %w", err)
	}
	claims, err := parseCertClaims(f)
	if err != nil {
		return err
	}
	if issuerCertPath := f.values["issuer-cert"]; issuerCertPath != "" {
		issuerCert, err := loadCertificateCLI(issuerCertPath, "--issuer-cert")
		if err != nil {
			return err
		}
		if err := confereCertSigner(issuerCert, signer, "--issuer-cert"); err != nil {
			return err
		}
	} else if subjectAlg != signer.Algorithm() {
		// Sem cert do emissor o caminho é raiz/self — mesma regra de
		// pqc.IssueCertificate: subject e emissor no mesmo algoritmo.
		return fmt.Errorf("emissão sem --issuer-cert exige subject no algoritmo do emissor (%s != %s); para elo cross-algorithm informe --issuer-cert", subjectAlg, signer.Algorithm())
	}
	cert, err := pqc.IssueCertificateWithClaims(signer, subjectAlg, f.values["subject"], subjectPub, time.Now().UTC(), ttl, claims)
	if err != nil {
		return err
	}
	body, err := json.MarshalIndent(cert, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.values["out"], append(body, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Certificado v2 gravado em %s\n", f.values["out"])
	return nil
}

// cmdCryptoCRLIssue implementa "crypto crl issue": emissão de CRL v1
// assinada verificável por trust.LoadCRL/LoadCRLDir/ChainVerify. --revoke
// lista fingerprints canônicos separados por vírgula; --reason aplica o
// mesmo motivo a todas as entradas (default "revoked"). --issuer-cert é o
// certificado do emissor (como subject) e é conferido contra a chave de
// --key — a CRL assinada pela chave errada não cobriria nenhuma cadeia.
func cmdCryptoCRLIssue(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "issuer-cert", "revoke"); err != nil {
		return err
	}
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		return err
	}
	signer, err := abreSignerCLI(normalizaKeyURI(f.values["key"]), popts)
	if err != nil {
		return err
	}
	issuerCert, err := loadCertificateCLI(f.values["issuer-cert"], "--issuer-cert")
	if err != nil {
		return err
	}
	if err := confereCertSigner(issuerCert, signer, "--issuer-cert"); err != nil {
		return err
	}
	reason := f.values["reason"]
	if reason == "" {
		reason = "revoked"
	}
	var revoked []trust.CRLEntry
	for _, fp := range strings.Split(f.values["revoke"], ",") {
		fp = strings.TrimSpace(fp)
		if fp == "" {
			return errors.New("--revoke contém fingerprint vazio")
		}
		revoked = append(revoked, trust.CRLEntry{Fingerprint: fp, Reason: reason})
	}
	crl, err := trust.IssueCRLWithSigner(signer, revoked, time.Now().UTC())
	if err != nil {
		return err
	}
	body, err := json.MarshalIndent(crl, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if out := f.values["out"]; out != "" {
		if err := os.WriteFile(out, body, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "CRL gravada em %s\n", out)
		return nil
	}
	_, err = os.Stdout.Write(body)
	return err
}

// cmdCryptoKeyMigrate implementa "crypto key-migrate": converte um key
// file v1 (private_key em claro) para o formato v2 cifrado sob passphrase
// via keystore.Migrate — que já recusa in==out, destino existente e
// entrada não-v1.
func cmdCryptoKeyMigrate(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "in", "out"); err != nil {
		return err
	}
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		return err
	}
	pass, err := resolvePassphraseEscrita(popts)
	if err != nil {
		return err
	}
	defer zeroBytes(pass)
	if err := keystore.Migrate(f.values["in"], f.values["out"], pass); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Key file migrado para v2: %s (o v1 em %s não foi alterado — apague-o com segurança)\n",
		f.values["out"], f.values["in"])
	return nil
}

func cmdCryptoSign(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "in", "out"); err != nil {
		return err
	}
	kind, alg, _, priv, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "signature-private" || len(priv) == 0 {
		return fmt.Errorf("--key deve ser uma chave signature-private")
	}
	defer zeroBytes(priv)
	msg, err := os.ReadFile(f.values["in"])
	if err != nil {
		return err
	}
	sig, err := pqc.Sign(alg, priv, msg)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.values["out"], sig, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Assinatura %s gravada em %s\n", alg, f.values["out"])
	return nil
}

func cmdCryptoVerify(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "in", "sig"); err != nil {
		return err
	}
	kind, alg, pub, _, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "signature-public" && kind != "signature-private" {
		return fmt.Errorf("--key deve ser uma chave de assinatura")
	}
	msg, err := os.ReadFile(f.values["in"])
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(f.values["sig"])
	if err != nil {
		return err
	}
	if err := pqc.Verify(alg, pub, msg, sig); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Assinatura %s válida.\n", alg)
	return nil
}

func cmdCryptoSeal(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "in", "out"); err != nil {
		return err
	}
	kind, alg, pub, _, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "kem-public" && kind != "kem-private" {
		return fmt.Errorf("--key deve ser uma chave KEM pública")
	}
	plain, err := os.ReadFile(f.values["in"])
	if err != nil {
		return err
	}
	env, err := pqc.Seal(alg, pub, plain)
	if err != nil {
		return err
	}
	body, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.values["out"], append(body, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Envelope %s gravado em %s\n", alg, f.values["out"])
	return nil
}

func cmdCryptoOpen(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "in", "out"); err != nil {
		return err
	}
	kind, alg, _, priv, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "kem-private" || len(priv) == 0 {
		return fmt.Errorf("--key deve ser uma chave kem-private")
	}
	defer zeroBytes(priv)
	body, err := os.ReadFile(f.values["in"])
	if err != nil {
		return err
	}
	var env pqc.EncryptionEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("envelope inválido: %w", err)
	}
	plain, err := pqc.Open(alg, priv, &env)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.values["out"], plain, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Conteúdo decifrado gravado em %s\n", f.values["out"])
	return nil
}

func cmdCryptoCertify(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "subject", "subject-key", "ttl", "out"); err != nil {
		return err
	}
	kind, issuerAlg, issuerPub, issuerPriv, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "signature-private" || len(issuerPriv) == 0 {
		return fmt.Errorf("--key deve ser uma chave signature-private")
	}
	defer zeroBytes(issuerPriv)
	subjectKind, subjectAlg, subjectPub, _, err := readCryptoKey(f.values["subject-key"])
	if err != nil {
		return err
	}
	if subjectKind != "signature-public" && subjectKind != "signature-private" {
		return fmt.Errorf("--subject-key deve ser uma chave de assinatura")
	}
	if subjectAlg != issuerAlg {
		return fmt.Errorf("certify exige subject e issuer no mesmo algoritmo (%s != %s); emissão cross-algorithm ficará a cargo de 'cert issue --chain'", subjectAlg, issuerAlg)
	}
	ttl, err := time.ParseDuration(f.values["ttl"])
	if err != nil {
		return fmt.Errorf("--ttl inválido: %w", err)
	}
	issuer := &pqc.KeyPair{Algorithm: issuerAlg, Public: issuerPub, Private: issuerPriv}
	cert, err := pqc.IssueCertificate(issuer, f.values["subject"], subjectPub, time.Now().UTC(), ttl)
	if err != nil {
		return err
	}
	body, err := json.MarshalIndent(cert, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.values["out"], append(body, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Certificado gravado em %s\n", f.values["out"])
	return nil
}

func cmdCryptoCertVerify(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "key", "cert"); err != nil {
		return err
	}
	kind, issuerAlg, issuerPub, _, err := readCryptoKey(f.values["key"])
	if err != nil {
		return err
	}
	if kind != "signature-public" && kind != "signature-private" {
		return fmt.Errorf("--key deve ser uma chave de assinatura do emissor")
	}
	body, err := os.ReadFile(f.values["cert"])
	if err != nil {
		return err
	}
	var cert pqc.Certificate
	if err := json.Unmarshal(body, &cert); err != nil {
		return fmt.Errorf("certificado inválido: %w", err)
	}
	if err := pqc.VerifyCertificate(&cert, &pqc.KeyPair{Algorithm: issuerAlg, Public: issuerPub}, time.Now().UTC()); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Certificado válido para %s até %s.\n", cert.Subject, cert.NotAfter)
	return nil
}
