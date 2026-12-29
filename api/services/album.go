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

type AlbumService struct {
	repo    *repositories.AlbumRepository
	artists *ArtistService
	image   *ImageService
}

func NewAlbumService(repo *repositories.AlbumRepository, artists *ArtistService, image *ImageService) *AlbumService {
	return &AlbumService{
		repo:    repo,
		artists: artists,
		image:   image,
	}
}

// GetOrCreateAlbum tries to fetch or create an album if it doesn't exist
func (s *AlbumService) GetOrCreateAlbum(ctx context.Context, info providers.AlbumMetadata, artists []models.Artist, shouldUseMBID bool) (*models.Album, error) {
	filters := []repositories.QueryFilter{{Key: "name", Value: artists[0].Name}}
	if info.MBID != nil && shouldUseMBID {
		filters = append(filters, repositories.QueryFilter{
			Key: "a.music_brainz_id", Value: info.MBID,
		})
	} else {
		filters = append(filters, repositories.QueryFilter{Key: "title", Value: info.Title})
	}

	existingAlbum, err := s.repo.FindOneByFilter(ctx, filters, "Artists.Picture", "Picture")
	if err == nil {
		return existingAlbum, nil
	}

	model := &models.Album{
		Title:         info.Title,
		Artists:       artists,
		Type:          models.ParseAlbumType(info.AlbumType),
		MusicBrainzID: info.MBID,
	}

	img, err := s.image.GetOrCreate(ctx, info.ImageURL)
	if err == nil {
		model.PictureID = &img.ID
	}

	err = s.repo.Persist(ctx, model)
	if err != nil {
		// could happen if another routine inserted the same album first
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return s.repo.FindOneBy(ctx, []repositories.QueryFilter{{Key: "music_brainz_id", Value: info.MBID}}, "Artists.Picture", "Picture")
		}

		return nil, err
	}

	return model, nil
}

// GetByID finds a models.Album by ID
func (s *AlbumService) GetByID(ctx context.Context, id int64) (*response.Album, error) {
	album, err := s.repo.FindOneByID(ctx, id, "Artists.Picture", "Picture")
	if err != nil {
		return nil, err
	}

	return response.NewAlbum(album), nil
}

func (s *AlbumService) GetByIDs(ctx context.Context, ids []int64) ([]response.Album, error) {
	albums, err := s.repo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	var res []response.Album
	for _, a := range albums {
		res = append(res, *response.NewAlbum(&a))
	}

	return res, nil
}

// Update partially updates a models.Album with given dto.UpdateAlbumInput
func (s *AlbumService) Update(ctx context.Context, id int64, input request.UpdateAlbumInput) (*models.Album, error) {
	updates := make(map[string]any)

	if input.Title != nil {
		updates["title"] = *input.Title
	}

	if input.ImageID != nil {
		updates["picture_id"] = *input.ImageID
	}

	if input.MusicBrainzID != nil {
		updates["music_brainz_id"] = *input.MusicBrainzID
	}

	if input.Type != "" {
		updates["type"] = input.Type
	}

	var err error

	if input.ArtistIDs == nil {
		err = s.repo.Update(ctx, id, updates)
	} else {
		var artists []models.Artist
		artists, err = s.artists.GetByIDs(ctx, input.ArtistIDs)
		if err != nil {
			return nil, fmt.Errorf("unable to fetch artists: %w", err)
		}

		err = s.repo.UpdateRelation(ctx, &models.Album{ID: id}, id, updates, "Artists", artists)
	}

	if err != nil {
		return nil, fmt.Errorf("unable to update album relation: %w", err)
	}

	updated, err := s.repo.FindOneByID(ctx, id, "Picture")
	if err != nil {
		return nil, fmt.Errorf("unable to find updated row from db: %w", err)
	}

	return updated, nil
}
