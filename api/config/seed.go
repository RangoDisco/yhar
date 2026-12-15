package config

import (
	"errors"

	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	seedRoles(db)

	err := seedPermissions(db)
	if err != nil {
		return err
	}

	err = seedParameters(db)
	if err != nil {
		return err
	}

	return nil
}

func seedRoles(db *gorm.DB) {
	roles := []models.RoleName{models.RoleAdmin, models.RoleUser}

	for _, name := range roles {
		var count int64
		db.Model(&models.Role{}).Where("name = ?", name).Count(&count)
		if count > 0 {
			continue
		}

		db.Create(&models.Role{Name: name})
	}
}

func seedPermissions(db *gorm.DB) error {
	var perms []models.Permission

	pn := []models.PermissionName{
		models.PermissionUpdateArtist,
		models.PermissionUpdateAlbum,
		models.PermissionImageUpload,
		models.PermissionManualScrobble,
		models.PermissionCreateUser,
	}

	for _, n := range pn {
		var perm models.Permission
		result := db.Where("name = ?", n).First(&perm)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			perm = models.Permission{Name: n}
			db.Create(&perm)
		}

		perms = append(perms, perm)
	}

	// Admins get all permissions
	var adminRole models.Role
	db.Where("name = ?", models.RoleAdmin).First(&adminRole)

	for _, p := range perms {
		err := db.Model(&adminRole).Association("Permissions").Append(&p)
		if err != nil {
			return err
		}
	}

	return nil
}

func seedParameters(db *gorm.DB) error {
	p := []models.ParameterKey{models.ParameterSetupCompleted}

	for _, k := range p {
		var param models.Parameter
		result := db.Where("key = ?", k).First(&param)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			param = models.Parameter{Key: k, Value: "false"}
			db.Create(&param)
		}
	}
	return nil
}
