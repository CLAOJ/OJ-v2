// Package oidcprovider makes CLAOJ an OpenID Connect provider: "Sign in with
// CLAOJ" for other sites, and the browser sign-in of claoj-mcp. The protocol is
// zitadel/oidc; this package is its storage, its rules and its routes. Package
// oauth is the opposite direction (signing in to CLAOJ with Google or GitHub).
package oidcprovider

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"github.com/go-jose/go-jose/v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BuiltinMCP is the app the server creates for claoj-mcp.
const BuiltinMCP = "claoj-mcp"

const signingKeyRow = 1

// deriveKey gives one independent key per purpose from the server's secret.
func deriveKey(purpose string) [32]byte {
	raw, err := hkdf.Key(sha256.New, []byte(config.C.App.SecretKey), nil, "claoj "+purpose, 32)
	if err != nil {
		panic(err) // only for a length HKDF cannot give
	}
	return [32]byte(raw)
}

func randomHex(size int) string {
	buf := make([]byte, size)
	rand.Read(buf) // never fails since Go 1.24
	return hex.EncodeToString(buf)
}

func hashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// signingKey is the RSA key of the ID tokens. It is op.SigningKey; publicKey is
// the op.Key other sites read.
type signingKey struct {
	id      string
	private *rsa.PrivateKey
}

func (k *signingKey) SignatureAlgorithm() jose.SignatureAlgorithm { return jose.RS256 }
func (k *signingKey) Key() any                                    { return k.private }
func (k *signingKey) ID() string                                  { return k.id }

type publicKey struct{ *signingKey }

func (k publicKey) Algorithm() jose.SignatureAlgorithm { return jose.RS256 }
func (k publicKey) Use() string                        { return "sig" }
func (k publicKey) Key() any                           { return &k.private.PublicKey }

// loadSigningKey reads the key, and makes it on the first start. A key that no
// longer decrypts (the server's secret changed) is replaced: sites read the new
// one from the keys address.
func loadSigningKey(db *gorm.DB) (*signingKey, error) {
	var row models.OAuthKey
	err := db.First(&row, signingKeyRow).Error
	if err == nil {
		key, openErr := openKey(row)
		if openErr == nil {
			return key, nil
		}
		log.Printf("oauth: the signing key cannot be read, making a new one: %v", openErr)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	fresh, err := newKeyRow()
	if err != nil {
		return nil, err
	}
	if row.KeyID == "" {
		err = db.Clauses(clause.OnConflict{DoNothing: true}).Create(&fresh).Error
	} else {
		err = db.Model(&models.OAuthKey{}).Where("id = ? AND key_id = ?", signingKeyRow, row.KeyID).
			Updates(map[string]any{"key_id": fresh.KeyID, "private_key": fresh.PrivateKey}).Error
	}
	if err != nil {
		return nil, err
	}
	// Another server may have won: everyone uses what is stored.
	if err := db.First(&row, signingKeyRow).Error; err != nil {
		return nil, err
	}
	return openKey(row)
}

func newKeyRow() (models.OAuthKey, error) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return models.OAuthKey{}, err
	}
	raw, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return models.OAuthKey{}, err
	}
	gcm, err := keyCipher()
	if err != nil {
		return models.OAuthKey{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	return models.OAuthKey{
		ID: signingKeyRow, KeyID: randomHex(8),
		PrivateKey: base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, raw, nil)),
	}, nil
}

func openKey(row models.OAuthKey) (*signingKey, error) {
	sealed, err := base64.StdEncoding.DecodeString(row.PrivateKey)
	if err != nil {
		return nil, err
	}
	gcm, err := keyCipher()
	if err != nil {
		return nil, err
	}
	if len(sealed) < gcm.NonceSize() {
		return nil, errors.New("the stored key is too short")
	}
	raw, err := gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], nil)
	if err != nil {
		return nil, err
	}
	private, err := parsePrivateKey(raw)
	if err != nil {
		return nil, err
	}
	return &signingKey{id: row.KeyID, private: private}, nil
}

func parsePrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	parsed, err := x509.ParsePKCS8PrivateKey(raw)
	if err != nil {
		return nil, err
	}
	private, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("the stored key is a %T", parsed)
	}
	return private, nil
}

func keyCipher() (cipher.AEAD, error) {
	key := deriveKey("oauth signing key")
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// seedBuiltin adds the claoj-mcp app once. An admin's on/off switch stays.
func seedBuiltin(db *gorm.DB) error {
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.OAuthClient{
		ID: BuiltinMCP, Name: "CLAOJ MCP", Website: "https://github.com/CLAOJ/OJ-v2",
		RedirectURIs: []string{"http://127.0.0.1/callback"}, Enabled: true, CreatedAt: time.Now(),
	}).Error
}
