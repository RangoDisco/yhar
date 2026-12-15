package models

import (
	"database/sql/driver"
	"fmt"
)

type RoleName string

const (
	RoleAdmin RoleName = "ADMIN"
	RoleUser  RoleName = "USER"
)

func (rn *RoleName) Scan(value interface{}) error {
	if value == nil {
		*rn = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*rn = RoleName(v)
		return nil
	case string:
		*rn = RoleName(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into RoleName", value)
	}
}

func (rn RoleName) Value() (driver.Value, error) {
	return string(rn), nil
}

type Role struct {
	Timestamps
	ID          int64        `json:"id" gorm:"primary_key;auto_increment"`
	Name        RoleName     `json:"name" gorm:"unique;type:varchar(255);not null"`
	Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions"`
}
