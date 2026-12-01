package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
)

// TOTPRequired reports whether a password login must be followed by a TOTP
// code: the user has a confirmed device. (v1 keys were migrated 2026-12-01.)
func TOTPRequired(authUserID uint) bool {
	var n int64
	db.DB.Model(&models.TotpDevice{}).Where("user_id = ? AND confirmed = ?", authUserID, true).Count(&n)
	return n > 0
}

const totpChallengeTTL = 5 * time.Minute

// TOTPChallenge is handed out after a correct password; the TOTP / backup-code
// step must present it, so a code alone never replaces the password.
func TOTPChallenge(authUserID uint) string {
	payload := fmt.Sprintf("%d.%d", authUserID, time.Now().Add(totpChallengeTTL).Unix())
	return payload + "." + totpChallengeMAC(payload)
}

// ValidTOTPChallenge checks the token is unexpired, untampered and for this user.
func ValidTOTPChallenge(token string, authUserID uint) bool {
	i := strings.LastIndexByte(token, '.')
	if i < 0 || !hmac.Equal([]byte(token[i+1:]), []byte(totpChallengeMAC(token[:i]))) {
		return false
	}
	uid, exp, ok := strings.Cut(token[:i], ".")
	expUnix, err := strconv.ParseInt(exp, 10, 64)
	return ok && err == nil && uid == strconv.FormatUint(uint64(authUserID), 10) && time.Now().Unix() < expUnix
}

func totpChallengeMAC(payload string) string {
	m := hmac.New(sha256.New, []byte("totp-challenge:"+config.C.App.SecretKey))
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
