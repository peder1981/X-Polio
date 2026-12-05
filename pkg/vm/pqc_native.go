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

package vm

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Natives pós-quânticos: expõem pkg/pqc + pkg/keystore ao AdvPL sem
// material privado em variável de programa — chaves vivem como key files
// (v1/v2) em ~/.advpp/keys/ ou atrás de URIs file:.
//
// Resolução de referência (keyRef/pubRef/kemRef):
//   "file:<path>"        → keystore URI (aceita v1 e v2)
//   "<nome>"             → ~/.advpp/keys/<nome>.{private,public}.json
//   "<caminho>.json"     → key file no caminho dado
//   "{...}"              → JSON inline: certificado (subject_*) ou key file
//
// Passphrase da chave privada: variável <NOME>_PQ_PASS (nome em maiúsculas,
// não-alfanum → '_') primeiro; fallback ADVPP_PQ_PASS. Ausente em chave v2
// = falha fechada (keystore.ErrNoPassphrase).
//
// Cache: pqKeys retém o KeyPair destravado por caminho resolvido — o
// Argon2id do formato v2 é pago UMA vez por processo (o daemon advplc
// serve é long-lived). Material privado em memória é a posição oficial
// para serviços que assinam continuamente (design 2026-12-05).

var pqKeys sync.Map // resolvedPath -> *pqc.KeyPair

// pqKeysDir devolve ~/.advpp/keys (criado 0700 sob demanda).
func pqKeysDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home indisponível: %w", err)
	}
	dir := filepath.Join(home, ".advpp", "keys")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// pqPassEnv resolve a passphrase para uma ref de chave: <NOME>_PQ_PASS em
// refs por nome, senão ADVPP_PQ_PASS; "" quando nenhuma está definida.
func pqPassEnv(ref string) string {
	base := filepath.Base(ref)
	if strings.HasPrefix(ref, "file:") {
		base = filepath.Base(strings.TrimPrefix(ref, "file:"))
	}
	base = strings.TrimSuffix(base, ".private.json")
	base = strings.TrimSuffix(base, ".json")
	env := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 'a' + 'A'
		}
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, base)
	if v := os.Getenv(env + "_PQ_PASS"); v != "" {
		return v
	}
	return os.Getenv("ADVPP_PQ_PASS")
}

// pqResolvePrivatePath traduz keyRef em caminho de private key file.
func pqResolvePrivatePath(ref string) (string, error) {
	if strings.HasPrefix(ref, "file:") {
		return ref, nil // URI passa direto pelo keystore
	}
	if strings.HasSuffix(ref, ".json") || strings.ContainsRune(ref, os.PathSeparator) || strings.ContainsRune(ref, '/') {
		abs, err := filepath.Abs(ref)
		if err != nil {
			return "", err
		}
		return "file:" + abs, nil
	}
	dir, err := pqKeysDir()
	if err != nil {
		return "", err
	}
	return "file:" + filepath.Join(dir, ref+".private.json"), nil
}

// pqLoadKeyPair devolve o KeyPair da ref, destravando (Argon2id) só na
// primeira vez — o cache é por URI resolvida.
func pqLoadKeyPair(ref string) (*pqc.KeyPair, error) {
	uri, err := pqResolvePrivatePath(ref)
	if err != nil {
		return nil, err
	}
	pass := pqPassEnv(ref)
	cacheKey := sha256.Sum256([]byte(uri + "\x00" + pass))
	if kp, ok := pqKeys.Load(cacheKey); ok {
		return kp.(*pqc.KeyPair), nil
	}
	opts := &keystore.OpenOptions{Passphrase: nil}
	if pass != "" {
		opts.Passphrase = []byte(pass)
	}
	kp, err := keystore.ReadKeyPair(uri, opts)
	if err != nil {
		return nil, err
	}
	actual, _ := pqKeys.LoadOrStore(cacheKey, kp)
	return actual.(*pqc.KeyPair), nil
}

// pqResolvePublicPath traduz pubRef em caminho de public key file.
func pqResolvePublicPath(ref string) string {
	if strings.HasPrefix(ref, "file:") || strings.HasSuffix(ref, ".json") || strings.ContainsRune(ref, '/') {
		return ref
	}
	dir, err := pqKeysDir()
	if err != nil {
		return ref
	}
	return filepath.Join(dir, ref+".public.json")
}

