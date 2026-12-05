package main

// cmd_crypto.go — "advplc crypto": camada criptográfica explícita e versionada
// do X-Polio para assinaturas, certificação operacional e envelopes KEM+AEAD.
//
// Limite explícito: estes formatos são próprios do X-Polio. Eles não são
// compileToken Aquele-Que-Não-Deve-Ser-Nomeado, OpenPGP ou X.509, ainda que usem primitivas padronizadas
// e construções híbridas inspiradas pelos RFCs 9794/9980.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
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
		"ttl": true, "cert": true,
	}, nil)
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
	out, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := out.Write(body); err != nil {
		out.Close()
		return err
	}
	if err := out.Chmod(perm); err != nil {
		out.Close()
		return err
	}
	return out.Close()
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
  keygen --sig ALG|--kem ALG --private-out F --public-out F
                                    gera par de chaves JSON
  sign --key sig.private.json --in MSG --out SIG
                                    assina bytes da mensagem
  verify --key sig.public.json --in MSG --sig SIG
                                    verifica assinatura
  seal --key kem.public.json --in PLAIN --out ENVELOPE.json
                                    cifra com KEM + AES-256-GCM
  open --key kem.private.json --in ENVELOPE.json --out PLAIN
                                    decifra envelope
  certify --key sig.private.json --subject NOME --subject-key sig.public.json --ttl 1h --out CERT.json
                                    emite certificado operacional assinado
  cert-verify --key issuer.public.json --cert CERT.json
                                    verifica janela de validade e assinatura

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
	default:
		return fmt.Errorf("subcomando crypto desconhecido: %s", args[0])
	}
}

func cmdCryptoKeygen(args []string) error {
	f, err := parseCryptoFlags(args)
	if err != nil {
		return err
	}
	if err := requireCryptoFlags(f, "private-out", "public-out"); err != nil {
		return err
	}
	sigAlg, kemAlg := f.values["sig"], f.values["kem"]
	if (sigAlg == "") == (kemAlg == "") {
		return fmt.Errorf("escolha exatamente um de --sig ou --kem")
	}
	if sigAlg != "" {
		kp, err := pqc.GenerateSignatureKeyPair(sigAlg)
		if err != nil {
			return err
		}
		if err := writeCryptoKey(f.values["private-out"], "signature-private", kp.Algorithm, kp.Public, kp.Private); err != nil {
			return err
		}
		if err := writeCryptoKey(f.values["public-out"], "signature-public", kp.Algorithm, kp.Public, nil); err != nil {
			return err
		}
	} else {
		kp, err := pqc.GenerateKEMKeyPair(kemAlg)
		if err != nil {
			return err
		}
		if err := writeCryptoKey(f.values["private-out"], "kem-private", kp.Algorithm, kp.Public, kp.Private); err != nil {
			return err
		}
		if err := writeCryptoKey(f.values["public-out"], "kem-public", kp.Algorithm, kp.Public, nil); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "Chaves gravadas: %s, %s\n", f.values["private-out"], f.values["public-out"])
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
