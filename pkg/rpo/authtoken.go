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

package rpo

// authtoken.go — emissão e verificação de JWT próprio do X-Polio/AdvPP a
// partir de uma autorização `.aut` legada.
//
// Este token NÃO é um compileToken da Aquele-Que-Não-Deve-Ser-Nomeado e NÃO é aceito por nenhum
// AppServer: ele é assinado com uma chave do operador do X-Polio e serve
// apenas para tooling/automação do próprio X-Polio. A KEY do `.aut` nunca é
// copiada para o payload (JWT não é criptografia); entra apenas o seu
// fingerprint SHA-256 para correlação/auditoria.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const authTokenKind = "xpolio-compile-authorization"

// AuthTokenXPolio são os claims específicos do token de autorização do
// X-Polio. Datas usam aaaammdd para facilitar comparação e scripts.
type AuthTokenXPolio struct {
	Kind              string `json:"kind"`
	AuthID            string `json:"aut_id"`
	Generation        string `json:"aut_generation"`
	Validation        string `json:"aut_validation"`
	Permission        int    `json:"permission"`
	OverwriteStandard bool   `json:"overwrite_standard"`
	KeySHA256         string `json:"key_sha256"`
}

// AuthTokenClaims é o payload do JWT próprio do X-Polio.
type AuthTokenClaims struct {
	Issuer    string          `json:"iss"`
	Subject   string          `json:"sub"`
	Audience  string          `json:"aud"`
	IssuedAt  int64           `json:"iat"`
	NotBefore int64           `json:"nbf"`
	ExpiresAt int64           `json:"exp"`
	JWTID     string          `json:"jti"`
	XPolio    AuthTokenXPolio `json:"xpolio"`
}

type authTokenHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

func b64urlJSON(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func signHS256(secret, signingInput string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	return mac.Sum(nil)
}

func randomJWTID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// MintAuthToken emite um JWT HS256 com os claims da autorização `.aut`. O
// `.aut` precisa estar dentro da validade em `now`. `ttl` é a validade do
// token X-Polio (curta por desenho); quem assina é `secret`, escolhido pelo
// operador — não pela Aquele-Que-Não-Deve-Ser-Nomeado.
func MintAuthToken(ak *AuthKey, secret string, now time.Time, ttl time.Duration, issuer, audience string) (string, error) {
	if ak == nil {
		return "", errors.New("autorização .aut ausente")
	}
	if secret == "" {
		return "", errors.New("segredo de assinatura vazio")
	}
	if ttl <= 0 {
		return "", errors.New("ttl deve ser positivo")
	}
	if issuer == "" {
		return "", errors.New("issuer vazio")
	}
	if audience == "" {
		return "", errors.New("audience vazio")
	}
	if err := ak.Validate(now); err != nil {
		return "", fmt.Errorf("não é possível emitir token de uma autorização inválida: %w", err)
	}
	gen := yyyymmdd(ak.Generation)
	val := yyyymmdd(ak.Validation)
	if gen == "" || val == "" {
		return "", errors.New("datas do .aut inválidas")
	}

	nowUnix := now.UTC().Unix()
	fp := sha256.Sum256([]byte(ak.Key))
	jti, err := randomJWTID()
	if err != nil {
		return "", err
	}
	claims := AuthTokenClaims{
		Issuer:    issuer,
		Subject:   ak.ID,
		Audience:  audience,
		IssuedAt:  nowUnix,
		NotBefore: nowUnix,
		ExpiresAt: now.UTC().Add(ttl).Unix(),
		JWTID:     jti,
		XPolio: AuthTokenXPolio{
			Kind:              authTokenKind,
			AuthID:            ak.ID,
			Generation:        gen,
			Validation:        val,
			Permission:        ak.Permission,
			OverwriteStandard: ak.CanOverwriteStandard(),
			KeySHA256:         hex.EncodeToString(fp[:]),
		},
	}

	h, err := b64urlJSON(authTokenHeader{Algorithm: "HS256", Type: "JWT"})
	if err != nil {
		return "", err
	}
	p, err := b64urlJSON(claims)
	if err != nil {
		return "", err
	}
	input := h + "." + p
	sig := base64.RawURLEncoding.EncodeToString(signHS256(secret, input))
	return input + "." + sig, nil
}

// VerifyAuthToken valida formato, assinatura HS256, tipo de token e janela
// nbf/exp, e devolve os claims. Não valida a autenticidade da KEY `.aut`
// perante a Aquele-Que-Não-Deve-Ser-Nomeado — apenas a integridade do token X-Polio.
func VerifyAuthToken(token, secret string, now time.Time) (*AuthTokenClaims, error) {
	if secret == "" {
		return nil, errors.New("segredo de verificação vazio")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("JWT malformado: esperado 3 segmentos")
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("header com base64url inválido")
	}
	var header authTokenHeader
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, errors.New("header não é JSON válido")
	}
	if header.Algorithm != "HS256" {
		return nil, fmt.Errorf("algoritmo não suportado: %q", header.Algorithm)
	}
	if header.Type != "JWT" {
		return nil, fmt.Errorf("typ inválido: %q", header.Type)
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("assinatura com base64url inválido")
	}
	input := parts[0] + "." + parts[1]
	if !hmac.Equal(signHS256(secret, input), sig) {
		return nil, errors.New("assinatura inválida")
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("payload com base64url inválido")
	}
	var claims AuthTokenClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, errors.New("payload não é JSON válido")
	}
	if claims.XPolio.Kind != authTokenKind {
		return nil, fmt.Errorf("kind inesperado: %q", claims.XPolio.Kind)
	}
	nowUnix := now.UTC().Unix()
	if claims.NotBefore == 0 || claims.ExpiresAt == 0 {
		return nil, errors.New("token sem nbf/exp")
	}
	if nowUnix < claims.NotBefore {
		return nil, errors.New("token ainda não é válido (nbf)")
	}
	if nowUnix >= claims.ExpiresAt {
		return nil, errors.New("token expirado")
	}
	return &claims, nil
}