// pqPubFromJSON discrimina um JSON de chave pública: certificado pqc
// (subject_algorithm + subject_public_key) ou key file (algorithm +
// public_key). Devolve (algorithm, publicKey).
func pqPubFromJSON(body []byte) (string, []byte, error) {
	var probe struct {
		SubjectAlgorithm string `json:"subject_algorithm"`
		SubjectPublicKey string `json:"subject_public_key"`
		Algorithm        string `json:"algorithm"`
		PublicKey        string `json:"public_key"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return "", nil, fmt.Errorf("referência pública inválida: %w", err)
	}
	alg, b64 := probe.Algorithm, probe.PublicKey
	if probe.SubjectPublicKey != "" {
		alg, b64 = probe.SubjectAlgorithm, probe.SubjectPublicKey
	}
	if alg == "" || b64 == "" {
		return "", nil, errors.New("referência sem algorithm/public_key")
	}
	pub, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", nil, fmt.Errorf("public_key inválida: %w", err)
	}
	return alg, pub, nil
}

// pqLoadPublic resolve pubRef para (algorithm, publicKey): JSON inline,
// arquivo .json, nome em ~/.advpp/keys ou URI file:.
func pqLoadPublic(ref string) (string, []byte, error) {
	var body []byte
	var err error
	if strings.HasPrefix(ref, "{") {
		body = []byte(ref)
	} else {
		path := pqResolvePublicPath(ref)
		path = strings.TrimPrefix(path, "file:")
		if body, err = os.ReadFile(path); err != nil {
			return "", nil, fmt.Errorf("chave pública ilegível (%s): %w", ref, err)
		}
	}
	return pqPubFromJSON(body)
}

// pqWritePublic grava <nome>.public.json (v1, sem private_key — formato
// público legado lido por qualquer versão).
func pqWritePublic(path, kind string, kp *pqc.KeyPair) error {
	body, err := json.MarshalIndent(keystore.KeyFileV1{
		Version:   keystore.KeyFileV1Version,
		Kind:      kind,
		Algorithm: kp.Algorithm,
		PublicKey: base64.StdEncoding.EncodeToString(kp.Public),
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

// registerPqcNatives registra os natives pós-quânticos.
func (v *VM) registerPqcNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {

	// PQCKeyGen(cAlg, cNome [, cKind="sig"]) -> lOk
	//   Gera par de chaves e grava em ~/.advpp/keys/<nome>.{private,public}.json.
	//   cKind: "sig" (assinatura) ou "kem" (envelope). A privada sai v2
	//   cifrada — exige <NOME>_PQ_PASS ou ADVPP_PQ_PASS no ambiente.
	natives["PQCKEYGEN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alg := getArgString(args, 0, "")
		nome := getArgString(args, 1, "")
		kind := getArgString(args, 2, "sig")
		if alg == "" || nome == "" {
			return advplrt.NewBool(false), nil
		}
		if strings.ContainsAny(nome, `/\`) || strings.HasPrefix(nome, ".") {
			return advplrt.NewBool(false), nil
		}
		pass := pqPassEnv(nome)
		if pass == "" {
			return advplrt.NewBool(false), nil // v2 exige passphrase
		}
		kp, err := pqc.GenerateSignatureKeyPair(alg)
		isKem := kind == "kem"
		if isKem {
			kp, err = pqc.GenerateKEMKeyPair(alg)
		}
		if err != nil {
			return advplrt.NewBool(false), nil
		}
		dir, err := pqKeysDir()
		if err != nil {
			return advplrt.NewBool(false), nil
		}
		priv := filepath.Join(dir, nome+".private.json")
		pub := filepath.Join(dir, nome+".public.json")
		if isKem {
			err = keystore.WriteDecrypter(priv, "kem-private", kp, []byte(pass))
		} else {
			err = keystore.WriteSigner(priv, "signature-private", kp, []byte(pass))
		}
		if err != nil {
			return advplrt.NewBool(false), nil
		}
		pubKind := "signature-public"
		if isKem {
			pubKind = "kem-public"
		}
		if err := pqWritePublic(pub, pubKind, kp); err != nil {
			return advplrt.NewBool(false), nil
		}
		return advplrt.NewBool(true), nil
	}

	// PQCSign(cKeyRef, cPayload) -> cAssinaturaB64 | ""
	natives["PQCSIGN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ref := getArgString(args, 0, "")
		payload := getArgString(args, 1, "")
		if ref == "" {
			return advplrt.NewString(""), nil
		}
		kp, err := pqLoadKeyPair(ref)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		sig, err := pqc.Sign(kp.Algorithm, kp.Private, []byte(payload))
		if err != nil {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(base64.StdEncoding.EncodeToString(sig)), nil
	}

	// PQCVerify(cPubOuCertRef, cPayload, cSigB64) -> .T./.F.
	//   Falha de verificação é .F. — nunca erro de runtime (hot path).
	natives["PQCVERIFY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ref := getArgString(args, 0, "")
		payload := getArgString(args, 1, "")
		sigB64 := getArgString(args, 2, "")
		sig, err := base64.StdEncoding.DecodeString(sigB64)
		if err != nil || ref == "" {
			return advplrt.NewBool(false), nil
		}
		alg, pub, err := pqLoadPublic(ref)
		if err != nil {
			return advplrt.NewBool(false), nil
		}
		return advplrt.NewBool(pqc.Verify(alg, pub, []byte(payload), sig) == nil), nil
	}

	// PQCSeal(cKemPubRef, cPlainB64) -> cEnvelopeJson | ""
	natives["PQCSEAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ref := getArgString(args, 0, "")
		plainB64 := getArgString(args, 1, "")
		plain, err := base64.StdEncoding.DecodeString(plainB64)
		if err != nil || ref == "" {
			return advplrt.NewString(""), nil
		}
		alg, pub, err := pqLoadPublic(ref)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		env, err := pqc.Seal(alg, pub, plain)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		body, err := json.Marshal(env)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(string(body)), nil
	}

	// PQCOpen(cKemKeyRef, cEnvelopeJson) -> cPlainB64 | ""
	natives["PQCOPEN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ref := getArgString(args, 0, "")
		envJSON := getArgString(args, 1, "")
		var env pqc.EncryptionEnvelope
		if err := json.Unmarshal([]byte(envJSON), &env); err != nil || ref == "" {
			return advplrt.NewString(""), nil
		}
		kp, err := pqLoadKeyPair(ref)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		plain, err := pqc.Open(kp.Algorithm, kp.Private, &env)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(base64.StdEncoding.EncodeToString(plain)), nil
	}

	// PQCPubFpr(cPubOuCertRef) -> cFingerprint | ""
	natives["PQCPUBFPR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ref := getArgString(args, 0, "")
		if ref == "" {
			return advplrt.NewString(""), nil
		}
		alg, pub, err := pqLoadPublic(ref)
		if err != nil {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(pqc.PublicKeyFingerprint(alg, pub)), nil
	}
}
