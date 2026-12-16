package tests

import (
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/config"
	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	dsn := os.Getenv("TEST_DSN")
	db, _ := gorm.Open(postgres.Open(dsn))

	err := config.SetupSchema(db)
	if err != nil {
		panic(err)
	}

	err = config.SeedData(db)
	if err != nil {
		panic(err)
	}
}

func SetupDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DSN")
	db, _ := gorm.Open(postgres.Open(dsn))

	tx := db.Begin()

	return tx
}

func SetupRouter(t *testing.T, db *gorm.DB, caller *models.User) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	_, s, h, _, _ := config.AutoWire(db, &config.Env{
		JWTSecret:     os.Getenv("JWT_SECRET"),
		RefreshSecret: os.Getenv("REFRESH_SECRET"),
		BaseURL:       os.Getenv("BASE_URL"),
	})

	if caller != nil {
		return config.SetupRouter(s, h, func(c *gin.Context) {
			c.Set("user", &request.UserPassport{ID: caller.ID, Username: caller.Username, Role: caller.Role})
		})
	}

	return config.SetupRouter(s, h, func(c *gin.Context) {
		c.Set("user", nil)
	})
}
