package config

import (
	"log"
	"os"
	"strings"
)

type Env struct {
	JWTSecret            string
	RefreshSecret        string
	GinMode              string
	SentryDSN            string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	SubsonicBaseURL      string
	SubsonicUser         string
	SubsonicPassword     string
	TrustedProxies       []string
	MusicBrainzInstance  string
	MusicBrainzRateLimit string
}

var env *Env

func Load() *Env {
	env = &Env{
		JWTSecret:            os.Getenv("JWT_SECRET"),
		RefreshSecret:        os.Getenv("REFRESH_SECRET"),
		GinMode:              os.Getenv("GIN_MODE"),
		SentryDSN:            os.Getenv("SENTRY_DSN"),
		DBHost:               os.Getenv("DB_HOST"),
		DBPort:               os.Getenv("DB_PORT"),
		DBUser:               os.Getenv("DB_USER"),
		DBPassword:           os.Getenv("DB_PASSWORD"),
		DBName:               os.Getenv("DB_NAME"),
		SubsonicBaseURL:      os.Getenv("SUBSONIC_BASE_URL"),
		SubsonicUser:         os.Getenv("SUBSONIC_USER"),
		SubsonicPassword:     os.Getenv("SUBSONIC_PASSWORD"),
		TrustedProxies:       strings.Fields(os.Getenv("TRUSTED_PROXIES")),
		MusicBrainzInstance:  os.Getenv("MUSICBRAINZ_INSTANCE"),
		MusicBrainzRateLimit: os.Getenv("MUSICBRAINZ_RATE_LIMIT"),
	}

	required := []struct{ name, value string }{
		{"JWT_SECRET", env.JWTSecret},
		{"REFRESH_SECRET", env.RefreshSecret},
		{"GIN_MODE", env.GinMode},
		{"DB_HOST", env.DBHost},
		{"DB_PORT", env.DBPort},
		{"DB_USER", env.DBUser},
		{"DB_PASSWORD", env.DBPassword},
		{"DB_NAME", env.DBName},
		{"MUSICBRAINZ_INSTANCE", env.MusicBrainzInstance},
		{"MUSICBRAINZ_RATE_LIMIT", env.MusicBrainzRateLimit},
	}

	for _, r := range required {
		if r.value == "" {
			log.Fatal("required environment variable not set: ", r.name)
		}
	}

	return env
}
