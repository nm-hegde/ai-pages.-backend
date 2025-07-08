package storage

import (
	"log"
	"os"

	storage_go "github.com/supabase-community/storage-go"
)

var Client *storage_go.Client
var BucketName string

func Connect() {
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_KEY")
	BucketName = os.Getenv("SUPABASE_BUCKET_NAME")

	if supabaseURL == "" || supabaseKey == "" || BucketName == "" {
		log.Fatal("Supabase environment variables are not set")
	}

	storageClient := storage_go.NewClient(supabaseURL+"/storage/v1", supabaseKey, nil)
	Client = storageClient

	log.Println("Supabase Storage connected successfully")
}
