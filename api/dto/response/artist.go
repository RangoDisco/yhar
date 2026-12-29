package response

import (
	"time"

	"github.com/rangodisco/yhar/api/models"
)

type Artist struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	MusicBrainzID *string   `json:"musicBrainzID"`
	Image         *Image    `json:"picture"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func NewArtist(artist *models.Artist) *Artist {
	var image *Image
	if artist.PictureID != nil {
		image = NewImage(artist.Picture)
	}

	return &Artist{
		ID:            artist.ID,
		Name:          artist.Name,
		MusicBrainzID: artist.MusicBrainzID,
		Image:         image,
		CreatedAt:     artist.CreatedAt,
		UpdatedAt:     artist.UpdatedAt,
	}
}
