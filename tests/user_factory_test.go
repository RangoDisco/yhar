package tests

import (
	"context"
	"testing"

	"github.com/rangodisco/yhar/api/models"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUser(t *testing.T, db *gorm.DB, name, password string, role models.RoleName, isPublic bool) models.User {
	t.Helper()

	var roleRecord models.Role
	err := db.Where("name = ?", role).First(&roleRecord).Error
	require.NoError(t, err)

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	require.NoError(t, err)

	ctx := context.Background()
	rawUser := models.User{
		Username: name,
		Password: string(hashed),
		RoleID:   roleRecord.ID,
		IsPublic: isPublic,
	}

	err = db.WithContext(ctx).Create(&rawUser).Error
	require.NoError(t, err)

	var u models.User
	err = db.WithContext(ctx).Preload("Role.Permissions").Where("id = ?", rawUser.ID).Find(&u).Error
	require.NoError(t, err)

	return u
}
