package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rangodisco/yhar/api/dto"
	"github.com/rangodisco/yhar/api/providers"
)

type MetadataService struct {
	providers []providers.MetadataProvider
}

var (
	ErrNoMetadataFound = errors.New("no metadata found from any provider")
	ErrInvalidScrobble = errors.New("invalid scrobble data")
)

func NewMetadataService(
	providers []providers.MetadataProvider,
) *MetadataService {
	return &MetadataService{providers: providers}
}

// GetInfoByScrobble fetches metadata from multiple providers and formats it into a standardized providers.InfoResponse
func (s *MetadataService) GetInfoByScrobble(ctx context.Context, entry *dto.UnifiedScrobbleEntry) (*providers.InfoResponse, error) {
	if entry.MusicBrainzID == nil && entry.Title == "" {
		return nil, fmt.Errorf("%w: at least one MBID or title is required", ErrInvalidScrobble)
	}

	info, err := s.enrichMetadata(ctx, entry)
	if err != nil {
		// Still create manual track infos for tracks without metadata (unreleased, custom songs, etc.)
		return &providers.InfoResponse{Track: convertEntryToMetadata(entry)}, nil
	}

	return info, nil
}

func (s *MetadataService) enrichMetadata(ctx context.Context, entry *dto.UnifiedScrobbleEntry) (*providers.InfoResponse, error) {
	track := convertEntryToMetadata(entry)

	if !entry.IsAlreadyComplete() {
		pTrack, err := s.fetchTrack(ctx, entry)
		if err != nil {
			return nil, err
		}

		track = *pTrack
	}

	albumID := entry.Album.MusicBrainzID
	if albumID == "" && track.Album.MBID != nil {
		albumID = *track.Album.MBID
	}

	if albumID == "" {
		return nil, fmt.Errorf("%w: track has no album", ErrNoMetadataFound)
	}

	album, err := s.fetchAlbum(ctx, albumID)
	if err != nil {
		return nil, err
	}

	if entry.Album.ImageURL != "" {
		album.ImageURL = entry.Album.ImageURL
	} else {
		album.ImageURL = s.fetchAlbumImage(ctx, albumID, album)
	}

	track.Album = *album

	// TODO: Maybe handle errs and log ?
	s.addPicturesToArtists(ctx, &track)

	return &providers.InfoResponse{Track: track}, nil
}

func convertEntryToMetadata(entry *dto.UnifiedScrobbleEntry) providers.TrackMetadata {
	duration, _ := time.ParseDuration(entry.Duration + "s")

	artists := make([]providers.ArtistMetadata, 0, len(entry.Artists))
	for _, a := range entry.Artists {
		artist := providers.ArtistMetadata{Name: a.Name, SortName: a.Name}
		if a.MusicBrainzID != "" {
			artist.MBID = &a.MusicBrainzID
		}
		artists = append(artists, artist)
	}

	album := providers.AlbumMetadata{
		ImageURL: entry.Album.ImageURL,
		Artists:  artists,
	}

	if entry.Album.Title == "" {
		album.Title = entry.Title
	} else {
		album.Title = entry.Album.Title
	}

	if entry.Album.MusicBrainzID != "" {
		album.MBID = &entry.Album.MusicBrainzID
	}

	return providers.TrackMetadata{
		Title:    entry.Title,
		MBID:     entry.MusicBrainzID,
		Artists:  artists,
		Duration: duration,
		Album:    album,
	}
}

// fetchTrack loops over each provider and tries to fetch the track either by its MBID or by a search query.
func (s *MetadataService) fetchTrack(ctx context.Context, entry *dto.UnifiedScrobbleEntry) (*providers.TrackMetadata, error) {
	for _, p := range s.providers {
		var pTrack *providers.TrackMetadata
		var err error
		if entry.MusicBrainzID != nil {
			pTrack, err = p.GetTrack(ctx, *entry.MusicBrainzID, entry.Album.Title)
		} else {
			pTrack, err = p.SearchTrack(ctx, entry.Title, entry.GetMainArtist(), entry.Album.Title)
		}

		if err == nil {
			return pTrack, nil
		}
	}

	return nil, fmt.Errorf("%w: track not found", ErrNoMetadataFound)
}

func isSameArtist(a, b providers.ArtistMetadata) bool {
	if a.MBID == nil && b.MBID == nil {
		return a.Name == b.Name
	}

	if a.MBID == nil || b.MBID == nil {
		return false
	}

	return *a.MBID == *b.MBID
}

func (s *MetadataService) fetchArtistImage(ctx context.Context, artist providers.ArtistMetadata) string {
	var mbid string
	if artist.MBID != nil {
		mbid = *artist.MBID
	}

	for _, p := range s.providers {
		img, err := p.GetArtistImage(ctx, mbid, artist.Name)
		if err == nil && img != "" {
			return img
		}
	}

	return ""
}

func (s *MetadataService) addPicturesToArtists(ctx context.Context, trackInfo *providers.TrackMetadata) {
	for i, trackArtist := range trackInfo.Artists {
		if trackArtist.ImageUrl != "" {
			continue
		}

		trackInfo.Artists[i].ImageUrl = s.fetchArtistImage(ctx, trackArtist)
	}

	for i, albumArtists := range trackInfo.Album.Artists {
		alreadyHasImg := false
		// No need to fetch the image if the artists also appears on the track, as it will be found when trying to GetOrCreate
		for _, tAr := range trackInfo.Artists {
			if isSameArtist(albumArtists, tAr) {
				alreadyHasImg = true
				break
			}
		}

		// Fetch artist image URL
		if !alreadyHasImg {
			trackInfo.Album.Artists[i].ImageUrl = s.fetchArtistImage(ctx, albumArtists)
		}
	}
}

// fetchAlbum loops over each provider and tries to fetch the album either by its MBID or by a search query.
func (s *MetadataService) fetchAlbum(ctx context.Context, mbid string) (*providers.AlbumMetadata, error) {
	for _, p := range s.providers {
		album, err := p.GetAlbum(ctx, mbid)
		if err == nil {
			return album, nil
		}
	}

	return nil, fmt.Errorf("%w: album not found", ErrNoMetadataFound)
}

func (s *MetadataService) fetchAlbumImage(ctx context.Context, mbid string, album *providers.AlbumMetadata) string {
	if len(album.Artists) == 0 {
		return ""
	}

	for _, p := range s.providers {
		img, err := p.GetAlbumImage(ctx, mbid, album.Title, album.Artists[0].Name)
		if err == nil && img != "" {
			return img
		}
	}

	return ""
}
