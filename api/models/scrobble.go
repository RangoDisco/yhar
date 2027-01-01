package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

type ScrobbleOrigin string

const (
	ScrobbleOriginListenBrainz ScrobbleOrigin = "LISTENBRAINZ"
	ScrobbleOriginSubsonic     ScrobbleOrigin = "SUBSONIC"
	ScrobbleOriginYoutube      ScrobbleOrigin = "YOUTUBE"
	ScrobbleOriginUnknown      ScrobbleOrigin = "UNKNOWN"
)

func (so *ScrobbleOrigin) Scan(value any) error {
	if value == nil {
		*so = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*so = ScrobbleOrigin(v)
	case string:
		*so = ScrobbleOrigin(v)
	default:
		return fmt.Errorf("cannot scan type %T into ScrobbleOrigin", value)
	}
	return nil
}

func (so ScrobbleOrigin) Value() (driver.Value, error) {
	return string(so), nil
}

type Scrobble struct {
	Timestamps
	ID          int64          `json:"id" gorm:"primary_key;autoIncrement"`
	Origin      ScrobbleOrigin `json:"origin" gorm:"type:varchar(20);not null;default:UNKNOWN"`
	TrackID     int64          `gorm:"index;uniqueIndex:idx_scrobble_dedup,priority:2,where:deleted_at IS NULL"`
	Track       Track          `json:"track" gorm:"foreignKey:TrackID;references:ID;"`
	UserID      int64          `gorm:"index;uniqueIndex:idx_scrobble_dedup,priority:1,where:deleted_at IS NULL"`
	User        User           `json:"user" gorm:"foreignKey:UserID;references:ID;"`
	ScrobbledAt time.Time      `json:"scrobbled_at" gorm:"not null;index;autoCreateTime;uniqueIndex:idx_scrobble_dedup,priority:3,where:deleted_at IS NULL"`
}
