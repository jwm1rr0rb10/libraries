package uuid_test

import (
	"testing"

	"github.com/jwm1rr0rb10/libraries/backend/golang/core/uuid/db"
	"github.com/jwm1rr0rb10/libraries/backend/golang/core/uuid/network"
)

func TestDBUUIDCompliance(t *testing.T) {
	v4, err := db.NewV4()
	if err != nil {
		t.Fatalf("DB UUIDv4 failed: %v", err)
	}
	if v4[6]&0xf0 != 0x40 {
		t.Fatal("DB UUIDv4 version mismatch")
	}

	v7, err := db.NewV7()
	if err != nil {
		t.Fatalf("DB UUIDv7 failed: %v", err)
	}
	if v7[6]&0xf0 != 0x70 {
		t.Fatal("DB UUIDv7 version mismatch")
	}
}

func TestNetworkUUIDCompliance(t *testing.T) {
	v4 := network.NewV4()
	if v4[6]&0xf0 != 0x40 {
		t.Fatal("Network UUIDv4 version mismatch")
	}

	v7 := network.NewV7()
	if v7[6]&0xf0 != 0x70 {
		t.Fatal("Network UUIDv7 version mismatch")
	}
}

func BenchmarkDBv4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = db.NewV4()
	}
}

func BenchmarkDBv7(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = db.NewV7()
	}
}

func BenchmarkNetworkv4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		network.NewV4()
	}
}

func BenchmarkNetworkv7(b *testing.B) {
	for i := 0; i < b.N; i++ {
		network.NewV7()
	}
}
