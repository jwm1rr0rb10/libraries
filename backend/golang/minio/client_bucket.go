package minio

import (
	"context"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	"github.com/minio/minio-go/v7"
)

// ListBucket returns a list of all objects in the given bucket.
// If any object fails to be listed, the function still returns the successfully listed objects
// together with a joined error describing the failures.
func (c *Client) ListBucket(
	ctx context.Context,
	bucketName string,
	opts ListObjectsOptions,
) (res []ObjectInfo, err error) {
	exists, err := c.BucketExists(ctx, bucketName)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, ErrBucketDoesNotExist
	}

	for lobj := range c.minioClient.ListObjects(ctx, bucketName, opts) {
		if lobj.Err != nil {
			err = errors.Join(err, lobj.Err)
			continue
		}

		res = append(res, lobj)
	}

	return res, err
}

// CreateBucket creates a new bucket in MinIO with the provided options.
func (c *Client) CreateBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error {
	err := c.minioClient.MakeBucket(ctx, bucketName, opts)
	if err != nil {
		return mapError(err)
	}

	return nil
}

// RemoveBucket deletes an empty bucket from MinIO.
// The bucket must be empty, otherwise ErrRemoveBucketNotEmpty is returned.
func (c *Client) RemoveBucket(ctx context.Context, bucketName string) error {
	err := c.minioClient.RemoveBucket(ctx, bucketName)
	if err != nil {
		return mapError(err)
	}

	return nil
}

// BucketExists checks whether a bucket exists in MinIO.
// Returns (true, nil) if the bucket exists, (false, nil) if it does not, or an error.
func (c *Client) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	exists, err := c.minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return false, mapError(err)
	}

	if !exists {
		return false, nil
	}

	return true, nil
}
