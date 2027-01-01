package importers

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/rangodisco/yhar/api/dto"
	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/services"
)

type mBIDMapping struct {
	RecordingName  string `json:"recording_name"`
	RecordingMBID  string `json:"recording_mbid"`
	ReleaseMBID    string `json:"release_mbid"`
	CAAID          *int64 `json:"caa_id"`
	CAAReleaseMBID string `json:"caa_release_mbid"`
	Artists        []struct {
		Name string `json:"artist_credit_name"`
		MBID string `json:"artist_mbid"`
	} `json:"artists"`
}

type listenBrainzListen struct {
	ListenedAt    float64 `json:"listened_at"`
	TrackMetadata struct {
		TrackName      string `json:"track_name"`
		ArtistName     string `json:"artist_name"`
		ReleaseName    string `json:"release_name"`
		AdditionalInfo struct {
			Duration      float64 `json:"duration"`
			DurationMs    float64 `json:"duration_ms"`
			RecordingMBID string  `json:"recording_mbid"`
			ReleaseMBID   string  `json:"release_mbid"`
		} `json:"additional_info"`
		MBIDMapping *mBIDMapping `json:"mbid_mapping"`
	} `json:"track_metadata"`
}

type ListenBrainzImporter struct {
	path      string
	scrobbles *services.ScrobbleService
}

func NewListenBrainzImporter(scrobbles *services.ScrobbleService) *ListenBrainzImporter {
	return &ListenBrainzImporter{
		path:      "import/listenbrainz",
		scrobbles: scrobbles,
	}
}

// Import reads every listen files for a given user.
func (i *ListenBrainzImporter) Import(ctx context.Context, userID int64, username string) error {
	files, err := filepath.Glob(filepath.Join(filepath.Join(i.path, strconv.FormatInt(userID, 10)), "*.jsonl"))
	if err != nil {
		return fmt.Errorf("unable to list files: %w", err)
	}
	slices.Sort(files)

	for _, file := range files {
		err = i.importFile(ctx, file, username)
		if err != nil {
			return fmt.Errorf("unable to import file %s: %w", file, err)
		}
	}

	return nil
}

func (i *ListenBrainzImporter) importFile(ctx context.Context, file, username string) error {
	entries, err := i.parseFile(file, username)
	if err != nil {
		slog.Error("unable to parse listens file", slog.String("file", file), slog.String("error", err.Error()))
		// Throw away the whole file. TODO: Could do better ig
		return os.Rename(file, file+".failed")
	}

	var success, failed, skipped int
	for _, entry := range entries {

		if ctx.Err() != nil {
			return ctx.Err()
		}

		_, err = i.scrobbles.HandleNewScrobble(ctx, &entry)
		if err != nil {
			if errors.Is(err, services.ErrScrobbleAlreadyExists) {
				skipped++
				slog.Debug("scrobble already exists, skipping",
					slog.String("artist", entry.GetMainArtist()),
					slog.String("track", entry.Title),
				)
				continue
			}

			failed++
			slog.Error("unable to import scrobble",
				slog.String("artist", entry.GetMainArtist()),
				slog.String("track", entry.Title),
				slog.Time("date", entry.ListenedAt),
				slog.String("error", err.Error()),
			)
			continue
		}

		success++
		slog.Debug("scrobble imported successfully",
			slog.String("artist", entry.GetMainArtist()),
			slog.String("track", entry.Title),
		)
	}

	slog.Info("file imported",
		slog.String("file", file),
		slog.Int("success", success),
		slog.Int("failed", failed),
		slog.Int("skipped", skipped),
	)

	return os.Remove(file)
}

// parseFile reads the listens for a single file (a month worth of listens) and returns the unified scrobble struct
func (i *ListenBrainzImporter) parseFile(path, username string) ([]dto.UnifiedScrobbleEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to open file: %w", err)
	}
	defer file.Close()

	var entries []dto.UnifiedScrobbleEntry
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)

	for l := 1; scanner.Scan(); l++ {
		if len(scanner.Bytes()) == 0 {
			continue
		}

		var listen listenBrainzListen
		err = json.Unmarshal(scanner.Bytes(), &listen)
		if err != nil {
			return nil, fmt.Errorf("unable to unmarshal line: %d: %w", l, err)
		}

		entries = append(entries, i.convertListenToUnifiedEntry(listen, username))
	}

	return entries, scanner.Err()
}

func (i *ListenBrainzImporter) convertListenToUnifiedEntry(listen listenBrainzListen, username string) dto.UnifiedScrobbleEntry {
	// Basic build with client's information. In case ListenBrainz matched a MusicBrainz's recording, we'll later use MBIDMapping to enrich the track.
	entry := dto.UnifiedScrobbleEntry{
		Username:   username,
		Title:      listen.TrackMetadata.TrackName,
		Artists:    []dto.ArtistEntry{{Name: listen.TrackMetadata.ArtistName}},
		Album:      dto.AlbumEntry{Title: listen.TrackMetadata.ReleaseName, MusicBrainzID: listen.TrackMetadata.AdditionalInfo.ReleaseMBID},
		ListenedAt: time.Unix(int64(listen.ListenedAt), 0),
		Origin:     models.ScrobbleOriginListenBrainz,
	}

	if listen.TrackMetadata.AdditionalInfo.RecordingMBID != "" {
		entry.MusicBrainzID = &listen.TrackMetadata.AdditionalInfo.RecordingMBID
	}

	// Duration is either sent in ms or s, for whatever reason.
	if listen.TrackMetadata.AdditionalInfo.Duration > 0 {
		entry.Duration = strconv.FormatFloat(listen.TrackMetadata.AdditionalInfo.Duration, 'f', -1, 64)
	} else if listen.TrackMetadata.AdditionalInfo.DurationMs > 0 {
		entry.Duration = strconv.FormatFloat(listen.TrackMetadata.AdditionalInfo.DurationMs/1000, 'f', -1, 64)
	}

	// Nil in case ListenBrainz matched nothing on their side.
	if listen.TrackMetadata.MBIDMapping == nil {
		return entry
	}

	i.preEnrichTrack(&entry, listen.TrackMetadata.MBIDMapping)

	return entry
}

// preEnrichTrack fills our entry with the matched MusicBrainz's data to prevent another fetch later on
func (i *ListenBrainzImporter) preEnrichTrack(entry *dto.UnifiedScrobbleEntry, mbMapping *mBIDMapping) {
	entry.Title = mbMapping.RecordingName
	entry.MusicBrainzID = &mbMapping.RecordingMBID

	artists := make([]dto.ArtistEntry, 0, len(mbMapping.Artists))
	for _, a := range mbMapping.Artists {
		artists = append(artists, dto.ArtistEntry{Name: a.Name, MusicBrainzID: a.MBID})
	}
	entry.Artists = artists

	if entry.Album.MusicBrainzID == "" {
		entry.Album.MusicBrainzID = mbMapping.ReleaseMBID
	}

	if mbMapping.CAAID != nil {
		// TODO: remove magic string
		entry.Album.ImageURL = fmt.Sprintf("https://coverartarchive.org/release/%s/%d-500.jpg", mbMapping.CAAReleaseMBID, *mbMapping.CAAID)
	}
}
