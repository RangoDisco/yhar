package dto

import (
	"time"

	"github.com/rangodisco/yhar/api/models"
)

type UnifiedScrobbleEntry struct {
	Username      string                `json:"username"`
	Title         string                `json:"title"`
	Artist        string                `json:"artist"`
	Album         string                `json:"album"`
	MusicBrainzID *string               `json:"musicbrainzID"`
	ListenedAt    time.Time             `json:"listenedAt"`
	Duration      string                `json:"duration"`
	Origin        models.ScrobbleOrigin `json:"origin"`
}
