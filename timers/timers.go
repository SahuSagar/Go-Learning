package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// fmt.Println("Timers in glonag ")

	// tm := time.NewTimer(time.Second * 2)

	// <-tm.C
	// fmt.Println("Timer expired")

	// tm1 := time.NewTimer(time.Millisecond * 100)

	// go func() {
	// 	<-tm1.C
	// 	fmt.Println("Timer 1 expired")
	// }()

	// time.Sleep(time.Millisecond * 200)

	// stop := tm1.Stop()
	// if stop {
	// 	fmt.Println("Timer 1 was stopped")
	// } else {
	// 	fmt.Println("Timer fired =========")
	// }

	// fmt.Println("exit ==============")

	timer := time.NewTimer(time.Second)

	defer timer.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	select {
	case <-timer.C:
		fmt.Println("Timer expired")
	case <-ctx.Done():
		fmt.Println("Context cancelled")

	}

}
