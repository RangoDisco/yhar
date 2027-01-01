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

	err = seedCalendar(db)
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
		models.PermissionImportScrobbles,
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

	var adminRole models.Role
	db.Where("name = ?", models.RoleAdmin).First(&adminRole)
	var userRole models.Role
	db.Where("name = ?", models.RoleUser).First(&userRole)

	for _, p := range perms {
		// Admins get all permissions
		err := db.Model(&adminRole).Association("Permissions").Append(&p)
		if err != nil {
			return err
		}

		if p.Name == models.PermissionImportScrobbles {
			err = db.Model(&userRole).Association("Permissions").Append(&p)
			if err != nil {
				return err
			}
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

func seedCalendar(db *gorm.DB) error {

	// Prevent re-inserting the whole table
	var count int64
	err := db.Table("date_calendar").Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	return db.Exec(`
	INSERT INTO date_calendar (
		date_id, date, epoch, day_of_week, day_of_month, day_of_quarter,
		day_of_year, week_of_month, week_of_year, month, quarter, year,
		yyyymm, is_weekend
	)
	SELECT TO_CHAR(datum,'yyyymmdd')::INT AS date_id,
	       datum AS date,
	       EXTRACT(epoch FROM datum) AS epoch,
	       EXTRACT(isodow FROM datum) AS day_of_week,
	       EXTRACT(DAY FROM datum) AS day_of_month,
	       datum - DATE_TRUNC('quarter',datum)::DATE +1 AS day_of_quarter,
	       EXTRACT(doy FROM datum) AS day_of_year,
	       TO_CHAR(datum,'W')::INT AS week_of_month,
	       EXTRACT(week FROM datum) AS week_of_year,
	       EXTRACT(MONTH FROM datum) AS month_,
	       EXTRACT(quarter FROM datum) AS quarter_,
	       EXTRACT(isoyear FROM datum) AS year_,
	       TO_CHAR(datum,'yyyymm') AS yyyymm,
	       CASE WHEN EXTRACT(isodow FROM datum) IN (6,7) THEN 1 ELSE 0 END AS is_weekend
	FROM (SELECT datum::date FROM GENERATE_SERIES (
	    DATE '2000-01-01',
	    DATE '2050-12-31',
	    INTERVAL '1 day'
	) AS datum) dates_series
	ON CONFLICT (date_id) DO NOTHING;
	`).Error
}
