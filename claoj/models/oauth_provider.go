package models

import "time"

// The tables behind "Sign in with CLAOJ" (package oidcprovider), where CLAOJ is
// the provider. oauth_user_link is the opposite direction and unrelated.

// OAuthClient is one app that may offer "Sign in with CLAOJ".
type OAuthClient struct {
	ID           string    `gorm:"column:id;primaryKey;size:32"`
	Name         string    `gorm:"column:name;size:100;not null"`
	Website      string    `gorm:"column:website;size:255;not null"`
	SecretHash   string    `gorm:"column:secret_hash;size:64;not null"` // SHA-256 hex; "" for an app without a secret
	RedirectURIs []string  `gorm:"column:redirect_uris;type:text;serializer:json;not null"`
	AllowEmail   bool      `gorm:"column:allow_email;not null"`
	Enabled      bool      `gorm:"column:enabled;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
}

func (OAuthClient) TableName() string { return "oauth_client" }

// OAuthGrant is one user's permission for one app. Deleting it, with its tokens,
// ends the app's access.
type OAuthGrant struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    uint      `gorm:"column:user_id;not null;uniqueIndex:idx_oauth_grant_user_client,priority:1"` // auth_user.id
	ClientID  string    `gorm:"column:client_id;size:32;not null;uniqueIndex:idx_oauth_grant_user_client,priority:2;index"`
	Scopes    []string  `gorm:"column:scopes;type:text;serializer:json;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	LastUsed  time.Time `gorm:"column:last_used;not null"`
}

func (OAuthGrant) TableName() string { return "oauth_grant" }

// OAuthToken is one access or refresh token. Family is one sign-in: a user can
// have the same app on two computers.
type OAuthToken struct {
	Hash      string     `gorm:"column:hash;primaryKey;size:64"` // SHA-256 hex, never the token
	GrantID   uint       `gorm:"column:grant_id;not null;index"`
	Family    string     `gorm:"column:family;size:32;not null;index"`
	Refresh   bool       `gorm:"column:refresh;not null"`
	Scopes    []string   `gorm:"column:scopes;type:text;serializer:json;not null"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null"`
	RotatedAt *time.Time `gorm:"column:rotated_at"` // when a refresh token was first replaced
}

func (OAuthToken) TableName() string { return "oauth_token" }

// OAuthKey is the key that signs ID tokens. There is only row 1.
type OAuthKey struct {
	ID         uint   `gorm:"column:id;primaryKey;autoIncrement:false"`
	KeyID      string `gorm:"column:key_id;size:32;not null"`
	PrivateKey string `gorm:"column:private_key;type:text;not null"` // encrypted
}

func (OAuthKey) TableName() string { return "oauth_key" }
