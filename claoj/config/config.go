package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

// readSecretFromFile reads a secret from a Docker secret file
func readSecretFromFile(filePath string) string {
	if filePath == "" {
		return ""
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Printf("config: warning: failed to read secret file %s: %v", filePath, err)
		return ""
	}
	return strings.TrimSpace(string(data))
}

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	App      AppConfig      `mapstructure:"app"`
	Email    EmailConfig    `mapstructure:"email"`
	OAuth    OAuthConfig    `mapstructure:"oauth"`
	R2       R2Config       `mapstructure:"r2"`
	Notify   NotifyConfig   `mapstructure:"notify"`
}

// NotifyConfig: outbound notifications. Empty webhook = feature off.
type NotifyConfig struct {
	DiscordTicketWebhook string `mapstructure:"discord_ticket_webhook"`
	ContestQuestionEmail string `mapstructure:"contest_question_email"` // gets every question of a contestant; "off" for none
	AdminEmail           string `mapstructure:"admin_email"`            // told of tickets, cheating reports and suggestions; "off" for none
}

// R2Config: Cloudflare R2 (S3 API). Empty = uploads stay on local disk.
type R2Config struct {
	AccountID       string `mapstructure:"account_id"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	Bucket          string `mapstructure:"bucket"`     // public: images
	PublicURL       string `mapstructure:"public_url"` // e.g. https://media.claoj.edu.vn
	PDFBucket       string `mapstructure:"pdf_bucket"` // private: statement PDFs
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // gin mode: debug | release
}

type DatabaseConfig struct {
	DSN string `mapstructure:"dsn"` // full MySQL DSN, e.g. user:pass@tcp(host:3306)/db?charset=utf8mb4&parseTime=True&loc=UTC
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type AppConfig struct {
	SecretKey            string `mapstructure:"secret_key"`
	JwtSecretKey         string `mapstructure:"jwt_secret_key"`
	RequireTotpForAdmins bool   `mapstructure:"require_totp_for_admins"`
	SiteFullURL          string `mapstructure:"site_full_url"`
	AltSiteURLs          string `mapstructure:"alt_site_urls"` // comma-separated fallback origins (e.g. https://claoj.dev) also accepted by CORS and websockets
	DefaultLanguage     string `mapstructure:"default_language"`
	ProblemDataRoot      string `mapstructure:"problem_data_root"` // read-only mount of the judges' problem data (<code>/init.yml + archive); feeds the submission test-case view
	JudgeEnrollKey       string `mapstructure:"judge_enroll_key"`  // lets judges register themselves (jobs.EnrolledJudgeKey); empty turns that off
}

type EmailConfig struct {
	SMTPHost     string `mapstructure:"smtp_host"`
	SMTPPort     int    `mapstructure:"smtp_port"`
	SMTPUser     string `mapstructure:"smtp_user"`
	SMTPPassword string `mapstructure:"smtp_password"`
	FromEmail    string `mapstructure:"from_email"`
	FromName     string `mapstructure:"from_name"`
	NoReply      bool   `mapstructure:"no_reply"` // if true, emails won't be sent (for development)
}

type OAuthConfig struct {
	Google  OAuthProviderConfig `mapstructure:"google"`
	GitHub  OAuthProviderConfig `mapstructure:"github"`
	Discord OAuthProviderConfig `mapstructure:"discord"`
}

type OAuthProviderConfig struct {
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	RedirectURL  string   `mapstructure:"redirect_url"`
	Enabled      bool     `mapstructure:"enabled"`
	Scopes       []string `mapstructure:"scopes"`
}

// DefaultOAuthScopes are used when a provider is configured without scopes.
// They are the minimum each provider needs to return an id and an email.
var DefaultOAuthScopes = map[string][]string{
	"google":  {"openid", "email", "profile"},
	"github":  {"read:user", "user:email"},
	"discord": {"identify", "email"},
}

// DefaultOAuthRedirectURL is where the provider sends the browser back when no
// redirect URL is configured: SITE_URL + /oauth/callback/<provider>.
func DefaultOAuthRedirectURL(provider string) string {
	return strings.TrimRight(C.App.SiteFullURL, "/") + "/oauth/callback/" + provider
}

// SiteOrigins returns SITE_URL plus ALT_SITE_URLS as browser origins (no
// trailing slash). SITE_URL stays the canonical site; the others are fallbacks.
func SiteOrigins() []string {
	out := []string{strings.TrimRight(C.App.SiteFullURL, "/")}
	for _, u := range strings.Split(C.App.AltSiteURLs, ",") {
		if u = strings.TrimRight(strings.TrimSpace(u), "/"); u != "" {
			out = append(out, u)
		}
	}
	return out
}

// oauthRedirectWarnings lists the enabled providers whose redirect URL would be
// built from an empty SITE_URL. DefaultOAuthRedirectURL then yields a relative
// path (/oauth/callback/<provider>), which every provider rejects: the flow
// fails at the provider with an error the user cannot act on, so say so at
// startup instead. The provider is only reported, never disabled.
func oauthRedirectWarnings() []string {
	if strings.TrimSpace(C.App.SiteFullURL) != "" {
		return nil
	}

	providers := []struct {
		name string
		cfg  OAuthProviderConfig
	}{
		{"google", C.OAuth.Google},
		{"github", C.OAuth.GitHub},
		{"discord", C.OAuth.Discord},
	}

	var warnings []string
	for _, p := range providers {
		if !p.cfg.Enabled || strings.TrimSpace(p.cfg.RedirectURL) != "" {
			continue
		}
		warnings = append(warnings, fmt.Sprintf(
			"oauth.%s is enabled but neither oauth.%s.redirect_url nor SITE_URL is set; "+
				"the redirect URL will be relative (%q), which %s will reject",
			p.name, p.name, DefaultOAuthRedirectURL(p.name), p.name))
	}
	return warnings
}

// WarnOAuthRedirectURLs logs oauthRedirectWarnings once at startup.
func WarnOAuthRedirectURLs() {
	for _, warning := range oauthRedirectWarnings() {
		log.Printf("config: WARNING - %s", warning)
	}
}

var C Config

// Load reads configuration from environment variables.
//
// Priority (highest to lowest):
//  1. Direct environment variables (DATABASE_URL, SECRET_KEY, etc.)
//  2. Prefixed environment variables (CLAOJ_DATABASE_DSN, CLAOJ_APP_SECRET_KEY)
//  3. .env file (loaded via godotenv)
//  4. Default values
//
// Example:
//
//	DATABASE_URL=user:pass@tcp(127.0.0.1:3306)/claoj?parseTime=True
//	REDIS_URL=127.0.0.1:6379
//	SECRET_KEY=your-secret-key
//	SITE_URL=http://localhost:3000
func Load() {
	// Load .env file if it exists (optional)
	if _, err := os.Stat(".env"); err == nil {
		if err := gotenv.Load(".env"); err != nil {
			log.Printf("config: warning: failed to load .env file: %v", err)
		}
	} else if _, err := os.Stat("../.env"); err == nil {
		// Support loading from parent directory (for Docker)
		if err := gotenv.Load("../.env"); err != nil {
			log.Printf("config: warning: failed to load ../.env file: %v", err)
		}
	}

	v := viper.New()

	// defaults
	v.SetDefault("server.port", "8081")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("database.dsn", "")
	v.SetDefault("redis.addr", "127.0.0.1:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("app.secret_key", "changeme")
	v.SetDefault("app.jwt_secret_key", "") // Defaults to secret_key if not set
	v.SetDefault("app.require_totp_for_admins", false)
	v.SetDefault("app.site_full_url", "http://localhost:8081")
	v.SetDefault("app.default_language", "py3")
	v.SetDefault("app.problem_data_root", "")
	v.SetDefault("email.smtp_host", "")
	v.SetDefault("email.smtp_port", 587)
	v.SetDefault("email.smtp_user", "")
	v.SetDefault("email.smtp_password", "")
	v.SetDefault("email.from_email", "noreply@claoj.edu.vn")
	v.SetDefault("email.from_name", "CLAOJ")
	v.SetDefault("email.no_reply", true)

	// OAuth defaults
	v.SetDefault("oauth.google.client_id", "")
	v.SetDefault("oauth.google.client_secret", "")
	v.SetDefault("oauth.google.redirect_url", "")
	v.SetDefault("oauth.google.enabled", false)
	v.SetDefault("oauth.github.client_id", "")
	v.SetDefault("oauth.github.client_secret", "")
	v.SetDefault("oauth.github.redirect_url", "")
	v.SetDefault("oauth.github.enabled", false)
	v.SetDefault("oauth.discord.client_id", "")
	v.SetDefault("oauth.discord.client_secret", "")
	v.SetDefault("oauth.discord.redirect_url", "")
	v.SetDefault("oauth.discord.enabled", false)

	// Notify defaults
	v.SetDefault("notify.discord_ticket_webhook", "")
	v.SetDefault("notify.contest_question_email", "claoj.edu.vn@gmail.com")
	v.SetDefault("notify.admin_email", "claoj.edu.vn@gmail.com")

	// bind environment variables - support both plain names and CLAOJ_* prefix
	v.SetEnvPrefix("CLAOJ")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Plain environment variable names (no prefix) - these are checked first
	v.BindEnv("database.dsn", "DATABASE_DSN", "DATABASE_URL", "CLAOJ_DATABASE_DSN")
	v.BindEnv("redis.addr", "REDIS_ADDR", "REDIS_URL", "CLAOJ_REDIS_ADDR")
	v.BindEnv("redis.password", "REDIS_PASSWORD", "CLAOJ_REDIS_PASSWORD")
	v.BindEnv("redis.db", "REDIS_DB", "CLAOJ_REDIS_DB")
	v.BindEnv("server.port", "SERVER_PORT", "CLAOJ_SERVER_PORT")
	v.BindEnv("server.mode", "SERVER_MODE", "CLAOJ_SERVER_MODE")
	v.BindEnv("app.secret_key", "SECRET_KEY", "CLAOJ_APP_SECRET_KEY")
	v.BindEnv("app.jwt_secret_key", "JWT_SECRET_KEY", "CLAOJ_JWT_SECRET_KEY")
	v.BindEnv("app.require_totp_for_admins", "REQUIRE_TOTP_FOR_ADMINS", "CLAOJ_REQUIRE_TOTP_FOR_ADMINS")
	v.BindEnv("app.site_full_url", "SITE_URL", "SITE_FULL_URL", "CLAOJ_SITE_FULL_URL")
	v.BindEnv("app.alt_site_urls", "ALT_SITE_URLS", "CLAOJ_ALT_SITE_URLS")
	v.BindEnv("app.default_language", "DEFAULT_LANG", "DEFAULT_LANGUAGE", "CLAOJ_DEFAULT_LANGUAGE")
	v.BindEnv("app.problem_data_root", "PROBLEM_DATA_ROOT", "CLAOJ_APP_PROBLEM_DATA_ROOT")
	v.BindEnv("app.judge_enroll_key", "JUDGE_ENROLL_KEY", "CLAOJ_APP_JUDGE_ENROLL_KEY")
	for _, k := range []string{"account_id", "access_key_id", "secret_access_key", "bucket", "public_url", "pdf_bucket"} {
		v.BindEnv("r2."+k, "R2_"+strings.ToUpper(k))
	}

	// Email
	v.BindEnv("email.smtp_host", "SMTP_HOST", "CLAOJ_SMTP_HOST")
	v.BindEnv("email.smtp_port", "SMTP_PORT", "CLAOJ_SMTP_PORT")
	v.BindEnv("email.smtp_user", "SMTP_USER", "CLAOJ_SMTP_USER")
	v.BindEnv("email.smtp_password", "SMTP_PASSWORD", "CLAOJ_SMTP_PASSWORD")
	v.BindEnv("email.from_email", "FROM_EMAIL", "CLAOJ_FROM_EMAIL")
	v.BindEnv("email.from_name", "FROM_NAME", "CLAOJ_FROM_NAME")
	v.BindEnv("email.no_reply", "EMAIL_NO_REPLY", "CLAOJ_EMAIL_NO_REPLY")

	// OAuth - Google
	v.BindEnv("oauth.google.client_id", "OAUTH_GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_ID", "CLAOJ_OAUTH_GOOGLE_CLIENT_ID")
	v.BindEnv("oauth.google.client_secret", "OAUTH_GOOGLE_CLIENT_SECRET", "GOOGLE_CLIENT_SECRET", "CLAOJ_OAUTH_GOOGLE_CLIENT_SECRET")
	v.BindEnv("oauth.google.redirect_url", "OAUTH_GOOGLE_REDIRECT_URL", "GOOGLE_REDIRECT_URL", "CLAOJ_OAUTH_GOOGLE_REDIRECT_URL")
	v.BindEnv("oauth.google.enabled", "OAUTH_GOOGLE_ENABLED", "CLAOJ_OAUTH_GOOGLE_ENABLED")

	// OAuth - GitHub
	v.BindEnv("oauth.github.client_id", "OAUTH_GITHUB_CLIENT_ID", "GITHUB_CLIENT_ID", "CLAOJ_OAUTH_GITHUB_CLIENT_ID")
	v.BindEnv("oauth.github.client_secret", "OAUTH_GITHUB_CLIENT_SECRET", "GITHUB_CLIENT_SECRET", "CLAOJ_OAUTH_GITHUB_CLIENT_SECRET")
	v.BindEnv("oauth.github.redirect_url", "OAUTH_GITHUB_REDIRECT_URL", "GITHUB_REDIRECT_URL", "CLAOJ_OAUTH_GITHUB_REDIRECT_URL")
	v.BindEnv("oauth.github.enabled", "OAUTH_GITHUB_ENABLED", "CLAOJ_OAUTH_GITHUB_ENABLED")

	// OAuth - Discord
	v.BindEnv("oauth.discord.client_id", "OAUTH_DISCORD_CLIENT_ID", "DISCORD_CLIENT_ID", "CLAOJ_OAUTH_DISCORD_CLIENT_ID")
	v.BindEnv("oauth.discord.client_secret", "OAUTH_DISCORD_CLIENT_SECRET", "DISCORD_CLIENT_SECRET", "CLAOJ_OAUTH_DISCORD_CLIENT_SECRET")
	v.BindEnv("oauth.discord.redirect_url", "OAUTH_DISCORD_REDIRECT_URL", "DISCORD_REDIRECT_URL", "CLAOJ_OAUTH_DISCORD_REDIRECT_URL")
	v.BindEnv("oauth.discord.enabled", "OAUTH_DISCORD_ENABLED", "CLAOJ_OAUTH_DISCORD_ENABLED")

	// Notify
	v.BindEnv("notify.discord_ticket_webhook", "DISCORD_TICKET_WEBHOOK_URL", "CLAOJ_DISCORD_TICKET_WEBHOOK_URL")
	v.BindEnv("notify.contest_question_email", "CONTEST_QUESTION_EMAIL", "CLAOJ_CONTEST_QUESTION_EMAIL")
	v.BindEnv("notify.admin_email", "ADMIN_NOTICE_EMAIL", "CLAOJ_ADMIN_NOTICE_EMAIL")

	// Secret file paths (for Docker secrets)
	v.BindEnv("app.secret_key_file", "SECRET_KEY_FILE", "CLAOJ_SECRET_KEY_FILE")
	v.BindEnv("app.jwt_secret_key_file", "JWT_SECRET_KEY_FILE", "CLAOJ_JWT_SECRET_KEY_FILE")
	v.BindEnv("database.password_file", "MYSQL_PASSWORD_FILE", "CLAOJ_MYSQL_PASSWORD_FILE")
	// Database components for DSN construction
	v.BindEnv("database.host", "MYSQL_HOST", "MYSQL_HOST_ENV", "CLAOJ_MYSQL_HOST")
	v.BindEnv("database.port", "MYSQL_PORT", "MYSQL_PORT_ENV", "CLAOJ_MYSQL_PORT")
	v.BindEnv("database.user", "MYSQL_USER", "MYSQL_USER_ENV", "CLAOJ_MYSQL_USER")
	v.BindEnv("database.name", "MYSQL_DATABASE", "MYSQL_DATABASE_ENV", "CLAOJ_MYSQL_DATABASE")

	v.AutomaticEnv()

	if err := v.Unmarshal(&C); err != nil {
		log.Fatalf("config: failed to unmarshal: %v", err)
	}

	// Load secrets from Docker secret files if paths are provided
	// Priority: Secret file > Environment variable > Default
	if secretKeyFile := v.GetString("app.secret_key_file"); secretKeyFile != "" {
		if secret := readSecretFromFile(secretKeyFile); secret != "" {
			C.App.SecretKey = secret
			log.Println("config: loaded secret_key from Docker secret file")
		}
	}
	if jwtSecretKeyFile := v.GetString("app.jwt_secret_key_file"); jwtSecretKeyFile != "" {
		if secret := readSecretFromFile(jwtSecretKeyFile); secret != "" {
			C.App.JwtSecretKey = secret
			log.Println("config: loaded jwt_secret_key from Docker secret file")
		}
	}
	if dbPasswordFile := v.GetString("database.password_file"); dbPasswordFile != "" {
		if password := readSecretFromFile(dbPasswordFile); password != "" {
			log.Println("config: loaded database password from Docker secret file")
			// Construct DSN from components using password from secret file
			host := v.GetString("database.host")
			port := v.GetString("database.port")
			user := v.GetString("database.user")
			dbname := v.GetString("database.name")
			if host != "" && user != "" && dbname != "" {
				C.Database.DSN = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC", user, password, host, port, dbname)
				log.Println("config: constructed DSN from Docker secret-based credentials")
			}
		}
	}

	// Security validation
	if C.App.SecretKey == "" || C.App.SecretKey == "changeme" || C.App.SecretKey == "<GENERATE_SECURE_KEY_ON_DEPLOY>" {
		log.Fatal("config: FATAL - app.secret_key is not set or using default value. Generate a secure key using: openssl rand -base64 64")
	}

	// JWT secret key validation - use SecretKey as fallback if JWT secret is not set
	if C.App.JwtSecretKey == "" {
		log.Println("config: WARNING - JWT_SECRET_KEY is not set, using SECRET_KEY instead. For better security, set a dedicated JWT_SECRET_KEY.")
		C.App.JwtSecretKey = C.App.SecretKey
	}

	if C.Database.DSN == "" {
		log.Println("config: WARNING - DATABASE_DSN is not set; DB will not connect")
	}

	WarnOAuthRedirectURLs()
}
