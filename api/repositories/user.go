package repositories

import (
	"context"
	"fmt"

	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	BaseRepository[models.User]
}

func NewUserRepository(Db *gorm.DB) *UserRepository {
	return &UserRepository{
		BaseRepository[models.User]{Db: Db, Table: "users"},
	}
}

func (r *UserRepository) PersistFirstUser(ctx context.Context, user *models.User) error {
	return r.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Parameter{}).
			Where("key = ? and value = ?", models.ParameterSetupCompleted, "false").
			Update("value", "true")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("setup was already completed")
		}

		return tx.Create(user).Error
	})
}
