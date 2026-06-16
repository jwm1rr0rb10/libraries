package minio

import (
	"fmt"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	minioSDK "github.com/minio/minio-go/v7"
)

var (
	ErrNilConfig               = errors.New("minio config is nil")
	ErrEmptyEndpoint           = errors.New("minio endpoint is empty")
	ErrBucketDoesNotExist      = errors.New("bucket does not exist")
	ErrUploadNoBucketName      = errors.New("bucket name is required")
	ErrBucketAlreadyOwnedByYou = errors.New("bucket already owned by you")
	ErrRemoveBucketNotEmpty    = errors.New("bucket not empty")
	ErrObjectDoesNotExist      = errors.New("object does not exist")
)

// mapError converts MinIO SDK errors into typed library errors when possible.
func mapError(err error) error {
	if err == nil {
		return nil
	}

	responseErr := minioSDK.ToErrorResponse(err)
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
