package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	minioClient  *minio.Client
	healthCancel context.CancelFunc
	healthStop   func()
}

// NewClient creates a fully initialized MinIO client and starts background health monitoring.
func NewClient(ctx context.Context, cfg *Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}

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

	if err := client.startHealthCheck(ctx, cfg); err != nil {
		_ = client.Close()
		return nil, err
	}

	return client, nil
}

// Close stops background health monitoring.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	if c.healthCancel != nil {
		c.healthCancel()
		c.healthCancel = nil
	}
	if c.healthStop != nil {
		c.healthStop()
		c.healthStop = nil
	}
	return nil
}
