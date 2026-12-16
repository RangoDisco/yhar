package config

import (
	"github.com/rangodisco/yhar/api/models"
	"gorm.io/gorm"
)

func SetupSchema(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.Album{},
		&models.Artist{},
		&models.Genre{},
		&models.Image{},
		&models.Scrobble{},
		&models.Track{},
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.Session{},
		&models.Parameter{},
	)
	if err != nil {
		return err
	}

	err = addTriggers(db)
	if err != nil {
		return err
	}

	// Migration: images.domain was removed. Images are now served same-origin at /images/*,
	// so the stored domain is no longer needed. The content_search view referenced it,
	// so drop the view first, then the column; addViews recreates it without the domain.
	if db.Migrator().HasColumn(&models.Image{}, "domain") {
		if err := db.Exec("DROP VIEW IF EXISTS content_search").Error; err != nil {
			return err
		}
		if err := db.Migrator().DropColumn(&models.Image{}, "domain"); err != nil {
			return err
		}
	}

	err = addViews(db)
	if err != nil {
		return err
	}

	err = addCalendar(db)
	if err != nil {
		return err
	}

	return nil
}

func addTriggers(db *gorm.DB) error {
	err := db.Exec(`
				CREATE OR REPLACE FUNCTION artist_search_trigger() RETURNS trigger AS
				$$
				BEGIN
					NEW.search_vector := to_tsvector('english', COALESCE(NEW.name, ''));
					RETURN NEW;
				END;
				$$ LANGUAGE plpgsql;
				
				CREATE OR REPLACE TRIGGER trg_artist_search
					BEFORE INSERT OR UPDATE
					ON artists
					FOR EACH ROW
				EXECUTE FUNCTION artist_search_trigger();
				
				CREATE OR REPLACE FUNCTION content_search_trigger() RETURNS trigger AS
				$$
				BEGIN
					NEW.search_vector := to_tsvector('english', COALESCE(NEW.title, ''));
					RETURN NEW;
				END;
				$$ LANGUAGE plpgsql;
				
				CREATE OR REPLACE TRIGGER trg_artist_search
					BEFORE INSERT OR UPDATE
					ON artists
					FOR EACH ROW
				EXECUTE FUNCTION artist_search_trigger();
				
				CREATE OR REPLACE TRIGGER trg_album_search
					BEFORE INSERT OR UPDATE
					ON albums
					FOR EACH ROW
				EXECUTE FUNCTION content_search_trigger();
				
				CREATE OR REPLACE TRIGGER trg_track_search
					BEFORE INSERT OR UPDATE
					ON tracks
					FOR EACH ROW
				EXECUTE FUNCTION content_search_trigger();
	`).Error
	if err != nil {
		return err
	}

	return nil
}

func addViews(db *gorm.DB) error {
	searchQuery := db.Raw(`
					SELECT 'artists' as content_type, a.id as content_id, search_vector as value, a.name as title, i.path
					FROM artists a
							 LEFT JOIN images i ON i.id = a.picture_id
					WHERE a.deleted_at IS null
					UNION
					SELECT 'albums' AS content_type, al.id as content_id, search_vector as value, al.title, i.path
					FROM albums al
							 LEFT JOIN images i ON i.id = al.picture_id
					WHERE al.deleted_at IS null
					UNION
					SELECT 'tracks' AS content_type, tr.id as content_id, tr.search_vector as value, tr.title, i.path
					FROM tracks tr
							 LEFT JOIN albums al ON al.id = tr.album_id
							 LEFT JOIN images i ON i.id = al.picture_id
					WHERE tr.deleted_at IS null
	`)

	err := db.Migrator().CreateView("content_search", gorm.ViewOption{Query: searchQuery, Replace: true})
	if err != nil {
		return err
	}
	return nil
}

func addCalendar(db *gorm.DB) error {
	return db.Exec(`
	CREATE TABLE IF NOT EXISTS date_calendar
	(
		date_id        integer  not null
			constraint date_calendar_date_pk
				primary key,
		date           date     not null,
		epoch          bigint   not null,
		day_of_week    integer  not null,
		day_of_month   integer  not null,
		day_of_quarter integer  not null,
		day_of_year    integer  not null,
		week_of_month  integer  not null,
		week_of_year   integer  not null,
		month          integer  not null,
		quarter        integer  not null,
		year           integer  not null,
		yyyymm         varchar  not null,
		is_weekend     smallint not null
	);

	create index if not exists date_calendar_date_ac_idx
		on date_calendar (date);

	create index if not exists date_calendar_yyyymm_ac_idx
		on date_calendar (yyyymm);
`).Error
}
