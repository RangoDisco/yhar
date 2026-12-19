package tests

import (
	"log"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/config"
	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DSN")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		log.Fatalf("open test database: %v", err)
	}

	err = config.SetupSchema(db)
	if err != nil {
		log.Fatalf("setup schema: %v", err)
	}

	err = config.SeedData(db)
	if err != nil {
		log.Fatalf("seed data: %v", err)
	}

	testDB = db

	code := m.Run()

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
	}

	os.Exit(code)
}

func SetupDB(t *testing.T) *gorm.DB {
	t.Helper()

	tx := testDB.Begin()
	if tx.Error != nil {
		t.Fatalf("begin test transaction: %v", tx.Error)
	}

	t.Cleanup(func() {
		tx.Rollback()
	})

	return tx
}

func SetupRouter(t *testing.T, db *gorm.DB, caller *models.User) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	env := &config.Env{
		JWTSecret:     os.Getenv("JWT_SECRET"),
		RefreshSecret: os.Getenv("REFRESH_SECRET"),
	}

	_, s, h, _, _ := config.AutoWire(db, env)

	if caller != nil {
		return config.SetupRouter(t.Context(), s, h, func(c *gin.Context) {
			c.Set("user", &request.UserPassport{ID: caller.ID, Username: caller.Username, Role: caller.Role})
		}, env.TrustedProxies)
	}

	return config.SetupRouter(t.Context(), s, h, func(c *gin.Context) {
		c.Set("user", nil)
	}, env.TrustedProxies)
}
