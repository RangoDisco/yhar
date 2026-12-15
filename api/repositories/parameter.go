package repositories

import (
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

type ParameterRepository struct {
	BaseRepository[models.Parameter]
}

func NewParameterRepository(Db *gorm.DB) *ParameterRepository {
	return &ParameterRepository{
		Db: Db, Table: "parameters",
	}
}
