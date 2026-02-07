package binance

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"trade/app/pkg/errors"
	"trade/app/pkg/price"
)

func TestClient_GetPrice(t *testing.T) {
	ctx := context.Background()

	c := NewClient(
		1,
		1*time.Second,
		http.DefaultClient,
		"https://api.binance.com/api/v3/ticker/price",
		"https://api.binance.com/api/v3/ticker/price?symbol=",
	)

	p, err := c.GetPrice(ctx, "trxbnb")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println(p.String())
}

func TestClient_Run(t *testing.T) {
	ctx := context.Background()

	c := NewClient(
		1,
		1*time.Second,
		http.DefaultClient,
		"https://api.binance.com/api/v3/ticker/price",
		"https://api.binance.com/api/v3/ticker/price?symbol=",
	)

	data := make(chan price.Price)

	go func() {
		err := c.Run(ctx, data, "btc")
		if err != nil {
			t.Log(err)
		}
	}()

	var gotData bool

	timer := time.NewTimer(5 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-timer.C:
		}

		break
	}

	if !gotData {
		t.Fatal("no data in 5 seconds")
	}
}

func TestClient_Reconnect(t *testing.T) {
	ctx := context.Background()

	reconnectDelay := 5 * time.Second

	c := NewClient(
		10,
		reconnectDelay,
		http.DefaultClient,
		"https://api.binance.com/api/v3/ticker/price",
		"https://api.binance.com/api/v3/ticker/price?symbol=",
	)

	data := make(chan price.Price)

	go func() {
		err := c.Run(ctx, data, "btc")
		if err != nil {
			t.Log(err)
		}
	}()

	var gotData bool

	firstTimer := time.NewTimer(5 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-firstTimer.C:
		}

		firstTimer.Stop()

		break
	}

	if !gotData {
		t.Fatal("no data in 5 seconds")
	}

	c.errSignal <- errors.New("test error")

	// clean channel
	cleanTimer := time.NewTimer(3 * time.Second)
CLEAN:
	for {
		select {
		case <-cleanTimer.C:
			t.Log("no data received after clean")
			break CLEAN
		case <-data:
			t.Log("data received after clean")
			cleanTimer.Reset(3 * time.Second)
		}
	}

	time.Sleep(reconnectDelay)

	gotData = false

	secondTimer := time.NewTimer(10 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-secondTimer.C:
		}

		break
	}

	if !gotData {
		t.Fatal("no data after reconnect")
	}
}

func TestClient_Stop(t *testing.T) {
	ctx := context.Background()

	reconnectDelay := 5 * time.Second

	c := NewClient(
		10,
		reconnectDelay,
		http.DefaultClient,
		"https://api.binance.com/api/v3/ticker/price",
		"https://api.binance.com/api/v3/ticker/price?symbol=",
	)

	data := make(chan price.Price)

	go func() {
		err := c.Run(ctx, data, "btc")
		if err != nil {
			t.Log(err)
		}

		t.Log("run client finish")
	}()

	var gotData bool

	firstTimer := time.NewTimer(5 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-firstTimer.C:
		}

		firstTimer.Stop()

		break
	}

	if !gotData {
		t.Fatal("no data in 5 seconds")
	}

	t.Log("stop client")

	err := c.Stop()
	if err != nil {
		t.Fatalf("failed to stop client: %v", err)
	}

	// clean channel
	cleanTimer := time.NewTimer(3 * time.Second)
CLEAN:
	for {
		select {
		case <-cleanTimer.C:
			t.Log("no data received after clean")
			break CLEAN
		case <-data:
			t.Log("data received after clean")
			cleanTimer.Reset(3 * time.Second)
		}
	}

	time.Sleep(reconnectDelay)

	gotData = false

	secondTimer := time.NewTimer(10 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-secondTimer.C:
		}

		break
	}

	if gotData {
		t.Fatal("data after stop")
	}
}

func TestClient_StopAndStart(t *testing.T) {
	ctx := context.Background()

	reconnectDelay := 5 * time.Second

	c := NewClient(
		10,
		reconnectDelay,
		http.DefaultClient,
		"https://api.binance.com/api/v3/ticker/price",
		"https://api.binance.com/api/v3/ticker/price?symbol=",
	)

	data := make(chan price.Price)

	go func() {
		err := c.Run(ctx, data, "btc")
		if err != nil {
			t.Log(err)
		}

		t.Log("run client finish")
	}()

	var gotData bool

	firstTimer := time.NewTimer(5 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-firstTimer.C:
		}

		firstTimer.Stop()

		break
	}

	if !gotData {
		t.Fatal("no data in 5 seconds")
	}

	t.Log("stop client")

	err := c.Stop()
	if err != nil {
		t.Fatalf("failed to stop client: %v", err)
	}

	// clean channel
	cleanTimer := time.NewTimer(3 * time.Second)
CLEAN:
	for {
		select {
		case <-cleanTimer.C:
			t.Log("no data received after clean")
			break CLEAN
		case <-data:
			t.Log("data received after clean")
			cleanTimer.Reset(3 * time.Second)
		}
	}

	time.Sleep(reconnectDelay)

	gotData = false

	secondTimer := time.NewTimer(10 * time.Second)

	for {
		select {
		case p := <-data:
			gotData = true

			t.Log(p.String())
		case <-secondTimer.C:
		}

		break
	}

	if gotData {
		t.Fatal("data after stop")
	}

	// -------------------------

	t.Log("run client again")

	data2 := make(chan price.Price)

	go func() {
		err = c.Run(ctx, data2, "btc")
		if err != nil {
			t.Log(err)
		}

		t.Log("run client finish")
	}()

	gotData = false

	firstTimer.Reset(5 * time.Second)

	for {
		select {
		case p := <-data2:
			gotData = true

			t.Log(p.String())
		case <-firstTimer.C:
		}

		firstTimer.Stop()

		break
	}

	if !gotData {
		t.Fatal("no data in 5 seconds after run again")
	}
}
