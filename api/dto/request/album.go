package request

import (
	"github.com/rangodisco/yhar/api/models"
)

type UpdateAlbumInput struct {
	Title         *string          `json:"title" binding:"omitempty,min=2,max=150"`
	ImageID       *int64           `json:"imageID" binding:"omitempty,gt=0"`
	MusicBrainzID *string          `json:"musicBrainzID" binding:"omitempty,uuid4"`
	ArtistIDs     []int64          `json:"artistIDs" binding:"omitempty,min=1,unique,dive"`
	Type          models.AlbumType `json:"type" binding:"omitempty,oneof=ALBUM EP SINGLE COMPILATION UNKNOWN"`
}
