package dto

import (
	"time"

	"github.com/rangodisco/yhar/api/models"
)

type ArtistEntry struct {
	Name          string `json:"name"`
	MusicBrainzID string `json:"musicBrainzID"`
}

type AlbumEntry struct {
	Title         string `json:"title"`
	MusicBrainzID string `json:"musicBrainzID"`
	ImageURL      string `json:"-"`
}

type UnifiedScrobbleEntry struct {
	Username      string                `json:"username"`
	Title         string                `json:"title"`
	MusicBrainzID *string               `json:"musicBrainzID"`
	Artists       []ArtistEntry         `json:"artists"`
	Album         AlbumEntry            `json:"album"`
	ListenedAt    time.Time             `json:"listenedAt"`
	Duration      string                `json:"duration"`
	Origin        models.ScrobbleOrigin `json:"origin"`
}

func (e UnifiedScrobbleEntry) GetMainArtist() string {
	if len(e.Artists) == 0 {
		return ""
	}

	return e.Artists[0].Name
}

func (e UnifiedScrobbleEntry) IsAlreadyComplete() bool {
	if e.MusicBrainzID == nil || e.Title == "" || e.Album.MusicBrainzID == "" || len(e.Artists) == 0 {
		return false
	}

	for _, a := range e.Artists {
		if a.MusicBrainzID == "" {
			return false
		}
	}

	return true
}
