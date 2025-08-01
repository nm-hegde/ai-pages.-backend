package models

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Book struct {
	gorm.Model
	Title       string         `json:"title" gorm:"not null"`
	Author      string         `json:"author" gorm:"not null"`
	CoverImage  string         `json:"cover_image" gorm:"not null"`
	PDFURL      string         `json:"pdf_url" gorm:"not null"`
	Likes       int            `json:"likes" gorm:"default:0"`
	Tags        pq.StringArray `json:"tags" gorm:"type:text[]"`
	Description string         `json:"description" gorm:"not null"`
	Comments    []Comment      `json:"comments,omitempty"`
}
