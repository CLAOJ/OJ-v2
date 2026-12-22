package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

const (
	// confirmationLifetime is how long a code may be used.
	confirmationLifetime = 10 * time.Minute
	// confirmationCodeBytes is the randomness behind one code.
	confirmationCodeBytes = 8
)

// Confirmer hands out one-time codes for requests that change something. Codes
// live in memory only, so a restart makes every outstanding code unusable. It
// is safe for concurrent use.
type Confirmer struct {
	mu    sync.Mutex
	now   func() time.Time
	codes map[string]confirmation
}

// confirmation is one issued code.
type confirmation struct {
	fingerprint string
	expires     time.Time
}

// NewConfirmer returns a confirmer that reads the current time.
func NewConfirmer() *Confirmer {
	return &Confirmer{now: time.Now}
}

// Issue drops expired codes, makes a new code for one request and returns it.
func (c *Confirmer) Issue(fingerprint string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dropExpired()
	for {
		code := newConfirmationCode(c.now)
		if _, taken := c.codes[code]; taken {
			continue // practically impossible, but one code is one request
		}
		c.codes[code] = confirmation{fingerprint: fingerprint, expires: c.now().Add(confirmationLifetime)}
		return code
	}
}

// Use accepts one code for one request. The code is dropped either way, so a
// code that was sent for the wrong request cannot be used again.
func (c *Confirmer) Use(code, fingerprint string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	issued, ok := c.codes[code]
	delete(c.codes, code)
	switch {
	case !ok:
		return fmt.Errorf("the confirmation code %q is not known: it was already used, or the server restarted; ask for a new preview", code)
	case issued.expires.Before(c.now()):
		return fmt.Errorf("the confirmation code %q is older than %s; ask for a new preview", code, confirmationLifetime)
	case issued.fingerprint != fingerprint:
		return fmt.Errorf("the confirmation code %q belongs to a different request; ask for a new preview", code)
	}
	return nil
}

// dropExpired empties the memory spent on codes nobody used.
func (c *Confirmer) dropExpired() {
	if c.codes == nil {
		c.codes = map[string]confirmation{}
		return
	}
	now := c.now()
	for code, issued := range c.codes {
		if issued.expires.Before(now) {
			delete(c.codes, code)
		}
	}
}

// newConfirmationCode makes one code. crypto/rand can fail only if the system
// has no randomness at all, and then the time is the only thing left.
func newConfirmationCode(now func() time.Time) string {
	buf := make([]byte, confirmationCodeBytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("confirm-%d", now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// fingerprint is one digest of the parts of a request, so a code matches exactly
// that request. Map keys are sorted by encoding/json, so the same request always
// gives the same digest.
func fingerprint(parts ...any) string {
	data, err := json.Marshal(parts)
	if err != nil {
		return fmt.Sprintf("%v", parts)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
