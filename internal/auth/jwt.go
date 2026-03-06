package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidToken   = errors.New("invalid token")
	ErrExpiredToken   = errors.New("token expired")
	ErrInvalidIssuer  = errors.New("invalid issuer")
)

type Claims struct {
	Sub   string         `json:"sub"`
	Iss   string         `json:"iss"`
	Exp   int64          `json:"exp"`
	Extra map[string]any `json:"-"`
}

func Validate(token string, secret []byte, issuer string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	sigInput := parts[0] + "." + parts[1]
	sig, err := base64URLDecode(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(sigInput))
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(sig, expectedSig) {
		return nil, ErrInvalidToken
	}

	payload, err := base64URLDecode(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, ErrInvalidToken
	}

	claims := &Claims{Extra: make(map[string]any)}

	if sub, ok := raw["sub"].(string); ok {
		claims.Sub = sub
	}
	if iss, ok := raw["iss"].(string); ok {
		claims.Iss = iss
	}
	if exp, ok := raw["exp"].(float64); ok {
		claims.Exp = int64(exp)
	}

	for k, v := range raw {
		if k != "sub" && k != "iss" && k != "exp" {
			claims.Extra[k] = v
		}
	}

	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return nil, ErrExpiredToken
	}

	if issuer != "" && claims.Iss != issuer {
		return nil, ErrInvalidIssuer
	}

	return claims, nil
}

func Sign(claims map[string]any, secret []byte) (string, error) {
	header := base64URLEncode([]byte(`{"alg":"HS256","typ":"JWT"}`))

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshaling claims: %w", err)
	}
	encodedPayload := base64URLEncode(payload)

	sigInput := header + "." + encodedPayload
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(sigInput))
	sig := base64URLEncode(mac.Sum(nil))

	return sigInput + "." + sig, nil
}

func base64URLDecode(s string) ([]byte, error) {
	if m := len(s) % 4; m != 0 {
		s += strings.Repeat("=", 4-m)
	}
	return base64.URLEncoding.DecodeString(s)
}

func base64URLEncode(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}
