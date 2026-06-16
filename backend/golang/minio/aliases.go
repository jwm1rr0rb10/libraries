package minio

import "github.com/minio/minio-go/v7"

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
