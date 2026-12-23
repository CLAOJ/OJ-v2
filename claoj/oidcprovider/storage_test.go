package oidcprovider

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
	"gorm.io/gorm"
)

const (
	quizID     = "quiz"
	quizSecret = "quiz-secret"
	challenge  = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

type fixture struct {
	*Storage
	db   *gorm.DB
	mr   *miniredis.Miniredis
	user models.AuthUser
	at   time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureOn(t, testDB(t))
}

func newFixtureOn(t *testing.T, database *gorm.DB) *fixture {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })
	storage, err := newStorage(database, client)
	require.NoError(t, err)

	f := &fixture{Storage: storage, db: database, mr: mr, at: time.Now()}
	storage.now = func() time.Time { return f.at }
	f.user = models.AuthUser{Username: "alice", Email: "alice@example.com", IsActive: true}
	require.NoError(t, database.Create(&f.user).Error)
	require.NoError(t, database.Create(&models.Profile{UserID: f.user.ID, UsernameDisplayOverride: "Alice A."}).Error)
	require.NoError(t, database.Create(&models.OAuthClient{
		ID: quizID, Name: "Quiz Site", Website: "https://quiz.example.com", SecretHash: hashText(quizSecret),
		RedirectURIs: []string{"https://quiz.example.com/cb"}, AllowEmail: true, Enabled: true, CreatedAt: time.Now(),
	}).Error)
	return f
}

func (f *fixture) pass(d time.Duration) {
	f.at = f.at.Add(d)
	f.mr.FastForward(d)
}

func ask(client string, scopes ...string) *oidc.AuthRequest {
	return &oidc.AuthRequest{
		ClientID: client, RedirectURI: "https://quiz.example.com/cb", ResponseType: oidc.ResponseTypeCode,
		Scopes: append([]string{"openid"}, scopes...), State: "st", Nonce: "no",
		CodeChallenge: challenge, CodeChallengeMethod: oidc.CodeChallengeMethodS256,
	}
}

// code goes from a request to an allowed code.
func (f *fixture) code(t *testing.T, client string, scopes ...string) string {
	t.Helper()
	ctx := context.Background()
	req, err := f.CreateAuthRequest(ctx, ask(client, scopes...), "")
	require.NoError(t, err)
	approved, err := f.Approve(ctx, req.GetID(), f.user.ID)
	require.NoError(t, err)
	require.True(t, approved.Done())
	code := "code-" + req.GetID()
	require.NoError(t, f.SaveAuthCode(withApproved(ctx, approved), req.GetID(), code))
	return code
}

// mcp signs the built-in app in and returns its tokens.
func (f *fixture) mcp(t *testing.T) (access, refresh string) {
	t.Helper()
	ctx := context.Background()
	req, err := f.AuthRequestByCode(ctx, f.code(t, BuiltinMCP, ScopeFull, oidc.ScopeOfflineAccess))
	require.NoError(t, err)
	access, refresh, _, err = f.CreateAccessAndRefreshTokens(ctx, req, "")
	require.NoError(t, err)
	return access, refresh
}

func (f *fixture) refresh(token string) (access, refresh string, err error) {
	req, err := f.TokenRequestByRefreshToken(context.Background(), token)
	if err != nil {
		return "", "", err
	}
	access, refresh, _, err = f.CreateAccessAndRefreshTokens(context.Background(), req, token)
	return access, refresh, err
}

func (f *fixture) works(access string) bool {
	_, _, err := f.TokenUser(context.Background(), access)
	return err == nil
}

func (f *fixture) grants(t *testing.T) int64 {
	var n int64
	require.NoError(t, f.db.Model(&models.OAuthGrant{}).Count(&n).Error)
	return n
}

