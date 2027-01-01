package models

import (
	"database/sql/driver"
	"fmt"
)

type PermissionName string

const (
	PermissionUpdateArtist    PermissionName = "UPDATE_ARTIST"
	PermissionUpdateAlbum     PermissionName = "UPDATE_ALBUM"
	PermissionUpdateTrack     PermissionName = "UPDATE_TRACK"
	PermissionImageUpload     PermissionName = "IMAGE_UPLOAD"
	PermissionManualScrobble  PermissionName = "MANUAL_SCROBBLE"
	PermissionCreateUser      PermissionName = "CREATE_USER"
	PermissionImportScrobbles PermissionName = "IMPORT_SCROBBLES"
)

func (pn *PermissionName) Scan(value any) error {
	if value == nil {
		*pn = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*pn = PermissionName(v)
		return nil
	case string:
		*pn = PermissionName(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into PermissionName", value)
	}
}

func (pn PermissionName) Value() (driver.Value, error) {
	return string(pn), nil
}

type Permission struct {
	Timestamps
	ID   int64          `json:"id" gorm:"primary_key;auto_increment"`
	Name PermissionName `json:"name" gorm:"unique;not null"`
}
