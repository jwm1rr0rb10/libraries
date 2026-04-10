package minio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/minio/minio-go/v7"
)

// Upload uploads an object to MinIO.
// The bucketName parameter is required and must refer to an existing bucket.
// Returns the object key and bucket name on success.
func (c *Client) Upload(
	ctx context.Context,
	object UploadObject,
	bucketName string,
) (string, string, error) {
	if bucketName == "" {
		return "", "", ErrUploadNoBucketName
	}

	info, err := c.minioClient.PutObject(ctx, bucketName, object.Name, object.Reader, object.Size,
		minio.PutObjectOptions{
			UserMetadata: object.Meta,
			ContentType:  object.ContentType.String(),
		})
	if err != nil {
		return "", "", realError(err)
	}

	return info.Key, info.Bucket, nil
}

// Object retrieves an object from MinIO and returns both the reader and its metadata.
// The returned *Object must be closed by the caller to prevent resource leaks.
func (c *Client) Object(
	ctx context.Context,
	bucketName, fileName string,
	opts GetObjectOptions,
) (*Object, ObjectInfo, error) {
	obj, err := c.minioClient.GetObject(ctx, bucketName, fileName, opts)
	if err != nil {
		return nil, ObjectInfo{}, realError(err)
	}

	stat, err := obj.Stat()
	if err != nil {
		// Always close the object on error to avoid leaking connections
		_ = obj.Close()
		return nil, ObjectInfo{}, realError(err)
	}

	return obj, stat, nil
}

// Delete removes an object from the specified bucket.
func (c *Client) Delete(ctx context.Context, bucketName, fileName string, opts RemoveObjectOptions) error {
	err := c.minioClient.RemoveObject(ctx, bucketName, fileName, opts)
	if err != nil {
		return realError(err)
	}

	return nil
}

// fileNameWithPrefix generates a sharded path prefix based on the SHA-256 hash of the filename.
// This helps distribute objects evenly across MinIO storage and avoids hotspots in large buckets.
// It is provided as a public helper for callers who want to implement custom object naming.
func fileNameWithPrefix(fileName string) string {
	hashRaw := sha256.Sum256([]byte(fileName))
	hash := hex.EncodeToString(hashRaw[:])
	return hash[0:2] + "/" + hash[2:4] + "/" + hash[4:6] + "/" + fileName
}
