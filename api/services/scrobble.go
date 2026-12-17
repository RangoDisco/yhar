package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/providers"
	"github.com/rangodisco/yhar/api/repositories"
	"gorm.io/gorm"
)

type ScrobbleService struct {
	repo     *repositories.ScrobbleRepository
	user     *UserService
	track    *TrackService
	artist   *ArtistService
	album    *AlbumService
	metadata *MetadataService
}

func NewScrobbleService(
	repo *repositories.ScrobbleRepository,
	user *UserService,
	track *TrackService,
	artist *ArtistService,
	album *AlbumService,
	metadata *MetadataService,
) *ScrobbleService {
	return &ScrobbleService{
		repo:     repo,
		user:     user,
		track:    track,
		artist:   artist,
		album:    album,
		metadata: metadata,
	}
}

type UnifiedScrobbleEntry struct {
	Username      string                `json:"username"`
	Title         string                `json:"title"`
	Artist        string                `json:"artist"`
	Album         string                `json:"album"`
	MusicBrainzID *string               `json:"musicbrainz_id"`
	ListenedAt    time.Time             `json:"listened_at"`
	Duration      string                `json:"duration"`
	Origin        models.ScrobbleOrigin `json:"origin"`
}

// HandleNewScrobble takes a subsonic getNowPlaying entry, fetches/creates associated content and persists a new Scrobble
func (s *ScrobbleService) HandleNewScrobble(ctx context.Context, entry *UnifiedScrobbleEntry) (*models.Scrobble, error) {
	// TODO: validate entry
	// err := validateEntry(&entry)

	// Get user linked to the scrobble
	user, err := s.user.GetOrCreateUser(ctx, entry.Username)
	if err != nil {
		return nil, err
	}

	var t *models.Track

	// See if track already exists in database
	t, err = s.getOrCreateTrack(ctx, entry)
	if err != nil {
		return nil, err
	}

	var listenedAt time.Time
	if !entry.ListenedAt.IsZero() {
		listenedAt = entry.ListenedAt
	} else {
		listenedAt = time.Now()
	}

	// Prevent empty values in db
	if entry.Origin == "" {
		entry.Origin = models.ScrobbleOriginUnknown
	}

	// Create and persist new scrobble
	scrobble := &models.Scrobble{
		Origin:      entry.Origin,
		Track:       *t,
		TrackID:     t.ID,
		UserID:      user.ID,
		ScrobbledAt: listenedAt,
	}

	// Ensure scrobble wasn't already created
	existingScrobble, err := s.repo.FindOneBy(ctx, []repositories.QueryFilter{{Key: "track_id", Value: t.ID}, {Key: "user_id", Value: user.ID}, {Key: "scrobbled_at", Value: listenedAt}})
	//existingScrobble, err := s.repo.FindByTrackAndTimestamp(ctx, t.ID, user.ID, listenedAt)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("unable to query db: %w", err)
	}

	if existingScrobble != nil {
		return nil, fmt.Errorf("scrobble already exists")
	}

	err = s.repo.Persist(ctx, scrobble)
	if err != nil {
		return nil, err
	}
	return scrobble, nil
}

// GetByID finds a models.Scrobble by ID
func (s *ScrobbleService) GetByID(ctx context.Context, id int64, user *request.UserPassport) (*models.Scrobble, error) {
	scrobble, err := s.repo.FindOneByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if scrobble.UserID != user.ID && user.Role.Name != models.RoleAdmin {
		return nil, gorm.ErrRecordNotFound
	}

	return scrobble, nil
}

func (s *ScrobbleService) Delete(ctx context.Context, scrobble *models.Scrobble) error {
	return s.repo.Delete(ctx, scrobble.ID)
}

// getOrCreateTrack finds or create all content (track, album, artists) related to the scrobble
func (s *ScrobbleService) getOrCreateTrack(ctx context.Context, entry *UnifiedScrobbleEntry) (*models.Track, error) {
	// First, try to find existing track
	existingTrack, err := s.track.GetByScrobbleInfo(ctx, entry.Title, entry.Artist, entry.MusicBrainzID)

	// TODO: check if err is not found with custom type
	if err == nil {
		return existingTrack, nil
	}

	metadata, err := s.metadata.GetInfoByScrobble(ctx, entry.MusicBrainzID, entry.Title, entry.Artist, entry.Album, entry.Duration)
	if err != nil {
		return nil, err
	}

	// Process and create all associated models
	artists, err := s.processScrobbleArtists(ctx, metadata.Track.Artists)
	if err != nil || len(artists) == 0 {
		return nil, fmt.Errorf("unable to process found artists :%w", err)
	}

	// Get album
	album, err := s.processScrobbleAlbums(ctx, metadata.Track.Album)
	if err != nil {
		return nil, err
	}

	// Create track with everything
	track, err := s.track.CreateFromMetadata(ctx, &metadata.Track, artists, *album)
	if err != nil {
		// could happen if another routine inserted the same track first
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return s.track.GetByScrobbleInfo(ctx, metadata.Track.Title, entry.Artist, metadata.Track.MBID)
		}
		return nil, err
	}

	return track, nil
}

// processScrobbleArtists finds or creates all models.Artist associated to a providers.TrackMetadata/providers.AlbumMetadata
func (s *ScrobbleService) processScrobbleArtists(ctx context.Context, sArtists []providers.ArtistMetadata) ([]models.Artist, error) {
	var artists []models.Artist
	var errs []error
	for _, artistInfo := range sArtists {
		artist, err := s.artist.GetOrCreate(ctx, artistInfo)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		artists = append(artists, *artist)
	}

	// TODO: define if needed
	if len(artists) == 0 {
		return nil, fmt.Errorf("unable to retrieve artist %v", errors.Join(errs...))
	}

	return artists, nil
}

// processScrobbleAlbums takes all albums given, and find or create their artists, picture and themselves
func (s *ScrobbleService) processScrobbleAlbums(ctx context.Context, sAlbum providers.AlbumMetadata) (*models.Album, error) {
	artists, err := s.processScrobbleArtists(ctx, sAlbum.Artists)
	if err != nil {
		return nil, err
	}

	/*
	 * Because some albums have a shitton of different releases
	 * it makes it hard to reliably select the same one each time (they can have different MBID).
	 * We first search by title, and if none found, proceed with MBID.
	 */
	byTitle, err := s.album.GetOrCreateAlbum(ctx, sAlbum, artists, false)
	if byTitle != nil && err == nil {
		return byTitle, err
	}

	album, err := s.album.GetOrCreateAlbum(ctx, sAlbum, artists, true)
	if err != nil {
		return nil, err
	}

	return album, err
}
