package modules

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/joho/godotenv"
)

func UploadCloudinary(img string) (string, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Initialize Cloudinary with credentials from the environment variable CLOUDINARY_URL
	cld, err := cloudinary.New()
	if err != nil {
		log.Fatalf("Failed to initialize Cloudinary: %v", err)
	}

	// Create a context
	ctx := context.Background()

	// Upload the image (fixed potential typo from "assests" to "assets")
	resp, err := cld.Upload.Upload(ctx, img, uploader.UploadParams{})
	if err != nil {
		log.Fatalf("Error uploading image: %v", err)
	}

	// Access the SecureURL directly from the UploadResult struct
	imageURL := resp.SecureURL

	// Log the URL
	fmt.Println("Upload URL:")
	fmt.Println(imageURL)

	return imageURL, nil
}
