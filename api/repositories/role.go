package repositories

import (
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

type RoleRepository struct {
	BaseRepository[models.Role]
}

func NewRoleRepository(Db *gorm.DB) *RoleRepository {
	return &RoleRepository{
		Db: Db, Table: "roles",
	}
}
