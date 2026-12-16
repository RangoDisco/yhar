package config

import (
	"log"
	"os"
)

type Env struct {
	JWTSecret        string
	RefreshSecret    string
	BaseURL          string
	GinMode          string
	SentryDSN        string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	SubsonicBaseURL  string
	SubsonicUser     string
	SubsonicPassword string
}

var env *Env

func Load() *Env {
	env = &Env{
		JWTSecret:        os.Getenv("JWT_SECRET"),
		RefreshSecret:    os.Getenv("REFRESH_SECRET"),
		BaseURL:          os.Getenv("BASE_URL"),
		GinMode:          os.Getenv("GIN_MODE"),
		SentryDSN:        os.Getenv("SENTRY_DSN"),
		DBHost:           os.Getenv("DB_HOST"),
		DBPort:           os.Getenv("DB_PORT"),
		DBUser:           os.Getenv("DB_USER"),
		DBPassword:       os.Getenv("DB_PASSWORD"),
		DBName:           os.Getenv("DB_NAME"),
		SubsonicBaseURL:  os.Getenv("SUBSONIC_BASE_URL"),
		SubsonicUser:     os.Getenv("SUBSONIC_USER"),
		SubsonicPassword: os.Getenv("SUBSONIC_PASSWORD"),
	}

	required := []struct{ name, value string }{
		{"JWT_SECRET", env.JWTSecret},
		{"REFRESH_SECRET", env.RefreshSecret},
		{"BASE_URL", env.BaseURL},
		{"GIN_MODE", env.GinMode},
		{"DB_HOST", env.DBHost},
		{"DB_PORT", env.DBPort},
		{"DB_USER", env.DBUser},
		{"DB_PASSWORD", env.DBPassword},
		{"DB_NAME", env.DBName},
	}

	for _, r := range required {
		if r.value == "" {
			log.Fatal("required environment variable not set: ", r.name)
		}
	}

	return env
}
