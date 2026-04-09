package minio

import (
	"fmt"
	"io"
)

// ContentType represents the MIME type of an uploaded object.
// Predefined constants are provided for common use cases.
type ContentType string

// String returns the string representation of the content type.
func (c ContentType) String() string {
	return string(c)
}

const (
	OctetContentType     ContentType = "application/octet-stream"
	ImagePNGContentType  ContentType = "image/png"
	ImageWebPContentType ContentType = "image/webp"
)

// UploadObject holds all information needed to upload a single object to MinIO.
type UploadObject struct {
	Name        string
	Size        int64
	Meta        map[string]string
	ContentType ContentType
	Reader      io.Reader
}

// NewUploadObject is a convenient constructor for UploadObject.
func NewUploadObject(
	name string,
	size int64,
	meta map[string]string,
	contentType ContentType,
	reader io.Reader,
) *UploadObject {
	return &UploadObject{
		Name:        name,
		Size:        size,
		Meta:        meta,
		ContentType: contentType,
		Reader:      reader,
	}
}

// String returns a human-readable summary of the upload object (useful for logging).
func (o UploadObject) String() string {
	return fmt.Sprintf("Name: %s, Size: %d, ContentType: %s", o.Name, o.Size, o.ContentType)
}
