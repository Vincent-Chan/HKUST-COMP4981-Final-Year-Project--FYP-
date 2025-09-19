package minio

import (
	_ "embed"
	"strings"

	"github.com/minio/minio-go"
)

//go:embed bucket_list.txt
var buckets string

func Migrate(client *minio.Client) error {
	bucketNames := extractBucketNames(buckets)

	for _, bucketName := range bucketNames {
		// Create the bucket if it doesn't already exist
		exists, err := client.BucketExists(bucketName)
		if err != nil {
			return err
		}
		if !exists {
			err = client.MakeBucket(bucketName, "")
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func extractBucketNames(buckets string) []string {
	// Split the buckets string by newline characters and filter out any empty strings
	lines := strings.Split(buckets, "\n")
	var bucketNames []string
	for _, line := range lines {
		if line != "" {
			bucketNames = append(bucketNames, line)
		}
	}
	return bucketNames
}
