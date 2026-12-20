package domain

import (
	"errors"
	"net/mail"
	"strings"
)

type Email struct{ value string }

func NewEmail(raw string) (Email, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	a, e := mail.ParseAddress(s)
	if e != nil || a.Address != s || len(s) > 254 {
		return Email{}, errors.New("invalid email")
	}
	return Email{s}, nil
}
func (e Email) String() string { return e.value }

type User struct {
	id     string
	email  Email
	hash   string
	active bool
}

func NewUser(id string, email Email, hash string) (*User, error) {
	if id == "" || email.value == "" || hash == "" {
		return nil, errors.New("invalid user")
	}
	return &User{id, email, hash, true}, nil
}
func RestoreUser(id string, email Email, hash string, active bool) *User {
	return &User{id, email, hash, active}
}
func (u *User) ID() string   { return u.id }
func (u *User) Email() Email { return u.email }
func (u *User) Hash() string { return u.hash }
func (u *User) Active() bool { return u.active }
func (u *User) Suspend()     { u.active = false }
func (u *User) CanLogin() error {
	if !u.active {
		return errors.New("user suspended")
	}
	return nil
}
