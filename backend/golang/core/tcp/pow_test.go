package tcp

import (
	"bufio"
	"net"
	"strings"
	"testing"
)

func TestValidatePoWSolution(t *testing.T) {
	challenge, err := GeneratePoWChallenge(1)
	if err != nil {
		t.Fatalf("generate challenge: %v", err)
	}

	for nonce := 0; nonce < 100000; nonce++ {
		solution := &PoWSolution{Nonce: strings.Repeat("a", nonce)}
		if ValidatePoWSolution(challenge, solution) {
			return
		}
	}

	t.Fatal("expected to find a valid nonce")
}

func TestPoWChallengeRoundTrip(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	challenge, err := GeneratePoWChallenge(1)
	if err != nil {
		t.Fatalf("generate challenge: %v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)

		if err := WritePoWChallenge(server, challenge); err != nil {
			t.Errorf("write challenge: %v", err)
			return
		}

		solution, err := ReadPoWSolution(server)
		if err != nil {
			t.Errorf("read solution: %v", err)
			return
		}

		if !ValidatePoWSolution(challenge, solution) {
			t.Errorf("invalid solution for nonce %q", solution.Nonce)
		}
	}()

	reader := bufio.NewReader(client)
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read challenge: %v", err)
	}
	if !strings.HasPrefix(line, "POW prefix=") {
		t.Fatalf("unexpected challenge line: %q", line)
	}

	prefix := strings.TrimPrefix(strings.Split(strings.TrimSpace(line), " ")[1], "prefix=")
	for nonce := 0; nonce < 100000; nonce++ {
		candidate := &PoWSolution{Nonce: strings.Repeat("b", nonce)}
		challenge.Prefix = prefix
		if ValidatePoWSolution(challenge, candidate) {
			_, err = client.Write([]byte("SOLUTION nonce=" + candidate.Nonce + "\n"))
			if err != nil {
				t.Fatalf("write solution: %v", err)
			}
			break
		}
	}

	<-done
}
