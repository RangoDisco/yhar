package models

import (
	"database/sql/driver"
	"fmt"
)

type UserOrigin string

const (
	UserSubsonic = "SUBSONIC"
	UserLocal    = "LOCAL"
)

func (uo *UserOrigin) Scan(value interface{}) error {
	if value == nil {
		*uo = ""
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*uo = UserOrigin(v)
		return nil
	case string:
		*uo = UserOrigin(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into UserOrigin", value)
	}
}

func (uo UserOrigin) Value() (driver.Value, error) {
	return string(uo), nil
}

type User struct {
	Timestamps
	ID         int64      `json:"id" gorm:"primary_key;autoIncrement"`
	Username   string     `json:"username" gorm:"type:varchar(75);not null;uniqueIndex:,where:deleted_at IS NULL"`
	Origin     string     `json:"origin" gorm:"type:varchar(255);not null"`
	ExternalID string     `json:"external_id" gorm:"type:varchar(255);default: null;uniqueIndex"`
	Scrobbles  []Scrobble `json:"scrobbles" gorm:"foreignKey:UserID;"`
	Password   string     `json:"-" gorm:"type:varchar(255)"`
	RoleID     int64      `json:"role_id"`
	Role       Role       `json:"role" gorm:"foreignKey:RoleID;"`
	IsPublic   bool       `json:"is_public" gorm:"not null;default:false"`
}
