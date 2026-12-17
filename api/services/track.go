package services

import (
	"context"

	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/providers"
	"github.com/rangodisco/yhar/api/repositories"
)

type TrackService struct {
	repo *repositories.TrackRepository
}

func NewTrackService(repo *repositories.TrackRepository) *TrackService {
	return &TrackService{repo: repo}
}

// GetByScrobbleInfo tries to find an existing models.Track from the database.
func (s *TrackService) GetByScrobbleInfo(ctx context.Context, title, artistName string, mbid *string) (*models.Track, error) {
	return s.repo.FindByScrobbleInfo(ctx, title, artistName, mbid)
}

// CreateFromMetadata creates a new models.Track from a providers.TrackMetadata
func (s *TrackService) CreateFromMetadata(ctx context.Context, info *providers.TrackMetadata, artists []models.Artist, album models.Album) (*models.Track, error) {
	track := &models.Track{
		Title:         info.Title,
		MusicBrainzID: info.MBID,
		Artists:       artists,
		Album:         album,
		AlbumID:       album.ID,
		Duration:      info.Duration,
	}

	err := s.repo.Persist(ctx, track)
	if err != nil {
		return nil, err
	}

	return track, nil
}
