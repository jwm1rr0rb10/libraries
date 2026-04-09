package minio

import (
	"bytes"
	"context"
	"io"
	"strconv"
	"testing"

	"git.adapticode.com/libraries/golang/core/rnd"
	"github.com/stretchr/testify/assert"
)

var minioConfig = NewConfig("localhost:9000", "minio", "minio123")

// minioClient is a helper that creates a client for tests.
// It uses the default test configuration matching docker-compose.yml.
func minioClient() (*Client, error) {
	return NewClient(context.Background(), minioConfig)
}

func TestClient_NotExistObject(t *testing.T) {
	ctx := context.Background()

	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	key := rnd.RandomString(10)
	bucket := rnd.RandomString(10)

	o, stat, err := client.Object(ctx, bucket, key, GetObjectOptions{})
	assert.ErrorIs(t, err, ErrBucketDoesNotExist)
	assert.Nil(t, o)
	assert.Empty(t, stat.Key)
	assert.Zero(t, stat.Size)
}

func TestClient_UploadAndGet(t *testing.T) {
	ctx := context.Background()

	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	fileName := rnd.RandomString(20)
	bucketName := "bucket-" + strconv.Itoa(rnd.RandInt(0, 1000))

	fileContent := []byte(rnd.RandomString(10003))
	reader := io.NopCloser(bytes.NewReader(fileContent))
	t.Cleanup(func() { _ = reader.Close() })

	object := NewUploadObject(
		fileName,
		int64(len(fileContent)),
		nil,
		OctetContentType,
		reader,
	)

	err = client.CreateBucket(ctx, bucketName, MakeBucketOptions{})
	assert.NoError(t, err)

	key, bucket, err := client.Upload(ctx, *object, bucketName)
	assert.NoError(t, err)
	assert.NotEmpty(t, key)
	assert.Equal(t, bucketName, bucket)

	res, err := client.ListBucket(ctx, bucketName, ListObjectsOptions{})
	assert.NoError(t, err)
	assert.Len(t, res, 1)

	o, stat, err := client.Object(ctx, bucket, object.Name, GetObjectOptions{})
	assert.NoError(t, err)
	assert.NotNil(t, o)
	assert.NotNil(t, stat)
	assert.Equal(t, key, stat.Key)

	err = client.Delete(ctx, bucket, key, RemoveObjectOptions{})
	assert.NoError(t, err)

	err = client.RemoveBucket(ctx, bucket)
	assert.NoError(t, err)
}

func TestClient_UploadExistBucket(t *testing.T) {
	ctx := context.Background()

	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	fileName := rnd.RandomString(10)
	bucketName := "bucket-" + strconv.Itoa(rnd.RandInt(0, 1000))

	fileContent := []byte(rnd.RandomString(1023))
	reader := io.NopCloser(bytes.NewReader(fileContent))
	t.Cleanup(func() { _ = reader.Close() })

	object := NewUploadObject(
		fileName,
		int64(len(fileContent)),
		nil,
		OctetContentType,
		reader,
	)

	err = client.CreateBucket(ctx, bucketName, MakeBucketOptions{})
	assert.NoError(t, err)

	key, bucket, err := client.Upload(ctx, *object, bucketName)
	assert.NoError(t, err)
	assert.NotEmpty(t, key)
	assert.Equal(t, bucketName, bucket)

	err = client.RemoveBucket(ctx, bucket)
	assert.ErrorIs(t, err, ErrRemoveBucketNotEmpty)

	err = client.Delete(ctx, bucket, key, RemoveObjectOptions{})
	assert.NoError(t, err)

	err = client.RemoveBucket(ctx, bucket)
	assert.NoError(t, err)
}

func TestClient_UploadBucketDoesNotExist(t *testing.T) {
	ctx := context.Background()

	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	fileName := rnd.RandomString(10)
	bucketName := "bucket-" + strconv.Itoa(rnd.RandInt(0, 1000))

	fileContent := []byte(rnd.RandomString(10124))
	reader := io.NopCloser(bytes.NewReader(fileContent))
	t.Cleanup(func() { _ = reader.Close() })

	object := NewUploadObject(
		fileName,
		int64(len(fileContent)),
		nil,
		OctetContentType,
		reader,
	)

	key, bucket, err := client.Upload(ctx, *object, bucketName)
	assert.ErrorIs(t, err, ErrBucketDoesNotExist)
	assert.Empty(t, key)
	assert.Empty(t, bucket)
}

func TestClient_DeleteBucket_NotExist(t *testing.T) {
	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	ctx := context.Background()
	bucketName := "test-bucket"

	err = client.RemoveBucket(ctx, bucketName)
	assert.ErrorIs(t, err, ErrBucketDoesNotExist)
}

func TestClient_DeleteObject_NotExist(t *testing.T) {
	client, err := minioClient()
	if err != nil {
		t.Fatalf("Error creating Minio client: %v", err)
	}

	ctx := context.Background()
	bucketName := "test-bucket"
	fileName := "nonexistent-file"

	err = client.Delete(ctx, bucketName, fileName, RemoveObjectOptions{})
	assert.ErrorIs(t, err, ErrBucketDoesNotExist)
}
