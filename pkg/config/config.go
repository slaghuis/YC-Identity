package config

import (
  "log"
  "os"
  "time"
)

// Configurations exported
type Configurations struct {
	Server       ServerConfigurations
  Security     JwtConfigurations
	Database     DatabaseConfigurations
  OAuth        OAuthConfigurations
}

// ServerConfigurations exported
type ServerConfigurations struct {
	Port string
}

type JwtConfigurations struct {
  JWTIssuer       string
  JWTSigningKey   string // HS256 secret
  AccessTokenTTL  time.Duration  //*
  RefreshTokenTTL time.Duration  //*
}

// DatabaseConfigurations exported
type DatabaseConfigurations struct {
	DBHost		 string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
}

type OAuthConfigurations struct {
  // OAuth - Google
  GoogleClientID     string
  GoogleClientSecret string
  GoogleRedirectURL  string // e.g. https://id.example.com/auth/oauth/google/callback

  // OAuth - Facebook
  FacebookClientID     string
  FacebookClientSecret string
  FacebookRedirectURL  string // e.g. https://id.example.com/auth/oauth/facebook/callback
}

func getenv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func must(key string) string {
    v := os.Getenv(key)
    if v == "" {
        log.Fatalf("missing required env %s", key)
    }
    return v
}

func LoadConfig() Configurations {
    return Configurations {
        Server : ServerConfigurations{
        Port:              getenv("PORT", "8081"),
      },
      Security :    JwtConfigurations {
        JWTIssuer:          getenv("JWT_ISSUER", "identity"),
        JWTSigningKey:      must("JWT_SIGNING_KEY"),
        AccessTokenTTL:     time.Duration(mustDur("ACCESS_TOKEN_TTL", "15m")),
        RefreshTokenTTL:    time.Duration(mustDur("REFRESH_TOKEN_TTL", "720h")),   //30d
      },
      Database :    DatabaseConfigurations{
        DBHost:            must("DATABASE_HOST"),
        DBPort:            must("DATABASE_PORT"),
        DBName:            must("DATABASE_NAME"),
        DBUser:            must("DATABASE_USER"),
        DBPassword:        must("DATABASE_PWD"),
      },
      OAuth : OAuthConfigurations{
        GoogleClientID:         must("GOOGLE_CLIENT_ID"),
        GoogleClientSecret:     must("GOOGLE_CLIENT_SECRET"),
        GoogleRedirectURL:      must("GOOGLE_REDIRECT_URL"),
        FacebookClientID:       must("FACEBOOK_CLIENT_ID"),
        FacebookClientSecret:   must("FACEBOOK_CLIENT_SECRET"),
        FacebookRedirectURL:    must("FACEBOOK_REDIRECT_URL"),
      },
    }
}

func mustDur(key, def string) time.Duration {
    d := getenv(key, def)
    v, err := time.ParseDuration(d)
    if err != nil {
        log.Fatalf("bad duration for %s: %v", key, err)
    }
    return v
}
