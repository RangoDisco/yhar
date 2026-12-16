package models

type Image struct {
	Timestamps
	ID   int64  `json:"id" gorm:"primary_key;autoIncrement"`
	Path string `json:"path" gorm:"not null"`
	Type string `json:"type" gorm:"type:varchar(50);not null"`
}