func TestOnlyS256(t *testing.T) {
	f := newFixture(t)
	for name, change := range map[string]func(*oidc.AuthRequest){
		"no challenge": func(r *oidc.AuthRequest) { r.CodeChallenge, r.CodeChallengeMethod = "", "" },
		"plain":        func(r *oidc.AuthRequest) { r.CodeChallengeMethod = oidc.CodeChallengeMethodPlain },
		"no method":    func(r *oidc.AuthRequest) { r.CodeChallengeMethod = "" },
	} {
		for _, client := range []string{quizID, BuiltinMCP} {
			r := ask(client)
			change(r)
			_, err := f.CreateAuthRequest(context.Background(), r, "")
			require.ErrorIs(t, err, oidc.ErrInvalidRequest(), "%s %s", client, name)
		}
	}
}

func TestUnsupportedRequestsAreRefused(t *testing.T) {
	f := newFixture(t)
	for name, c := range map[string]struct {
		change func(*oidc.AuthRequest)
		want   error
	}{
		"prompt none":  {func(r *oidc.AuthRequest) { r.Prompt = []string{"none"} }, oidc.ErrLoginRequired()},
		"max age":      {func(r *oidc.AuthRequest) { r.MaxAge = oidc.NewMaxAge(5) }, oidc.ErrInvalidRequest()},
		"form post":    {func(r *oidc.AuthRequest) { r.ResponseMode = oidc.ResponseModeFormPost }, oidc.ErrInvalidRequest()},
		"fragment":     {func(r *oidc.AuthRequest) { r.ResponseMode = oidc.ResponseModeFragment }, oidc.ErrInvalidRequest()},
		"no openid":    {func(r *oidc.AuthRequest) { r.Scopes = []string{"profile"} }, oidc.ErrInvalidScope()},
		"unknown user": {func(r *oidc.AuthRequest) { r.ClientID = "nobody" }, oidc.ErrInvalidRequest()},
	} {
		r := ask(quizID)
		c.change(r)
		_, err := f.CreateAuthRequest(context.Background(), r, "")
		require.ErrorIs(t, err, c.want, name)
	}
}

func TestScopesAreCutToTheApp(t *testing.T) {
	f := newFixture(t)
	all := []string{"profile", "email", "phone", ScopeFull, "offline_access"}
	req, err := f.CreateAuthRequest(context.Background(), ask(quizID, all...), "")
	require.NoError(t, err)
	require.Equal(t, []string{"openid", "profile", "email"}, req.GetScopes())

	require.NoError(t, f.db.Model(&models.OAuthClient{}).Where("id = ?", quizID).Update("allow_email", false).Error)
	req, err = f.CreateAuthRequest(context.Background(), ask(quizID, all...), "")
	require.NoError(t, err)
	require.Equal(t, []string{"openid", "profile"}, req.GetScopes())

	req, err = f.CreateAuthRequest(context.Background(), ask(BuiltinMCP, all...), "")
	require.NoError(t, err)
	require.Equal(t, []string{"openid", "profile", ScopeFull, "offline_access"}, req.GetScopes())
}

func TestCodeWorksOnceAndReplayEndsTheGrant(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	code := f.code(t, quizID, "profile")
	req, err := f.AuthRequestByCode(ctx, code)
	require.NoError(t, err)
	require.Equal(t, strconv.Itoa(int(f.user.ID)), req.GetSubject())
	access, _, err := f.CreateAccessToken(ctx, req)
	require.NoError(t, err)
	require.True(t, f.works(access))

	_, err = f.AuthRequestByCode(ctx, code)
	require.Error(t, err)
	require.False(t, f.works(access))
	require.Zero(t, f.grants(t))
}

func TestReplayBeforeTheTokensAreMade(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	code := f.code(t, quizID)
	req, err := f.AuthRequestByCode(ctx, code)
	require.NoError(t, err)
	_, err = f.AuthRequestByCode(ctx, code)
	require.Error(t, err)
	_, _, err = f.CreateAccessToken(ctx, req)
	require.Error(t, err)
}

func TestExpiredCodeEndsNothing(t *testing.T) {
	f := newFixture(t)
	code := f.code(t, quizID)
	f.pass(61 * time.Second)
	_, err := f.AuthRequestByCode(context.Background(), code)
	require.Error(t, err)
	require.EqualValues(t, 1, f.grants(t))
}

