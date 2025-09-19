package util

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/minio/minio-go"
)

func MinioReadFromObjectasJson(client *minio.Client, bucket string, objectPath string, unmarshalObject any) (any, error) {
	object, err := client.GetObject(bucket, objectPath, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()
	// read text from stream object
	objectStr, err := io.ReadAll(object)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(objectStr, unmarshalObject)
	if err != nil {
		return nil, err
	}
	return unmarshalObject, nil
}

func MinioReadFromObjectasStr(client *minio.Client, bucket string, objectPath string) (string, error) {
	object, err := client.GetObject(bucket, objectPath, minio.GetObjectOptions{})
	if err != nil {
		return "", err
	}
	defer object.Close()
	// read text from stream object
	objectStr, err := io.ReadAll(object)
	if err != nil {
		return "", err
	}
	return string(objectStr), nil
}

func MinioWriteAsFile(client *minio.Client, bucket string, objectPath string, content string) error {
	objectBytes := []byte(content)
	_, err := client.PutObject(bucket, objectPath, io.NopCloser(bytes.NewReader(objectBytes)), int64(len(objectBytes)), minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return err
	}
	return nil
}

func MinioWriteObjectAsJson(client *minio.Client, bucket string, objectPath string, object any) error {
	objectBytes, err := json.Marshal(object)
	if err != nil {
		return err
	}
	_, err = client.PutObject(bucket, objectPath, io.NopCloser(bytes.NewReader(objectBytes)), int64(len(objectBytes)), minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return err
	}
	return nil
}
