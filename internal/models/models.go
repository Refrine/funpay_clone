package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Login    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

type Product struct {
	gorm.Model
	Title       string  `gorm:"not null"`
	Description string  `gorm:"type:text"`
	Price       float64 `gorm:"not null"`
	OwnerID     uint
	Owner       User `gorm:"foreignKey:OwnerID"`
}