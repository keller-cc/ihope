package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	JWTSecret          string
	JWTTTLMin          int
	AdminToken         string
	SSOSecret          string
	UserServiceURL     string
	CORSOrigin         string
	WebDist            string
	UploadDir          string
	TurnstileSiteKey   string
	TurnstileSecretKey string
}

func Load() Config {
	_ = godotenv.Overload("../appserver/.env")
	_ = godotenv.Overload(".env")
	_ = godotenv.Overload("../gameserver/.env")
	ttl, _ := strconv.Atoi(env("GAME_JWT_TTL_MIN", "60"))
	if ttl <= 0 {
		ttl = 60
	}
	return Config{
		HTTPAddr:           env("GAME_HTTP_ADDR", ":8091"),
		DatabaseURL:        env("GAME_DATABASE_URL", "postgres://ihope_web:webdevpassword@127.0.0.1:5434/ihope_games?sslmode=disable"),
		JWTSecret:          env("GAME_JWT_SECRET", "dev-change-me-game-jwt-secret-min-32-chars"),
		JWTTTLMin:          ttl,
		AdminToken:         env("ADMIN_TOKEN", "dev-admin-token-change-me"),
		SSOSecret:          env("IHOPE_SSO_SECRET", "dev-ihope-sso-secret-change-me"),
		UserServiceURL:     env("USER_SERVICE_URL", "http://127.0.0.1:8090"),
		CORSOrigin:         env("GAME_CORS_ORIGIN", "http://localhost:5175"),
		WebDist:            strings.TrimSpace(env("GAME_WEB_DIST", "")),
		UploadDir:          env("GAME_UPLOAD_DIR", "data/uploads"),
		TurnstileSiteKey:   strings.TrimSpace(env("TURNSTILE_SITE_KEY", "")),
		TurnstileSecretKey: strings.TrimSpace(env("TURNSTILE_SECRET_KEY", "")),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
