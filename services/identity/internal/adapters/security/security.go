package security

import (
	"time"

	"golang.org/x/crypto/bcrypt"

	"shop/platform/auth"
)

type Password struct{}

func (Password) Hash(s string) (string, error) {
	b, e := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(b), e
}
func (Password) Matches(hash, s string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(s)) == nil
}

type Tokens struct{ Secret string }

func (t Tokens) Issue(id string) string { return auth.Issue(t.Secret, id, time.Now()) }
