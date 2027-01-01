package providers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rangodisco/yhar/api/common"
	"github.com/rangodisco/yhar/api/consts"
	"golang.org/x/time/rate"
)

const (
	baseURL      = "https://musicbrainz.org/ws/2"
	coverBaseURL = "https://coverartarchive.org"

	// Used in the rate limiter to respect MusicBrainz's 1 req/s limit
	requestsPerSecond = 1
	burstSize         = 1
)

type recording struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Length       int64          `json:"length"`
	ISRCs        []string       `json:"isrcs"`
	ArtistCredit []artistCredit `json:"artist-credit"`
	Releases     []release      `json:"releases"`
}

type artistCredit struct {
	Name   string `json:"name"`
	Artist struct {
		SortName string `json:"sort-name"`
		ID       string `json:"id"`
	} `json:"artist"`
}

type release struct {
	Date         string         `json:"date"`
	Title        string         `json:"title"`
	ID           string         `json:"id"`
	ArtistCredit []artistCredit `json:"artist-credit"`
	Status       string         `json:"status"`
	ReleaseGroup releaseGroup   `json:"release-group"`
}

type releaseGroup struct {
	ID          string `json:"id"`
	PrimaryType string `json:"primary-type"`
}

type coverArtResponse struct {
	Images  []coverArtImage `json:"images"`
	Release string          `json:"release"`
}

type coverArtImage struct {
	Front bool   `json:"front"`
	Image string `json:"image"`
}

type MusicBrainzProvider struct {
	baseURL      string
	coverBaseURL string
	userAgent    string
	client       *http.Client
	limiter      *rate.Limiter
}

func NewMusicBrainzProvider() MetadataProvider {
	return &MusicBrainzProvider{
		baseURL:      baseURL,
		coverBaseURL: coverBaseURL,
		userAgent:    "yhar/" + consts.Version + " - https://github.com/rangodisco/yhar",
		limiter:      rate.NewLimiter(rate.Every(requestsPerSecond*time.Second), burstSize),
	}
}

// GetTrack fetches a recording by its mbid on Musicbrainz's API and returns a standardized TrackMetadata Provider response
func (p *MusicBrainzProvider) GetTrack(ctx context.Context, id, album string) (*TrackMetadata, error) {
	endpoint := fmt.Sprintf("%s/recording/%s", p.baseURL, id)
	params := url.Values{
		"fmt": {"json"},
	}
	params.Set("inc", strings.Join([]string{"artist-credits", "releases", "release-groups"}, "+"))

	var recordingRes recording
	err := sendRequest(ctx, endpoint, p.limiter, &p.userAgent, params, &recordingRes)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch recording by ID : %w", err)
	}

	return p.convertRecordingToTrack(&recordingRes, album), nil
}

func (p *MusicBrainzProvider) SearchTrack(ctx context.Context, title, artist, album string) (*TrackMetadata, error) {
	endpoint := fmt.Sprintf("%s/recording", p.baseURL)
	query := fmt.Sprintf(`recording:"%s"`, common.EscapeLucene(title))

	if artist != "" {
		query = query + fmt.Sprintf(` AND artistname:"%s"`, common.EscapeLucene(artist))
	}

	if album != "" {
		query = query + fmt.Sprintf(` AND release:"%s"`, common.EscapeLucene(album))
	}

	// Artist-credits and releases are already inc for some reason
	params := url.Values{
		"fmt":   {"json"},
		"query": {query},
	}

	params.Set("inc", strings.Join([]string{"artist-credits", "releases", "release-groups"}, "+"))

	var recordingRes struct {
		Recordings []recording `json:"recordings"`
	}
	err := sendRequest(ctx, endpoint, p.limiter, &p.userAgent, params, &recordingRes)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch recording by name : %w", err)
	}

	if len(recordingRes.Recordings) == 0 {
		return nil, errors.New("no recording found")
	}

	bestCandidate := recordingRes.Recordings[0]
	for _, rec := range recordingRes.Recordings {
		if len(rec.Releases) > len(bestCandidate.Releases) {
			bestCandidate = rec
		}
	}

	return p.convertRecordingToTrack(&bestCandidate, album), nil
}

// GetArtistImage is not implemented by this provider as MusicBrainz doesn't provide images for artists
func (p *MusicBrainzProvider) GetArtistImage(ctx context.Context, mbid, name string) (string, error) {
	return "", common.ErrNotImplemented
}

