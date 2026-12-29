package response

import (
	"time"

	"github.com/rangodisco/yhar/api/models"
)

type Album struct {
	ID            int64            `json:"id"`
	Title         string           `json:"title"`
	Type          models.AlbumType `json:"type"`
	Artists       []Artist         `json:"artists"`
	Picture       *Image           `json:"picture"`
	MusicBrainzID *string          `json:"musicBrainzID"`
	CreatedAt     time.Time        `json:"createdAt"`
	UpdatedAt     time.Time        `json:"updatedAt"`
}

func NewAlbum(album *models.Album) *Album {
	artists := make([]Artist, 0, len(album.Artists))
	for _, ar := range album.Artists {
		artists = append(artists, *NewArtist(&ar))
	}

	var image *Image
	if album.PictureID != nil {
		image = NewImage(album.Picture)
	}

	return &Album{
		ID:            album.ID,
		Title:         album.Title,
		Type:          album.Type,
		Picture:       image,
		Artists:       artists,
		MusicBrainzID: album.MusicBrainzID,
		CreatedAt:     album.CreatedAt,
		UpdatedAt:     album.UpdatedAt,
	}
}
