package providers

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/rangodisco/yhar/api/common"
)

type DeezerProvider struct {
	baseURL string
}

type ArtistRes struct {
	Data []Artist `json:"data"`
}

type Artist struct {
	Name    string `json:"name"`
	Picture string `json:"picture_medium"`
}

type AlbumRes struct {
	Data []Album `json:"data"`
}

type Album struct {
	Title  string `json:"title"`
	Cover  string `json:"cover_medium"`
	Artist Artist `json:"artist"`
}

func NewDeezerProvider() MetadataProvider {
	return &DeezerProvider{
		baseURL: "https://api.deezer.com/search",
	}
}

func (d *DeezerProvider) GetTrack(ctx context.Context, id, album string) (*TrackMetadata, error) {
	return nil, common.ErrNotImplemented
}
func (d *DeezerProvider) SearchTrack(ctx context.Context, title, artist, album string) (*TrackMetadata, error) {
	return nil, common.ErrNotImplemented
}

func (d *DeezerProvider) GetAlbum(ctx context.Context, id string) (*AlbumMetadata, error) {
	return nil, common.ErrNotImplemented
}

func (d *DeezerProvider) GetArtistImage(ctx context.Context, _, name string) (string, error) {
	params := url.Values{
		"q": {name},
	}

	endpoint := fmt.Sprintf("%s/%s", d.baseURL, "artist")

	var artistRes ArtistRes
	err := sendRequest(ctx, endpoint, nil, nil, params, &artistRes)
	if err != nil {
		return "", fmt.Errorf("unable to query artist: %w", err)
	}

	if artistRes.Data == nil || len(artistRes.Data) == 0 {
		return "", errors.New("no artist found")
	}

	artist := artistRes.Data[0]

	return artist.Picture, nil
}

func (d *DeezerProvider) GetAlbumImage(ctx context.Context, _, title, artist string) (string, error) {
	params := url.Values{
		"q": {title},
	}

	endpoint := fmt.Sprintf("%s/%s", d.baseURL, "album")

	var albumRes AlbumRes
	err := sendRequest(ctx, endpoint, nil, nil, params, &albumRes)
	if err != nil {
		return "", fmt.Errorf("unable to search album: %w", err)
	}

	if albumRes.Data == nil || len(albumRes.Data) == 0 {
		return "", errors.New("no album found")
	}

	for _, album := range albumRes.Data {
		if strings.ToLower(album.Title) == strings.ToLower(title) && strings.ToLower(album.Artist.Name) == strings.ToLower(artist) {
			return album.Cover, nil
		}
	}

	return "", errors.New("no matching album found")
}
