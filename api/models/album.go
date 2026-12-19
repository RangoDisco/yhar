package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type AlbumType string

const (
	AlbumTypeAlbum       AlbumType = "ALBUM"
	AlbumTypeEP          AlbumType = "EP"
	AlbumTypeSingle      AlbumType = "SINGLE"
	AlbumTypeCompilation AlbumType = "COMPILATION"
	AlbumTypeUnknown     AlbumType = "UNKNOWN"
)

func (at *AlbumType) Scan(value any) error {
	if value == nil {
		*at = ""
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*at = AlbumType(v)
		return nil
	case string:
		*at = AlbumType(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into AlbumType", value)
	}
}

func (at AlbumType) Value() (driver.Value, error) {
	return string(at), nil
}

func ParseAlbumType(at string) AlbumType {
	m := map[AlbumType]struct{}{
		AlbumTypeAlbum:       {},
		AlbumTypeEP:          {},
		AlbumTypeSingle:      {},
		AlbumTypeCompilation: {},
	}
	albumType := AlbumType(strings.ToUpper(at))

	_, ok := m[albumType]
	if !ok {
		return AlbumTypeUnknown
	}

	return albumType
}

type Album struct {
	Timestamps
	ID            int64     `json:"id" gorm:"primary_key;autoIncrement"`
	Title         string    `json:"title" gorm:"type:varchar(150);not null"`
	Type          AlbumType `json:"type" gorm:"type:varchar(20);not null;default:'UNKNOWN'"`
	Artists       []Artist  `json:"artists" gorm:"many2many:artist_albums;"`
	PictureID     *int64
	Picture       Image   `json:"picture" gorm:"foreignkey:PictureID"`
	MusicBrainzID *string `json:"music_brainz_id" gorm:"uniqueIndex"`
	SearchVector  string  `json:"search_vector" gorm:"type:tsvector;index:,type:GIN"`
}
