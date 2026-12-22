package model

import "gorm.io/gorm"

const (
	RoleUser       = "user"
	RoleAdmin      = "admin"
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

type User struct {
	gorm.Model
	UserName     string `gorm:"type:varchar(50);uniqueIndex;not null"`
	NickName     string `gorm:"type:varchar(50);not null"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Role         string `gorm:"size:16;not null"`
	Status       string `gorm:"default:active"`
}
