package minio

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestFileNameWithPrefix(t *testing.T) {
	name := "report.pdf"
	got := FileNameWithPrefix(name)

	hash := sha256.Sum256([]byte(name))
	encoded := hex.EncodeToString(hash[:])
	wantPrefix := encoded[0:2] + "/" + encoded[2:4] + "/" + encoded[4:6] + "/"

	if !strings.HasPrefix(got, wantPrefix) {
		t.Fatalf("prefix = %q, want prefix %q", got, wantPrefix)
	}
	if !strings.HasSuffix(got, name) {
		t.Fatalf("path = %q, want suffix %q", got, name)
	}
}
