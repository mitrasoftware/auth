package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name   string `gorm:"name"`
	Role   string `gorm:"role"`
	Phone  string `gorm:"phone"`
	Father string `gorm:"father"`
	Mother string `gorm:"mother"`
	DOB    string `gorm:"dob"`

	Email    string `gorm:"unique"`
	Password string `gorm:"password"`
}