func TestRequestIsAnsweredOnce(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	open := func() string {
		req, err := f.CreateAuthRequest(ctx, ask(quizID), "")
		require.NoError(t, err)
		return req.GetID()
	}
	id := open()
	require.Error(t, f.SaveAuthCode(ctx, id, "x"), "nobody allowed it yet")
	_, err := f.Approve(ctx, id, f.user.ID)
	require.NoError(t, err)
	_, err = f.Approve(ctx, id, f.user.ID)
	require.Error(t, err)

	id = open()
	_, err = f.Take(ctx, id)
	require.NoError(t, err)
	_, err = f.Approve(ctx, id, f.user.ID)
	require.Error(t, err)

	id = open()
	f.pass(16 * time.Minute)
	_, err = f.Approve(ctx, id, f.user.ID)
	require.Error(t, err)
}

// Two users answer the same sign-in at once: one wins, and the code is theirs.
func TestTwoUsersCannotShareASignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bob := models.AuthUser{Username: "bob", Email: "bob@example.com", IsActive: true}
	require.NoError(t, f.db.Create(&bob).Error)
	req, err := f.CreateAuthRequest(ctx, ask(quizID), "")
	require.NoError(t, err)
	alices, err := f.Approve(ctx, req.GetID(), f.user.ID)
	require.NoError(t, err)
	_, err = f.Approve(ctx, req.GetID(), bob.ID)
	require.Error(t, err)
	require.NoError(t, f.SaveAuthCode(withApproved(ctx, alices), req.GetID(), "code"))
	got, err := f.AuthRequestByCode(ctx, "code")
	require.NoError(t, err)
	require.Equal(t, subjectOf(f.user.ID), got.GetSubject())
}

func TestApproveAddsScopesToOneGrant(t *testing.T) {
	f := newFixture(t)
	f.code(t, quizID, "profile")
	f.code(t, quizID, "email")
	var grant models.OAuthGrant
	require.NoError(t, f.db.First(&grant).Error)
	require.EqualValues(t, 1, f.grants(t))
	require.ElementsMatch(t, []string{"openid", "profile", "email"}, grant.Scopes)
}

func TestRefreshGraceAndReuse(t *testing.T) {
	f := newFixture(t)
	otherAccess, otherRefresh := f.mcp(t)
	_, first := f.mcp(t)
	_, second, err := f.refresh(first)
	require.NoError(t, err)

	f.pass(59 * time.Second)
	access, third, err := f.refresh(first)
	require.NoError(t, err, "a client that lost the answer may ask again")
	require.True(t, f.works(access))

	f.pass(2 * time.Second)
	_, _, err = f.refresh(first)
	require.Error(t, err)
	for _, token := range []string{second, third} {
		_, _, err = f.refresh(token)
		require.Error(t, err, "the whole sign-in is over")
	}
	require.False(t, f.works(access))
	require.True(t, f.works(otherAccess), "the other computer keeps working")
	_, _, err = f.refresh(otherRefresh)
	require.NoError(t, err)
}

func TestLifetimes(t *testing.T) {
	f := newFixture(t)
	access, refresh := f.mcp(t)
	f.pass(59 * time.Minute)
	require.True(t, f.works(access))
	f.pass(2 * time.Minute)
	require.False(t, f.works(access))

	f.pass(29 * 24 * time.Hour)
	_, refresh, err := f.refresh(refresh)
	require.NoError(t, err)
	f.pass(29 * 24 * time.Hour)
	_, refresh, err = f.refresh(refresh)
	require.NoError(t, err, "30 days count from the last use")
	f.pass(31 * 24 * time.Hour)
	_, _, err = f.refresh(refresh)
	require.Error(t, err)
}

