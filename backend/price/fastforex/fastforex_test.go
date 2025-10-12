package fastforex

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"trade/app/pkg/price"
)

func TestFastForex(t *testing.T) {
	key := os.Getenv("FASTFOREX_API_KEY")
	if key == "" {
		t.Skipf("FASTFOREX_API_KEY not set")
	}

	client := NewClient(
		nil,
		3*time.Second,
		"https://api.fastforex.io/",
		key,
	)

	pair := "uzs/doge"

	prc, err := client.GetPrice(context.Background(), pair)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fmt.Println("GetPrice", prc.String())

	if prc.IsZero() {
		t.Fatalf("zero price")
	}

	if prc.IsNegative() {
		t.Fatalf("negative price")
	}

	data := make(chan price.Price)

	go func() {
		runErr := client.Run(context.Background(), data, pair)
		if runErr != nil {

		}
	}()

	select {
	case val := <-data:
		if val.Name != pair {
			t.Fatalf("unexpected pair: %v", val.Name)
		}
	case <-time.After(4 * time.Second):
		t.Fatalf("timeout")
		break
	}

	client.RemovePair(pair)

	newPair := "uzs/btc"
	client.AddPair(newPair)

	select {
	case val := <-data:
		if val.Name != newPair {
			t.Fatalf("unexpected pair: %v", val.Name)
		}
	case <-time.After(4 * time.Second):
		t.Fatalf("timeout")
		break
	}
}
