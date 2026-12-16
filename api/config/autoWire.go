package config

import (
	"github.com/rangodisco/yhar/api/handlers"
	"github.com/rangodisco/yhar/api/importers"
	"github.com/rangodisco/yhar/api/pollers"
	"github.com/rangodisco/yhar/api/providers"
	"github.com/rangodisco/yhar/api/repositories"
	"github.com/rangodisco/yhar/api/services"
	"gorm.io/gorm"
)

type Repositories struct {
	Album     *repositories.AlbumRepository
	Artist    *repositories.ArtistRepository
	Genre     *repositories.GenreRepository
	Image     *repositories.ImageRepository
	Parameter *repositories.ParameterRepository
	Role      *repositories.RoleRepository
	Scrobble  *repositories.ScrobbleRepository
	Search    *repositories.SearchRepository
	Session   *repositories.SessionRepository
	Stats     *repositories.StatsRepository
	Track     *repositories.TrackRepository
	User      *repositories.UserRepository
}

type Services struct {
	Album         *services.AlbumService
	Artist        *services.ArtistService
	Auth          *services.AuthService
	Genre         *services.GenreService
	Image         *services.ImageService
	Metadata      *services.MetadataService
	Parameter     *services.ParameterService
	Scrobble      *services.ScrobbleService
	ScrobbleStats *services.ScrobbleStatsService
	Search        *services.SearchService
	Session       *services.SessionService
	Track         *services.TrackService
	User          *services.UserService
}

type Handlers struct {
	Album         *handlers.AlbumHandler
	Artist        *handlers.ArtistHandler
	Auth          *handlers.AuthHandler
	Health        *handlers.HealthHandler
	Image         *handlers.ImageHandler
	Parameter     *handlers.ParameterHandler
	Scrobble      *handlers.ScrobbleHandler
	ScrobbleStats *handlers.ScrobbleStatsHandler
	Search        *handlers.SearchHandler
	User          *handlers.UserHandler
}

type Pollers struct {
	Subsonic pollers.PlayerPoller
}

type Importers struct {
	Maloja importers.Importer
}

func AutoWire(db *gorm.DB, env *Env) (*Repositories, *Services, *Handlers, *Pollers, *Importers) {
	repos := &Repositories{
		Scrobble:  repositories.NewScrobbleRepository(db),
		Album:     repositories.NewAlbumRepository(db),
		Artist:    repositories.NewArtistRepository(db),
		Genre:     repositories.NewGenreRepository(db),
		Image:     repositories.NewImageRepository(db),
		Parameter: repositories.NewParameterRepository(db),
		User:      repositories.NewUserRepository(db),
		Track:     repositories.NewTrackRepository(db),
		Stats:     repositories.NewStatsRepository(db),
		Search:    repositories.NewSearchRepository(db),
		Session:   repositories.NewSessionRepository(db),
		Role:      repositories.NewRoleRepository(db),
	}

	pvds := []providers.MetadataProvider{
		providers.NewMusicBrainzProvider(),
		providers.NewDeezerProvider(),
	}

	imageService := services.NewImageService(repos.Image, env.BaseURL)
	genreService := services.NewGenreService(repos.Genre)
	authService := services.NewAuthService(repos.User, repos.Role, env.JWTSecret, env.RefreshSecret)
	albumService := services.NewAlbumService(repos.Album, imageService)
	artistService := services.NewArtistService(repos.Artist, imageService, genreService)
	metaService := services.NewMetadataService(pvds)
	trackService := services.NewTrackService(repos.Track)
	userService := services.NewUserService(repos.User)
	scrobbleStatsService := services.NewScrobbleStatsService(repos.Stats)
	scrobbleService := services.NewScrobbleService(repos.Scrobble, userService, trackService, artistService, albumService, metaService)
	sessionService := services.NewSessionService(repos.Session, scrobbleService)
	searchService := services.NewSearchService(repos.Search)
	paramService := services.NewParameterService(repos.Parameter)

	svs := &Services{
		Album:         albumService,
		Artist:        artistService,
		Auth:          authService,
		Genre:         genreService,
		Image:         imageService,
		Metadata:      metaService,
		Parameter:     paramService,
		Scrobble:      scrobbleService,
		ScrobbleStats: scrobbleStatsService,
		Search:        searchService,
		Session:       sessionService,
		Track:         trackService,
		User:          userService,
	}

	plrs := &Pollers{
		Subsonic: pollers.NewSubsonicPoller(svs.Session, repos.Session, env.SubsonicBaseURL, env.SubsonicUser, env.SubsonicPassword),
	}

	hdls := &Handlers{
		Album:         handlers.NewAlbumHandler(svs.Album),
		Auth:          handlers.NewAuthHandler(svs.Auth),
		Artist:        handlers.NewArtistHandler(svs.Artist),
		Health:        handlers.NewHealthHandler(),
		Image:         handlers.NewImageHandler(svs.Image),
		Parameter:     handlers.NewParameterHandler(svs.Parameter),
		User:          handlers.NewUserHandler(svs.Auth),
		Scrobble:      handlers.NewScrobbleHandler(plrs.Subsonic, svs.Scrobble),
		ScrobbleStats: handlers.NewScrobbleStatsHandler(svs.ScrobbleStats),
		Search:        handlers.NewSearchHandler(svs.Search),
	}

	impts := &Importers{
		Maloja: importers.NewMalojaImporter(svs.Scrobble),
	}

	return repos, svs, hdls, plrs, impts
}
