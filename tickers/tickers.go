package main

import (
	"fmt"
	"time"
)

func main() {
	// ticker := time.NewTicker(time.Millisecond * 500)
	// done := make(chan bool)
	// defer ticker.Stop()

	// wg := sync.WaitGroup{}
	// wg.Add(1)

	// go func() {
	// 	defer wg.Done()
	// 	for {
	// 		select {
	// 		case <-done:
	// 			fmt.Println("done ========")
	// 			return
	// 		case t := <-ticker.C:
	// 			fmt.Println("Tick at", t)
	// 		}
	// 	}

	// }()

	// time.Sleep(time.Millisecond * 1600)
	// done <- true
	// wg.Wait()
	// // close(done)
	// fmt.Println("Ticker stopped !!!!!!")

	// go func() {
	// 	for tick := range ticker.C {
	// 		fmt.Println("Tick at", tick)
	// 	}
	// }()

	// time.Sleep(time.Second * 3)
	// defer ticker.Stop()

	// pollEverySecond()
	doWithTimeout()

}

func pollEverySecond() {
	ticker := time.NewTicker(time.Second * 1)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("Polling at", time.Now())
		}
	}
}

func doWithTimeout() {
	timer := time.NewTimer(time.Second * 10)
	defer timer.Stop()

	select {
	case <-timer.C:
		fmt.Println("Timer expired, doing something...")
	}
}
