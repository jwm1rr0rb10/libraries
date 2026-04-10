package minio

import (
	"errors"

	"github.com/minio/minio-go/v7"
)

// Type aliases for the underlying minio-go types.
// This keeps the public API clean and consistent without exposing the vendor package directly.
type (
	Object              = minio.Object
	ObjectInfo          = minio.ObjectInfo
	GetObjectOptions    = minio.GetObjectOptions
	ListObjectsOptions  = minio.ListObjectsOptions
	RemoveObjectOptions = minio.RemoveObjectOptions
	MakeBucketOptions   = minio.MakeBucketOptions
)

// Common error variables returned by this library.
// These errors are wrapped with additional context when possible so that errors.Is() still works.
var (
	ErrBucketDoesNotExist      = errors.New("bucket does not exist")
	ErrUploadNoBucketName      = errors.New("bucket name must be specified or specify auto create bucket option")
	ErrBucketAlreadyOwnedByYou = errors.New("bucket already owned by you")
	ErrRemoveBucketNotEmpty    = errors.New("bucket not empty")
	ErrObjectDoesNotExist      = errors.New("object does not exist")
)
