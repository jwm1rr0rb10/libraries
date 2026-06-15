// Package network provides high-speed UUID generation for network operations.
package network

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"fmt"
	mathrand "math/rand/v2"
	"time"
)

// UUID represents a 128-bit UUID optimized for network performance.
type UUID [16]byte

var fastRand *mathrand.ChaCha8

func init() {
	var seed [32]byte
	if _, err := cryptorand.Read(seed[:]); err != nil {
		panic(fmt.Sprintf("failed to initialize seed: %v", err))
	}

	binary.LittleEndian.PutUint64(seed[24:], uint64(time.Now().UnixNano()))
	fastRand = mathrand.NewChaCha8(seed)
}

// NewV4 generates a high-speed UUIDv4.
func NewV4() UUID {
	var u UUID
	binary.LittleEndian.PutUint64(u[0:8], fastRand.Uint64())
	binary.LittleEndian.PutUint64(u[8:16], fastRand.Uint64())
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

// NewV7 generates a time-ordered UUIDv7 with millisecond precision.
func NewV7() UUID {
	var u UUID
	now := time.Now().UnixMilli()

	binary.BigEndian.PutUint64(u[0:8], uint64(now)<<16)

	rnd := fastRand.Uint64()
	u[6] = 0x70 | byte(rnd&0x0f)
	u[7] = byte(rnd >> 8)
	u[8] = 0x80 | byte((rnd>>16)&0x3f)

	var tail [8]byte
	binary.LittleEndian.PutUint64(tail[:], fastRand.Uint64())
	copy(u[9:], tail[:7])

	return u
}