func TestTokensDieWith(t *testing.T) {
	for name, end := range map[string]func(*fixture) error{
		"app off": func(f *fixture) error {
			return f.db.Model(&models.OAuthClient{}).Where("id = ?", BuiltinMCP).Update("enabled", false).Error
		},
		"user inactive": func(f *fixture) error {
			return f.db.Model(&models.AuthUser{}).Where("id = ?", f.user.ID).Update("is_active", false).Error
		},
		"grant deleted": func(f *fixture) error { return DeleteGrants(f.db, "user_id = ?", f.user.ID) },
	} {
		f := newFixture(t)
		access, refresh := f.mcp(t)
		require.True(t, f.works(access), name)
		require.NoError(t, end(f), name)
		require.False(t, f.works(access), name)
		_, _, err := f.refresh(refresh)
		require.Error(t, err, name)
		require.Error(t, f.SetUserinfoFromToken(context.Background(), &oidc.UserInfo{}, access, "", ""), name)
	}
}

func TestKindsDoNotMix(t *testing.T) {
	f := newFixture(t)
	access, refresh := f.mcp(t)
	require.False(t, f.works(refresh))
	_, _, err := f.refresh(access)
	require.Error(t, err)
}

func TestEmptyTokenIDIsRefused(t *testing.T) {
	f := newFixture(t)
	f.mcp(t)
	require.False(t, f.works(""))
	require.Error(t, f.SetUserinfoFromToken(context.Background(), &oidc.UserInfo{}, "", "1", ""))
}

func TestTokenUserKnowsFullAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	access, _ := f.mcp(t)
	user, full, err := f.TokenUser(ctx, access)
	require.NoError(t, err)
	require.True(t, full)
	require.Equal(t, "alice", user.Username)

	req, err := f.AuthRequestByCode(ctx, f.code(t, quizID, "profile", ScopeFull))
	require.NoError(t, err)
	access, _, err = f.CreateAccessToken(ctx, req)
	require.NoError(t, err)
	_, full, err = f.TokenUser(ctx, access)
	require.NoError(t, err)
	require.False(t, full)
}

func TestUserinfoFollowsTheScopes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	read := func(scopes ...string) *oidc.UserInfo {
		req, err := f.AuthRequestByCode(ctx, f.code(t, quizID, scopes...))
		require.NoError(t, err)
		access, _, err := f.CreateAccessToken(ctx, req)
		require.NoError(t, err)
		info := &oidc.UserInfo{}
		require.NoError(t, f.SetUserinfoFromToken(ctx, info, access, "", ""))
		return info
	}
	sub := strconv.Itoa(int(f.user.ID))
	require.Equal(t, &oidc.UserInfo{Subject: sub}, read())
	require.Equal(t, &oidc.UserInfo{Subject: sub, UserInfoProfile: oidc.UserInfoProfile{PreferredUsername: "alice", Name: "Alice A."}}, read("profile"))
	info := read("email")
	require.Equal(t, "alice@example.com", info.Email)
	require.False(t, bool(info.EmailVerified), "CLAOJ does not know it")
	require.Empty(t, info.PreferredUsername)

	require.NoError(t, f.db.Model(&models.Profile{}).Where("user_id = ?", f.user.ID).Update("username_display_override", "").Error)
	require.Equal(t, "alice", read("profile").Name)
}

func TestEmailStopsWhenTheAppMayNotHaveIt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	req, err := f.AuthRequestByCode(ctx, f.code(t, quizID, "email"))
	require.NoError(t, err)
	access, _, err := f.CreateAccessToken(ctx, req)
	require.NoError(t, err)
	require.NoError(t, f.db.Model(&models.OAuthClient{}).Where("id = ?", quizID).Update("allow_email", false).Error)
	info := &oidc.UserInfo{}
	require.NoError(t, f.SetUserinfoFromToken(ctx, info, access, "", ""))
	require.Empty(t, info.Email)
}

func TestSecrets(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.AuthorizeClientIDSecret(ctx, quizID, quizSecret))
	require.Error(t, f.AuthorizeClientIDSecret(ctx, quizID, "wrong"))
	require.Error(t, f.AuthorizeClientIDSecret(ctx, quizID, ""))
	require.Error(t, f.AuthorizeClientIDSecret(ctx, "nobody", quizSecret))
}

