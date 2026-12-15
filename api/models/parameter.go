package models

import (
	"database/sql/driver"
	"fmt"
)

type ParameterKey string

const (
	ParameterSetupCompleted ParameterKey = "SETUP_COMPLETED"
)

func (pk *ParameterKey) Scan(value interface{}) error {
	if value == nil {
		*pk = ""
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*pk = ParameterKey(v)
		return nil
	case string:
		*pk = ParameterKey(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into ParameterKey", value)
	}
}

func (pk ParameterKey) Value() (driver.Value, error) { return string(pk), nil }

type Parameter struct {
	Timestamps
	ID    int64        `json:"id" gorm:"primary_key;autoIncrement"`
	Key   ParameterKey `json:"key" gorm:"type:varchar(255);not null"`
	Value string       `json:"value" gorm:"type:varchar(255);not null"`
}
