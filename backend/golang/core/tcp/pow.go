package tcp

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"strings"
)

// PoWChallenge describes a proof-of-work challenge sent to the client.
type PoWChallenge struct {
	Prefix     string
	Difficulty int32
}

// PoWSolution contains the client-provided nonce for a challenge.
type PoWSolution struct {
	Nonce string
}

// GeneratePoWChallenge creates a new challenge with the requested difficulty.
func GeneratePoWChallenge(difficulty int32) (*PoWChallenge, error) {
	if difficulty < 1 {
		difficulty = defaultInitialDifficulty
	}

	prefix := make([]byte, 16)
	if _, err := rand.Read(prefix); err != nil {
		return nil, fmt.Errorf("pow: generate prefix: %w", err)
	}

	return &PoWChallenge{
		Prefix:     hex.EncodeToString(prefix),
		Difficulty: difficulty,
	}, nil
}

// WritePoWChallenge sends the challenge to the client.
func WritePoWChallenge(conn net.Conn, challenge *PoWChallenge) error {
	if challenge == nil {
		return fmt.Errorf("pow: challenge is nil")
	}

	line := fmt.Sprintf("POW prefix=%s difficulty=%d\n", challenge.Prefix, challenge.Difficulty)
	_, err := io.WriteString(conn, line)
	return err
}

// ReadPoWSolution reads the client solution from the connection.
func ReadPoWSolution(conn net.Conn) (*PoWSolution, error) {
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read nonce: %w", err)
	}

	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "SOLUTION nonce=") {
		return nil, fmt.Errorf("invalid solution format")
	}

	return &PoWSolution{
		Nonce: strings.TrimPrefix(line, "SOLUTION nonce="),
	}, nil
}

// ValidatePoWSolution checks whether the nonce satisfies the challenge difficulty.
func ValidatePoWSolution(challenge *PoWChallenge, solution *PoWSolution) bool {
	if challenge == nil || solution == nil || solution.Nonce == "" {
		return false
	}

	hash := sha256.Sum256([]byte(challenge.Prefix + solution.Nonce))
	hashHex := hex.EncodeToString(hash[:])

	required := int(challenge.Difficulty)
	if required > len(hashHex) {
		required = len(hashHex)
	}

	return strings.HasPrefix(hashHex, strings.Repeat("0", required))
}
