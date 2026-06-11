package main

import (
	"context"
	"fmt"
	"time"
)

func workWithContext(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d: cancelled — %v\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Worker %d: working...\n", id)
			time.Sleep(300 * time.Millisecond)
		}
	}
}

func queryDB(ctx context.Context, query string) (string, error) {
	ch := make(chan string, 1)

	go func() {
		time.Sleep(700 * time.Millisecond)
		ch <- "query result: [data from DB]"
	}()

	select {
	case result := <-ch:
		return result, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

type keyUserID struct{}

func handler(ctx context.Context) {
	userID := ctx.Value(keyUserID{})
	fmt.Println("Handler: userID from context:", userID)
}

func main() {
	fmt.Println("=== CONTEXT ===")
	fmt.Println()

	fmt.Println("-- 1. context.WithCancel --")
	ctx, cancel := context.WithCancel(context.Background())

	go workWithContext(ctx, 1)
	go workWithContext(ctx, 2)

	time.Sleep(700 * time.Millisecond)
	fmt.Println("Main: cancelling context...")
	cancel()
	time.Sleep(100 * time.Millisecond)

	fmt.Println()
	fmt.Println("-- 2. context.WithTimeout --")

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancelTimeout()

	result, err := queryDB(ctxTimeout, "SELECT * FROM users")
	if err != nil {
		fmt.Println("Query failed:", err)
	} else {
		fmt.Println("Query succeeded:", result)
	}

	ctxLong, cancelLong := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancelLong()

	result2, err2 := queryDB(ctxLong, "SELECT id FROM users")
	if err2 != nil {
		fmt.Println("Query failed:", err2)
	} else {
		fmt.Println("Query succeeded:", result2)
	}

	fmt.Println()
	fmt.Println("-- 3. context.WithValue --")
	ctxVal := context.WithValue(context.Background(), keyUserID{}, "user-42")
	handler(ctxVal)
}
