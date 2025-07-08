package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username       string `json:"username" gorm:"unique"`
	Name           string `json:"name"`
	Email          string `gorm:"unique" json:"email"`
	Password       string `json:"password"`
	ResetToken     string `json:"reset_token"`
	ProfilePicture string `json:"profilepicture"`
	TokenExpires   time.Time
	LikedBooks     []Book `gorm:"many2many:user_liked_books;"`
}