// convertRecordingToTrack converts a MusicBrainz's recording response to a standardized TrackMetadata Provider response
func (p *MusicBrainzProvider) convertRecordingToTrack(rec *recording, album string) *TrackMetadata {
	track := &TrackMetadata{
		Title:    rec.Title,
		MBID:     &rec.ID,
		Duration: time.Duration(rec.Length) * time.Millisecond,
	}

	// Convert artists
	var artists []ArtistMetadata
	for _, credit := range rec.ArtistCredit {
		artists = append(artists, ArtistMetadata{
			Name:     credit.Name,
			SortName: credit.Artist.SortName,
			MBID:     &credit.Artist.ID,
		})
	}
	track.Artists = artists

	best := p.findBestRelease(rec.Releases, album)
	if best != nil {
		track.Album = AlbumMetadata{Title: best.Title, MBID: &best.ID}
	}

	return track
}

// convertReleaseToAlbum converts MusicBrainz's release response to a standardized AlbumMetadata Provider response
func (p *MusicBrainzProvider) convertReleaseToAlbum(releaseDetails *release) *AlbumMetadata {
	album := &AlbumMetadata{
		Title:     releaseDetails.Title,
		MBID:      &releaseDetails.ID,
		AlbumType: releaseDetails.ReleaseGroup.PrimaryType,
	}

	// Convert Artists
	var artists []ArtistMetadata
	for _, credit := range releaseDetails.ArtistCredit {
		artists = append(artists, ArtistMetadata{
			Name:     credit.Name,
			SortName: credit.Artist.SortName,
			MBID:     &credit.Artist.ID,
		})
	}

	album.Artists = artists

	return album
}

// findBestRelease selects the "best" release
func (p *MusicBrainzProvider) findBestRelease(releases []release, albumTitle string) *release {
	if len(releases) == 0 {
		return nil
	}

	// I have no fucking clue on how to determine the best release, so
	// In case a release has the same exact title, take it, otherwise take the first dated + official release
	bestRelease := releases[0]
	for _, r := range releases {
		if strings.ToLower(r.Title) == strings.ToLower(albumTitle) {
			bestRelease = r
			break
		}

		if r.Date != "" && r.Status == "Official" && r.ReleaseGroup.PrimaryType == "Album" &&
			(bestRelease.Date == "" || r.Date < bestRelease.Date) {
			bestRelease = r
		}
	}

	return &bestRelease
}

// GetAlbum fetches complete release information from MusicBrainz.
func (p *MusicBrainzProvider) GetAlbum(ctx context.Context, id string) (*AlbumMetadata, error) {
	endpoint := fmt.Sprintf("%s/release/%s", p.baseURL, id)
	params := url.Values{
		"fmt": {"json"},
	}
	params.Set("inc", strings.Join([]string{"artists", "artist-credits", "release-groups"}, "+"))

	var details release
	err := sendRequest(ctx, endpoint, p.limiter, &p.userAgent, params, &details)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch release details: %w", err)
	}

	return p.convertReleaseToAlbum(&details), nil
}

// GetAlbumImage fetches the album cover URL from Cover Art Archive.
// 307 redirect to an index.json file, if there is a release with this MBID.
// 400 if {mbid} cannot be parsed as a valid UUID.
// 404 if there is no release with this MBID.
// 405 if the request method is not one of GET or HEAD.
// 406 if the server is unable to generate a response suitable to the Accept header.
// 503 if the user has exceeded their rate limit.
func (p *MusicBrainzProvider) GetAlbumImage(ctx context.Context, mbid, title, artist string) (string, error) {
	if mbid == "" {
		return "", nil
	}
	endpoint := fmt.Sprintf("%s/release/%s", p.coverBaseURL, mbid)

	var coverResp coverArtResponse
	err := sendRequest(ctx, endpoint, p.limiter, &p.userAgent, nil, &coverResp)
	if err != nil {
		return "", nil // No cover art available, not an error
	}

	// TODO: Handle multiple images
	// Find front cover
	for _, image := range coverResp.Images {
		if image.Front {
			return image.Image, nil
		}
	}

	// Fallback to first image if no front cover marked
	if len(coverResp.Images) > 0 {
		return coverResp.Images[0].Image, nil
	}

	return "", nil
}
