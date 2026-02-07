package coingate

import (
	"context"
	"fmt"
	"testing"
	"time"

	"trade/app/pkg/price"
)

func TestCoingate(t *testing.T) {
	client := NewClient(nil, 1*time.Second, "https://api.coingate.com/v2/")

	pair := "aud/btc"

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
		fmt.Println("data", val)
		break
	case <-time.After(3 * time.Second):
		t.Fatalf("timeout")
	}
}
