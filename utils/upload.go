package utils

import (
	"bookstore/storage"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	storage_go "github.com/supabase-community/storage-go"
)

func UploadFileToSupabase(fileHeader *multipart.FileHeader) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file from request: %w", err)
	}
	defer file.Close()
	contentType := fileHeader.Header.Get("Content-Type")

	uniqueFileName := uuid.New().String() + filepath.Ext(fileHeader.Filename)
	res, err := storage.Client.UploadFile(
		storage.BucketName,
		uniqueFileName,
		file,
		storage_go.FileOptions{
			ContentType: &contentType,
		},
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Supabase: %w", err)
	}
	publicURL := fmt.Sprintf(
		"%s/storage/v1/object/public/%s",
		os.Getenv("SUPABASE_URL"),
		res.Key,
	)

	return publicURL, nil
}
