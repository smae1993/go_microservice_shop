package domain

import "testing"

func TestEmailAndUser(t *testing.T) {
	e, err := NewEmail(" USER@example.com ")
	if err != nil || e.String() != "user@example.com" {
		t.Fatal(e, err)
	}
	if _, err := NewEmail("Display <a@example.com>"); err == nil {
		t.Fatal("not a bare address")
	}
	u, err := NewUser("id", e, "hash")
	if err != nil || u.CanLogin() != nil {
		t.Fatal(err)
	}
	u.Suspend()
	if u.CanLogin() == nil {
		t.Fatal("suspended user")
	}
}
