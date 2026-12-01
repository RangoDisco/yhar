package config

import (
	"time"

	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/middlewares"
)

func SetupRouter(
	s *Services,
	h *Handlers,
	authMiddleware gin.HandlerFunc,
) *gin.Engine {
	r := gin.New()

	api := r.Group("/api")
	api.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	api.Use(middlewares.LoggerMiddleware())
	api.Use(cors.Default())
	api.Use(middlewares.SecurityMiddleware())
	api.Use(middlewares.RateLimiter())
	api.Use(middlewares.TimeoutMiddleware(10 * time.Second))

	r.Static("/images", "images")

	// AUTH
	auth := api.Group("/auth")
	auth.POST("/login", h.Auth.Login)
	auth.POST("/refresh", h.Auth.Refresh)

	protected := api.Group("/")
	protected.Use(authMiddleware)

	// Image
	protected.POST("/images", middlewares.RequirePermissions([]string{"IMAGE_UPLOAD"}), h.Image.Upload)

	// Artists
	protected.PATCH("/artists/:id", middlewares.RequirePermissions([]string{"UPDATE_ARTIST"}), h.Artist.Update)

	// Albums
	protected.PATCH("/albums/:id", middlewares.RequirePermissions([]string{"UPDATE_ALBUM"}), h.Album.Update)

	// THIRDPARTY
	subsonic := protected.Group("/subsonic")
	subsonic.GET("/getNowPlaying", middlewares.RequirePermissions([]string{"MANUAL_SCROBBLE"}), h.Scrobble.ManualNowPlayingPoll)

	// Scrobbles
	protected.DELETE("/scrobbles/:id", h.Scrobble.Delete)
	protected.POST("/scrobbles", middlewares.RequirePermissions([]string{"MANUAL_SCROBBLE"}), h.Scrobble.Create)

	// Search
	protected.GET("/contents/search", h.Search.Search)

	// USER DATA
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
