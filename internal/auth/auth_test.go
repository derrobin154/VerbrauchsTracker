package auth

import (
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	h := HashPassword("correct horse")
	if !CheckPassword(h, "correct horse") {
		t.Error("the right password was rejected")
	}
	if CheckPassword(h, "wrong") || CheckPassword("", "") || CheckPassword("garbage", "x") {
		t.Error("a wrong password was accepted")
	}
	if HashPassword("correct horse") == h {
		t.Error("two hashes of one password must differ")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(2, 50*time.Millisecond)
	if !l.Take("a") || !l.Take("a") || l.Take("a") {
		t.Error("the third attempt must be refused")
	}
	if !l.Take("b") {
		t.Error("keys must be independent")
	}
	time.Sleep(60 * time.Millisecond)
	if !l.Take("a") {
		t.Error("the window must expire")
	}
	l.Reset("a")
	if !l.Take("a") || !l.Take("a") {
		t.Error("reset must clear the count")
	}
}
