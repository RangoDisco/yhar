package repositories

import (
	"context"

	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

type TrackRepository struct {
	BaseRepository[models.Track]
}

func NewTrackRepository(Db *gorm.DB) *TrackRepository {
	return &TrackRepository{
		BaseRepository[models.Track]{Db: Db, Table: "tracks"},
	}
}

func (r *TrackRepository) FindByScrobbleInfo(ctx context.Context, title, artistName string, mbid *string) (*models.Track, error) {
	var res models.Track
	query := r.preload(r.Db.WithContext(ctx), []string{"Artists.Picture", "Album.Picture"})

	if mbid != nil && *mbid != "" {
		err := query.Where("tracks.music_brainz_id = ?", *mbid).First(&res).Error
		if err != nil {
			return nil, err
		}

		return &res, nil
	}

	err := query.
		Joins("JOIN track_artists ta ON ta.track_id = tracks.id").
		Joins("JOIN artists ar ON ar.id = ta.artist_id").
		Where("LOWER(tracks.title) = LOWER(?) AND LOWER(ar.name) = LOWER(?)", title, artistName).
		First(&res).Error
	if err != nil {
		return nil, err
	}

	return &res, nil
}
