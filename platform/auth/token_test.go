package auth

import (
	"testing"
	"time"
)

func TestToken(t *testing.T) {
	now := time.Now()
	key := "a-very-long-demo-key-at-least-32-bytes"
	token := Issue(key, "user", now)
	u, e := Verify(key, token, now)
	if e != nil || u != "user" {
		t.Fatal(u, e)
	}
	if _, e = Verify(key, token, now.Add(2*time.Hour)); e == nil {
		t.Fatal("expired token accepted")
	}
	if _, e = Verify(key, token+"x", now); e == nil {
		t.Fatal("tampered token accepted")
	}
}
