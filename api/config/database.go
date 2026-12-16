package config

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var logLevel logger.LogLevel

func SetupDatabase() (*gorm.DB, error) {
	switch env.GinMode {
	case gin.DebugMode:
		logLevel = logger.Info
		return initDatabase()
	case gin.TestMode:
		logLevel = logger.Info
		panic("not implemented yet")
	default:
		logLevel = logger.Silent
		return initDatabase()
	}
}

func initDatabase() (*gorm.DB, error) {
	db, err := openDatabaseSession()
	if err != nil {
		return nil, err
	}

	err = SetupSchema(db)
	if err != nil {
		return nil, err
	}

	err = SeedData(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func openDatabaseSession() (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		env.DBHost, env.DBUser, env.DBPassword, env.DBName, env.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:         logger.Default.LogMode(logLevel),
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(20)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}
