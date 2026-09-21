package main

import (
	"context"
	"fmt"
	"time"
)

func callPaymentGateway(ctx context.Context) error {
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("payment authorized")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	if err := callPaymentGateway(ctx); err != nil {
		fmt.Println("operation stopped:", err)
		return
	}

	fmt.Println("operation completed")
}
