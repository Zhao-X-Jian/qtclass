// Package authtest 提供测试用 RSA 密钥与 RS256 访问令牌签发工具。
package authtest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"time"

	"github.com/quanttide/qtclass-provider/internal/auth"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/tokenverify"
)

// Key 是测试用签名密钥对及其公钥 PEM。
type Key struct {
	private   *rsa.PrivateKey
	PublicPEM string
}

// Generate 生成一把 2048 位 RSA 测试密钥。
func Generate() (*Key, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return nil, err
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	return &Key{private: priv, PublicPEM: string(pub)}, nil
}

// Sign 签发一个 RS256 访问令牌；claims 未带 exp 时补 1 小时有效期。
func (k *Key) Sign(claims map[string]any) (string, error) {
	payload := make(map[string]any, len(claims)+1)
	for key, value := range claims {
		payload[key] = value
	}
	if _, ok := payload["exp"]; !ok {
		payload["exp"] = time.Now().Add(time.Hour).Unix()
	}
	headerJSON, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(headerJSON) + "." + enc.EncodeToString(payloadJSON)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, k.private, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + enc.EncodeToString(sig), nil
}

// JWKS 返回单键 JWKS JSON（测试 mock 身份云 /jwks 用）。
func (k *Key) JWKS() string {
	enc := base64.RawURLEncoding
	body, err := json.Marshal(map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": "test-key",
			"n":   enc.EncodeToString(k.private.PublicKey.N.Bytes()),
			"e":   enc.EncodeToString(big.NewInt(int64(k.private.PublicKey.E)).Bytes()),
		}},
	})
	if err != nil {
		return "{}"
	}
	return string(body)
}

// Verifier 用测试公钥构建验签器。
func (k *Key) Verifier() (*tokenverify.Verifier, error) {
	return auth.NewVerifier(auth.Config{PublicKey: k.PublicPEM})
}

// Middleware 用测试公钥构建鉴权中间件。
func (k *Key) Middleware() (func(http.Handler) http.Handler, error) {
	v, err := k.Verifier()
	if err != nil {
		return nil, err
	}
	return auth.Middleware(v), nil
}
