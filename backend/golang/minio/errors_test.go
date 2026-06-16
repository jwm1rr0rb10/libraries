package minio

import (
	"errors"
	"fmt"
	"testing"

	minioSDK "github.com/minio/minio-go/v7"
)

func TestMapErrorNilSafe(t *testing.T) {
	if mapError(nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestMapErrorKnownCodes(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{code: "NoSuchBucket", want: ErrBucketDoesNotExist},
		{code: "BucketNotEmpty", want: ErrRemoveBucketNotEmpty},
		{code: "BucketAlreadyOwnedByYou", want: ErrBucketAlreadyOwnedByYou},
		{code: "NoSuchKey", want: ErrObjectDoesNotExist},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			root := minioSDK.ErrorResponse{Code: tt.code, Message: "details"}
			err := mapError(root)
			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
		})
	}
}

func TestMapErrorUnknown(t *testing.T) {
	root := fmt.Errorf("network down")
	if mapError(root) != root {
		t.Fatal("expected original error")
	}
}
