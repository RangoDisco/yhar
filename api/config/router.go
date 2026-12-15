package config

import (
	"time"

	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/middlewares"
	"github.com/rangodisco/yhar/api/models"
)

func SetupRouter(
	s *Services,
	h *Handlers,
	authMiddleware gin.HandlerFunc,
) *gin.Engine {
	r := gin.New()

	r.Static("/images", "images")

	api := r.Group("/api")
	api.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	api.Use(middlewares.LoggerMiddleware())
	api.Use(cors.Default())
	api.Use(middlewares.SecurityMiddleware())
	api.Use(middlewares.RateLimiter())
	api.Use(middlewares.TimeoutMiddleware(10 * time.Second))

	api.GET("/health", h.Health.Check)

	params := api.Group("/parameters")
	params.GET("/setup", h.Parameter.GetIsSetup)

	// AUTH
	auth := api.Group("/auth")
	auth.POST("/login", h.Auth.Login)
	auth.POST("/refresh", h.Auth.Refresh)
	auth.POST("/register-first", h.Auth.RegisterFirstUser)

	protected := api.Group("/")
	protected.Use(authMiddleware)

	// Image
	protected.POST("/images", middlewares.RequirePermissions([]models.PermissionName{models.PermissionImageUpload}), h.Image.Upload)

	// Artists
	protected.PATCH("/artists/:id", middlewares.RequirePermissions([]models.PermissionName{models.PermissionUpdateArtist}), h.Artist.Update)

	// Albums
	protected.PATCH("/albums/:id", middlewares.RequirePermissions([]models.PermissionName{models.PermissionUpdateAlbum}), h.Album.Update)

	// THIRDPARTY
	subsonic := protected.Group("/subsonic")
	subsonic.GET("/getNowPlaying", middlewares.RequirePermissions([]models.PermissionName{models.PermissionManualScrobble}), h.Scrobble.ManualNowPlayingPoll)

	// Scrobbles
	protected.DELETE("/scrobbles/:id", h.Scrobble.Delete)
	protected.POST("/scrobbles", middlewares.RequirePermissions([]models.PermissionName{models.PermissionManualScrobble}), h.Scrobble.Create)

	// Search
	protected.GET("/contents/search", h.Search.Search)

	// USER DATA
	protected.POST("/users", middlewares.RequirePermissions([]models.PermissionName{models.PermissionCreateUser}), h.User.CreateUser)
	user := protected.Group("/users/:userID")
	user.Use(middlewares.CheckUserPrivacy(s.User))

	user.GET("", h.User.GetUser)

	// User's Scrobbles
	userScrobbles := user.Group("/scrobbles")
	userScrobbles.GET("/history", h.ScrobbleStats.GetUserHistory)

	// User's Stats
	userStats := user.Group("/stats")
	userStats.GET("/artists/top", h.ScrobbleStats.GetUserTopArtists)
	userStats.GET("/artists/:artistID/timeline", h.ScrobbleStats.GetArtistTimeline)

	userStats.GET("/albums/top", h.ScrobbleStats.GetUserTopAlbums)
	userStats.GET("/albums/:albumID/timeline", h.ScrobbleStats.GetAlbumTimeline)

	userStats.GET("/tracks/top", h.ScrobbleStats.GetUserTopTracks)
	userStats.GET("/tracks/:trackID/timeline", h.ScrobbleStats.GetTrackTimeline)
	userStats.GET("/tracks/total", h.ScrobbleStats.GetDistinctListenedCount)

	userStats.GET("/scrobbles/timeline", h.ScrobbleStats.GetTimeline)
	userStats.GET("/scrobbles/total", h.ScrobbleStats.GetTotalListening)
	userStats.GET("/scrobbles/daily-avg", h.ScrobbleStats.GetAvgDailyListens)

	return r
}
