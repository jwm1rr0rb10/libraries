package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	minioClient *minio.Client
}

// NewClient creates a fully initialized MinIO client and starts background health monitoring.
func NewClient(ctx context.Context, cfg *Config) (*Client, error) {
	minioClient, err := minio.New(cfg.endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.accessKeyID, cfg.secretAccessKey, ""),
		Secure: cfg.secure,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	client := &Client{
		minioClient: minioClient,
	}

	// Start health check goroutine
	if err := checkMinioAvailability(ctx, client, cfg); err != nil {
		return nil, err
	}

	return client, nil
}

// realError converts MinIO SDK errors into our typed library errors when possible.
// It wraps the original error so that errors.Is() and errors.As() continue to work.
func realError(err error) error {
	if err == nil {
		return nil
	}

	responseErr := minio.ToErrorResponse(err)
	switch responseErr.Code {
	case "BucketNotEmpty":
		return fmt.Errorf("%w: %s", ErrRemoveBucketNotEmpty, responseErr.Message)
	case "NoSuchBucket":
		return fmt.Errorf("%w: %s", ErrBucketDoesNotExist, responseErr.Message)
	case "BucketAlreadyOwnedByYou":
		return fmt.Errorf("%w: %s", ErrBucketAlreadyOwnedByYou, responseErr.Message)
	case "NoSuchKey":
		return fmt.Errorf("%w: %s", ErrObjectDoesNotExist, responseErr.Message)
	}

	return err
}
