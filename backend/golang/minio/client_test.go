package minio

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

type mockHealthChecker struct {
	name   string
	status bool
	calls  int
}

func (m *mockHealthChecker) SetStatus(name string, status bool) {
	m.name = name
	m.status = status
	m.calls++
}

func TestNewClientValidation(t *testing.T) {
	_, err := NewClient(context.Background(), nil)
	if !errors.Is(err, ErrNilConfig) {
		t.Fatalf("expected ErrNilConfig, got %v", err)
	}

	_, err = NewClient(context.Background(), NewConfig("", "key", "secret"))
	if !errors.Is(err, ErrEmptyEndpoint) {
		t.Fatalf("expected ErrEmptyEndpoint, got %v", err)
	}
}

func TestUploadRequiresBucketName(t *testing.T) {
	client := &Client{}
	_, _, err := client.Upload(context.Background(), UploadObject{
		Name:   "file.txt",
		Reader: strings.NewReader("data"),
	}, "")
	if !errors.Is(err, ErrUploadNoBucketName) {
		t.Fatalf("expected ErrUploadNoBucketName, got %v", err)
	}
}

func TestNewUploadObject(t *testing.T) {
	obj := NewUploadObject("a.txt", 4, map[string]string{"k": "v"}, OctetContentType, bytes.NewReader([]byte("test")))
	if obj.Name != "a.txt" || obj.Size != 4 || obj.ContentType != OctetContentType {
		t.Fatalf("unexpected object: %+v", obj)
	}
}

func integrationConfig(t *testing.T, opts ...Options) *Config {
	t.Helper()

	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		endpoint = "127.0.0.1:9000"
	}

	accessKey := os.Getenv("MINIO_ACCESS_KEY")
	if accessKey == "" {
		accessKey = "minio"
	}

	secretKey := os.Getenv("MINIO_SECRET_KEY")
	if secretKey == "" {
		secretKey = "minio123"
	}

	allOpts := append([]Options{WithIntervalCheck(20 * time.Millisecond)}, opts...)
	return NewConfig(endpoint, accessKey, secretKey, allOpts...)
}

func skipIfMinioUnavailable(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		return
	}
	msg := err.Error()
	if strings.Contains(msg, "offline") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host") {
		t.Skipf("minio not available: %v", err)
	}
}

func TestIntegrationClientLifecycle(t *testing.T) {
	checker := &mockHealthChecker{}
	cfg := integrationConfig(t, WithHealthChecker("storage", checker))

	connectCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	client, err := NewClient(connectCtx, cfg)
	cancel()
	if err != nil {
		t.Skipf("minio not available: %v", err)
	}
	defer client.Close()

	time.Sleep(60 * time.Millisecond)
	if checker.calls == 0 {
		t.Fatal("expected health checker updates while client is alive")
	}
}

func TestIntegrationBucketAndObject(t *testing.T) {
	cfg := integrationConfig(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := NewClient(ctx, cfg)
	if err != nil {
		t.Skipf("minio not available: %v", err)
	}
	defer client.Close()

	bucket := "test-bucket-" + strings.ReplaceAll(time.Now().Format("150405.000"), ".", "")
	if err := client.CreateBucket(ctx, bucket, MakeBucketOptions{}); err != nil {
		skipIfMinioUnavailable(t, err)
		t.Fatal(err)
	}
	defer client.RemoveBucket(ctx, bucket)

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil || !exists {
		t.Fatalf("bucket exists = %v, err = %v", exists, err)
	}

	key := FileNameWithPrefix("hello.txt")
	body := []byte("hello minio")
	_, _, err = client.Upload(ctx, UploadObject{
		Name:        key,
		Size:        int64(len(body)),
		ContentType: OctetContentType,
		Reader:      bytes.NewReader(body),
	}, bucket)
	if err != nil {
		t.Fatal(err)
	}

	obj, info, err := client.Object(ctx, bucket, key, GetObjectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer obj.Close()

	if info.Key != key {
		t.Fatalf("object key = %q, want %q", info.Key, key)
	}

	objects, err := client.ListBucket(ctx, bucket, ListObjectsOptions{Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(objects) != 1 || objects[0].Key != key {
		t.Fatalf("unexpected listed objects: %+v", objects)
	}

	if err := client.Delete(ctx, bucket, key, RemoveObjectOptions{}); err != nil {
		t.Fatal(err)
	}
}
