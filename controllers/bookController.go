package controllers

import (
	"bookstore/constants"
	"bookstore/database"
	"bookstore/models"
	"bookstore/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// controllers/books.go
func UploadBook(c *gin.Context) {
	description := c.PostForm("description")
	tags := c.PostFormArray("tags")
	for i, tag := range tags {
		tags[i] = strings.TrimSpace(tag)
	}
	cleanedTags := []string{}
	for _, tag := range tags {
		if tag != "" {
			cleanedTags = append(cleanedTags, tag)
		}
	}
	title := c.PostForm("title")
	author := c.PostForm("author")
	coverFileHeader, err := c.FormFile("coverImageFile")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cover image file is required"})
		return
	}
	coverImageURL, err := utils.UploadFileToSupabase(coverFileHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload cover image: " + err.Error()})
		return
	}

	pdfFileHeader, err := c.FormFile("pdfFile")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PDF file is required"})
		return
	}
	pdfURL, err := utils.UploadFileToSupabase(pdfFileHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload PDF file: " + err.Error()})
		return
	}

	book := models.Book{
		Title:       title,
		Author:      author,
		CoverImage:  coverImageURL,
		PDFURL:      pdfURL,
		Tags:        cleanedTags,
		Description: description,
	}

	if err := database.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save book"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Book uploaded successfully", "book_id": book.ID})
}
func GetBooks(c *gin.Context) {
	var books []models.Book
	database.DB.Find(&books)

	var responseBooks []map[string]interface{}
	for _, book := range books {
		responseBooks = append(responseBooks, map[string]interface{}{
			"id":          book.ID,
			"title":       book.Title,
			"author":      book.Author,
			"likes":       book.Likes,
			"tags":        book.Tags,
			"description": book.Description,
		})
	}

	c.JSON(http.StatusOK, responseBooks)
}

func LikeBook(c *gin.Context) {
	email, exists := c.Get(string(constants.ContextUserEmailKey))
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var user models.User
	if err := database.DB.Preload("LikedBooks").Where("email = ?", email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authenticated user not found in database"})
		return
	}

	bookID := c.Param("id")
	var book models.Book
	if err := database.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	for _, likedBook := range user.LikedBooks {
		if likedBook.ID == book.ID {
			c.JSON(http.StatusConflict, gin.H{"error": "You have already liked this book"})
			return
		}
	}

	err := database.DB.Model(&user).Association("LikedBooks").Append(&book)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not like the book"})
		return
	}

	database.DB.Model(&book).Update("likes", gorm.Expr("likes + 1"))

	c.JSON(http.StatusOK, gin.H{"message": "Book liked successfully"})
}
func UnlikeBook(c *gin.Context) {
	email, exists := c.Get(string(constants.ContextUserEmailKey))
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authenticated user not found in database"})
		return
	}

	bookID := c.Param("id")
	var book models.Book
	if err := database.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	err := database.DB.Model(&user).Association("LikedBooks").Delete(&book)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not unlike the book"})
		return
	}

	database.DB.Model(&book).Where("likes > 0").Update("likes", gorm.Expr("likes - 1"))

	c.JSON(http.StatusOK, gin.H{"message": "Book unliked successfully"})
}

func GetBookCover(c *gin.Context) {
	bookID := c.Param("id")
	var book models.Book

	if err := database.DB.Select("cover_image").First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	if book.CoverImage == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cover image not found for this book"})
		return
	}

	c.Redirect(http.StatusFound, book.CoverImage)
}

func GetBookPDF(c *gin.Context) {
	bookID := c.Param("id")
	var book models.Book

	if err := database.DB.Select("pdf_url").First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	if book.PDFURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "PDF not found for this book"})
		return
	}

	c.Redirect(http.StatusFound, book.PDFURL)
}

func GetFeaturedBooks(c *gin.Context) {
	var books []models.Book
	database.DB.Order("likes desc").Limit(3).Find(&books)

	var responseBooks []map[string]interface{}
	for _, book := range books {
		responseBooks = append(responseBooks, map[string]interface{}{
			"id":          book.ID,
			"title":       book.Title,
			"author":      book.Author,
			"likes":       book.Likes,
			"tags":        book.Tags,
			"description": book.Description,
		})
	}

	c.JSON(http.StatusOK, responseBooks)
}
func GetBookContent(c *gin.Context) {
	type CommentResponse struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
		Text     string `json:"text"`
	}
	bookID := c.Param("id")
	var book models.Book
	var comments []models.Comment

	if err := database.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	if err := database.DB.Where("book_id = ?", book.ID).Find(&comments).Error; err != nil {
		comments = []models.Comment{}
	}
	responseComments := make([]CommentResponse, 0, len(comments))
	for _, comment := range comments {
		responseComments = append(responseComments, CommentResponse{
			ID:       comment.ID,
			Username: comment.Username,
			Text:     comment.Content,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"title":    book.Title,
		"author":   book.Author,
		"likes":    book.Likes,
		"comments": responseComments,
	})
}
