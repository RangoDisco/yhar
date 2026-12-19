package repositories

import (
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

type ScrobbleRepository struct {
	BaseRepository[models.Scrobble]
}

func NewScrobbleRepository(Db *gorm.DB) *ScrobbleRepository {
	return &ScrobbleRepository{
		BaseRepository[models.Scrobble]{Db: Db, Table: "scrobbles"},
	}
}
