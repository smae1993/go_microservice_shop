package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	Subject string `json:"sub"`
	Expires int64  `json:"exp"`
	Issuer  string `json:"iss"`
}

var enc = base64.RawURLEncoding

const header = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"

func Issue(secret, subject string, now time.Time) string {
	b, _ := json.Marshal(Claims{subject, now.Add(2 * time.Hour).Unix(), "shop-demo"})
	s := header + "." + enc.EncodeToString(b)
	return s + "." + sign(secret, s)
}
func sign(secret, s string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(s))
	return enc.EncodeToString(h.Sum(nil))
}
func Verify(secret, token string, now time.Time) (string, error) {
	p := strings.Split(token, ".")
	bad := errors.New("invalid token")
	if len(secret) < 32 || len(p) != 3 || p[0] != header || !hmac.Equal([]byte(p[2]), []byte(sign(secret, p[0]+"."+p[1]))) {
		return "", bad
	}
	b, e := enc.DecodeString(p[1])
	var c Claims
	if e != nil || json.Unmarshal(b, &c) != nil || c.Subject == "" || c.Issuer != "shop-demo" || c.Expires <= now.Unix() {
		return "", bad
	}
	return c.Subject, nil
}
