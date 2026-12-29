package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/dto/response"
	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/providers"
	"github.com/rangodisco/yhar/api/repositories"
	"gorm.io/gorm"
)

type ArtistService struct {
	repo  *repositories.ArtistRepository
	image *ImageService
}

func NewArtistService(repo *repositories.ArtistRepository, image *ImageService) *ArtistService {
	return &ArtistService{repo: repo, image: image}
}

// GetOrCreate tries to fetch or create a models.Artist if it doesn't exist
func (s *ArtistService) GetOrCreate(ctx context.Context, info providers.ArtistMetadata) (*models.Artist, error) {
	filter := repositories.QueryFilter{Key: "name", Value: info.Name}

	if info.MBID != nil {
		filter = repositories.QueryFilter{
			Key: "music_brainz_id", Value: info.MBID,
		}
	}

	existingArtist, err := s.repo.FindOneBy(ctx, []repositories.QueryFilter{filter}, "Picture")
	if err == nil && existingArtist != nil {
		return existingArtist, err
	}

	var img *models.Image
	if info.ImageUrl != "" {
		img, err = s.image.GetOrCreate(ctx, info.ImageUrl)
		if err != nil {
			return nil, fmt.Errorf("unable to get or create img: %w", err)
		}
	}

	// Build the model object from all the infos
	a := scrobbleInfoToArtistModel(info, img)

	err = s.repo.Persist(ctx, a)
	if err != nil {
		// could happen if another routine inserted the same artist first
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return s.repo.FindOneBy(ctx, []repositories.QueryFilter{filter}, "Picture")
		}
		return nil, err
	}

	return a, nil
}

// GetByID finds a models.Artist by ID
func (s *ArtistService) GetByID(ctx context.Context, id int64) (*response.Artist, error) {
	artist, err := s.repo.FindOneByID(ctx, id, "Picture")
	if err != nil {
		return nil, err
	}

	return response.NewArtist(artist), nil
}

// GetByIDs finds multiple models.Artist by their ID
func (s *ArtistService) GetByIDs(ctx context.Context, ids []int64) ([]models.Artist, error) {
	artists, err := s.repo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	if len(artists) == 0 {
		return nil, errors.New("no artists found")
	}

	return artists, nil
}

// Update partially updates a models.Artist with given dto.UpdateArtistInput
func (s *ArtistService) Update(ctx context.Context, id int64, input request.UpdateArtistInput) (*models.Artist, error) {
	updates := make(map[string]any)

	if input.Name != nil {
		updates["name"] = *input.Name
	}

	if input.ImageID != nil {
		updates["picture_id"] = *input.ImageID
	}

	if input.MusicBrainzID != nil {
		updates["music_brainz_id"] = *input.MusicBrainzID
	}

	err := s.repo.Update(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("unable to update artist: %w", err)
	}

	updated, err := s.repo.FindOneByID(ctx, id, "Picture")
	if err != nil {
		return nil, fmt.Errorf("unable to find updated row from db: %w", err)
	}

	return updated, nil
}

// scrobbleInfoToArtistModel builds a new models.Artist based on a scrobble
func scrobbleInfoToArtistModel(info providers.ArtistMetadata, img *models.Image) *models.Artist {
	model := models.Artist{
		Name:          info.Name,
		MusicBrainzID: info.MBID,
	}

	if img != nil {
		model.PictureID = &img.ID
	}

	return &model
}