func TestNoSecretNeverAuthenticates(t *testing.T) {
	f := newFixture(t)
	require.Error(t, f.AuthorizeClientIDSecret(context.Background(), BuiltinMCP, ""))
	require.Error(t, f.AuthorizeClientIDSecret(context.Background(), BuiltinMCP, "x"))
}

func TestRevokeEndsOneSignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	otherAccess, _ := f.mcp(t)
	access, refresh := f.mcp(t)

	_, _, err := f.GetRefreshTokenInfo(ctx, BuiltinMCP, "unknown")
	require.ErrorIs(t, err, op.ErrInvalidRefreshToken)
	subject, id, err := f.GetRefreshTokenInfo(ctx, BuiltinMCP, refresh)
	require.NoError(t, err)
	require.NotNil(t, f.RevokeToken(ctx, id, subject, quizID), "another app's token")
	require.True(t, f.works(access))
	require.Nil(t, f.RevokeToken(ctx, id, subject, BuiltinMCP))
	require.False(t, f.works(access))
	require.True(t, f.works(otherAccess))
	require.Nil(t, f.RevokeToken(ctx, "unknown", "", BuiltinMCP), "revoking twice is fine")
}

func TestCreateAfterRemoveFails(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	req, err := f.AuthRequestByCode(ctx, f.code(t, quizID))
	require.NoError(t, err)
	require.NoError(t, DeleteGrants(f.db, "client_id = ?", quizID))
	_, _, err = f.CreateAccessToken(ctx, req)
	require.Error(t, err)

	_, refresh := f.mcp(t)
	again, err := f.TokenRequestByRefreshToken(ctx, refresh)
	require.NoError(t, err)
	require.NoError(t, DeleteGrants(f.db, "user_id = ?", f.user.ID))
	_, _, _, err = f.CreateAccessAndRefreshTokens(ctx, again, refresh)
	require.Error(t, err)
	var left int64
	require.NoError(t, f.db.Model(&models.OAuthToken{}).Count(&left).Error)
	require.Zero(t, left)
}

func TestNothingStoredInClear(t *testing.T) {
	f := newFixture(t)
	access, refresh := f.mcp(t)
	code := f.code(t, quizID, "email")

	stored := f.mr.Dump()
	for _, rows := range []any{&[]models.OAuthToken{}, &[]models.OAuthGrant{}, &[]models.OAuthClient{}, &[]models.OAuthKey{}} {
		require.NoError(t, f.db.Find(rows).Error)
		raw, err := json.Marshal(rows)
		require.NoError(t, err)
		stored += string(raw)
	}
	// miniredis cuts long values in Dump, so read them whole too.
	for _, key := range f.mr.Keys() {
		value, _ := f.mr.Get(key)
		stored += key + value
	}
	for name, secret := range map[string]string{"access": access, "refresh": refresh, "code": code, "secret": quizSecret} {
		require.False(t, strings.Contains(stored, secret), "%s is stored", name)
	}
	require.Contains(t, stored, hashText(access))
}

func TestExpiredTokensAreCleanedUp(t *testing.T) {
	f := newFixture(t)
	f.mcp(t)
	f.pass(31 * 24 * time.Hour)
	f.mcp(t)
	var left int64
	require.NoError(t, f.db.Model(&models.OAuthToken{}).Count(&left).Error)
	require.EqualValues(t, 2, left)
}

func TestLastUsedMoves(t *testing.T) {
	f := newFixture(t)
	access, _ := f.mcp(t)
	f.pass(20 * time.Minute)
	require.True(t, f.works(access))
	var grant models.OAuthGrant
	require.NoError(t, f.db.First(&grant).Error)
	require.WithinDuration(t, f.at, grant.LastUsed, time.Second)
}

func TestJWTDoorsAreClosed(t *testing.T) {
	f := newFixture(t)
	_, err := f.GetKeyByIDAndClientID(context.Background(), "k", quizID)
	require.Error(t, err)
	_, err = f.ValidateJWTProfileScopes(context.Background(), "1", []string{"openid"})
	require.Error(t, err)
}
