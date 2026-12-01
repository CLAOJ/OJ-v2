package auth

import (
	"testing"

	"github.com/CLAOJ/claoj/config"
)

func TestTOTPChallenge(t *testing.T) {
	config.C.App.SecretKey = "k"
	tok := TOTPChallenge(7)
	if !ValidTOTPChallenge(tok, 7) {
		t.Fatal("own token rejected")
	}
	if ValidTOTPChallenge(tok, 8) || ValidTOTPChallenge(tok+"x", 7) || ValidTOTPChallenge("7.99999999999.abc", 7) {
		t.Fatal("bad token accepted")
	}
}
