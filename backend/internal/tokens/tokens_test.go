package tokens

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"time"
)

func TestGenerateToken(t *testing.T) {
	token, err := GenerateToken(7, time.Hour, ScopeAuth)
	if err != nil {
		t.Fatal(err)
	}

	if token.UserID != 7 || token.Scope != ScopeAuth {
		t.Fatalf("wrong token owner or scope: %+v", token)
	}

	// 32 random bytes, base32 without padding.
	if len(token.PlainText) != 52 {
		t.Fatalf("got a %d character token, want 52", len(token.PlainText))
	}

	wantHash := sha256.Sum256([]byte(token.PlainText))
	if !bytes.Equal(token.Hash, wantHash[:]) {
		t.Fatal("stored hash is not the sha256 of the plain text token")
	}

	if d := time.Until(token.Expiry); d < 59*time.Minute || d > 61*time.Minute {
		t.Fatalf("expiry is %v away, want about one hour", d)
	}

	other, err := GenerateToken(7, time.Hour, ScopeAuth)
	if err != nil {
		t.Fatal(err)
	}
	if other.PlainText == token.PlainText {
		t.Fatal("two generated tokens are identical")
	}
}
