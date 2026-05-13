package main

import (
	"context"
	"fmt"
	"time"
)

// controlling timeouts
// cancellation of goroutines
// passing request-scoped values
// passing values across API boundaries and between processes

func slowOperation(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("operation cancelled")
			return
		default:
			fmt.Println("performing slow operation...")
			time.Sleep(1 * time.Second)
		}
	}
}

func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker stopped !!!", ctx.Err())
			return
		default:
			fmt.Println("worker is doing hard work !!!!")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func enrichContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, "req-id", "1234")
}

func doWork(ctx context.Context) {
	select {
	case <-ctx.Done():
		fmt.Println("cotext cancelled:", ctx.Err())
	case <-time.After(time.Second * 2):
		fmt.Println("work completed")
	}
}

func main() {
	// fmt.Println("context ==============")

	// WithTimeout
	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	// defer cancel()
	// go slowOperation(ctx)

	// WithCancel
	// ctx, cancel := context.WithCancel(context.Background())
	// go worker(ctx)
	// time.Sleep(time.Second * 2)
	// cancel()
	// time.Sleep(1 * time.Second)

	// ctx1, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Second*5))
	// go slowOperation(ctx1)

	// time.Sleep(time.Second * 6)
	// cancel()

	// ctx := context.Background()
	// ctx = enrichContext(ctx)
	// fmt.Println("Request ID from context:", ctx.Value("req-id"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()

	go doWork(ctx)

	time.Sleep(time.Second * 3)

}
