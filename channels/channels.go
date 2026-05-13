package main

import (
	"fmt"
	"sync"
	"time"
)

func fetchWeather(city string, ch chan string, wg *sync.WaitGroup) {
	time.Sleep(1 * time.Second)
	ch <- fmt.Sprintf("weather in %s", city)
	defer wg.Done()
}

// func main() {
// 	results := make(chan string)
// 	var wg sync.WaitGroup
// 	cities := []string{"surat", "ahmedabad", "vadodara"}

// 	for _, city := range cities {
// 		wg.Add(1)
// 		go fetchWeather(city, results, &wg)
// 	}

// 	fmt.Println("fetching weather data =============")

// 	go func() {
// 		wg.Wait()
// 		close(results)
// 	}()

// 	for msg := range results {
// 		fmt.Println(msg)
// 	}

// 	fmt.Println("Finaly Got All Weather ==============")
// }

// func main() {

// 	messages := make(chan string, 1)

// 	go func() {
// 		// messages <- "ping"
// 		fmt.Println("inside goroutines =======")
// 	}()

// 	fmt.Println("kdjfdkfjdkf")

// 	msg := <-messages
// 	fmt.Println(msg)
// }

// func main() {
// 	ch := make(chan int) // UnBuffered channel
// 	ch <- 42
// 	val := <-ch
// 	fmt.Println(val)
// }

func sender(ch chan<- int) {
	ch <- 45
	ch <- 46
	close(ch)
}

func reciever(ch <-chan int) {
	for value := range ch {
		fmt.Println(value)
	}

}

// Concurrency Patterns
// give me list of concurrency patterns in golang

// 1. **Worker Pool**: A pool of goroutines that can process tasks concurrently. Tasks are sent to the worker pool via channels, and workers pick up tasks as they become available.

// 2. **Fan-Out, Fan-In**: A pattern where multiple goroutines (fan-out) perform work concurrently and send results back to a single goroutine (fan-in) for aggregation.

// 3. **Pipeline**: A series of stages connected by channels, where each stage performs a specific task and passes results to the next stage.

// 4. **Select Statement**: A control structure that allows a goroutine to wait on multiple communication operations (channels) simultaneously, proceeding with the one that is ready first.

// 5. **Mutexes and RWMutexes**: Used for synchronizing access to shared resources, ensuring that only one goroutine can access a resource at a time (Mutex) or allowing multiple readers but only one writer (RWMutex).

// 6. **WaitGroups**: A synchronization primitive that allows a goroutine to wait for a collection of other goroutines to finish executing.

// 7. **Context**: A way to manage cancellation and timeouts across multiple goroutines, allowing for graceful shutdowns and resource cleanup.

// 8. **Once**: A pattern that ensures a piece of code is only executed once, even if called from multiple goroutines.

// 9. **Pool**: A pool of reusable objects (e.g., database connections) that can be shared among goroutines to reduce overhead.

// 10. **Ticker and Timer**: Used for scheduling tasks at regular intervals (Ticker) or after a specific duration (Timer).

// 11. **Atomic Operations**: A way to perform thread-safe operations on shared variables without using locks, using the `sync/atomic` package.

// 12. **Channel Directions**: Using directional channels (send-only or receive-only) to enforce communication patterns and improve code clarity.

// func main() {
// 	// ch := make(chan int, 3) // Buffered channel
// 	// ch <- 42
// 	// close(ch)
// 	// val, isOpen := <-ch
// 	// fmt.Println(val, isOpen)

// 	// val1, ok := <-ch
// 	// fmt.Println(val1, ok)

// 	// ch1 := make(chan int) // unbuffered channel
// 	// go func() {
// 	// 	ch1 <- 23

// 	// }()

// 	// result := <-ch1
// 	// fmt.Println(result)

// 	// go sender(ch)
// 	// reciever(ch)

// 	// ch <- 1
// 	// ch <- 2
// 	// ch <- 3
// 	// close(ch) // no more sending allowed

// 	// for v := range ch {
// 	// 	fmt.Println(v)
// 	// }

// 	ch1 := make(chan string)
// 	ch2 := make(chan string)
// 	// var wg sync.WaitGroup
// 	// wg.Add(2)

// 	go func() {
// 		ch1 <- "Hello from channel 1"
// 		// wg.Done()
// 	}()

// 	go func() {
// 		ch2 <- "Hello from channel 2"
// 		// wg.Done()
// 	}()

// 	// go func() {
// 	// 	fmt.Println(<-ch1)
// 	// 	fmt.Println(<-ch2)
// 	// }()

// 	// wg.Wait()

// 	// select {
// 	// case msg1 := <-ch1:
// 	// 	fmt.Println("Received from channel 1:", msg1)
// 	// case msg2 := <-ch2:
// 	// 	fmt.Println("Received from channel 2:", msg2)
// 	// case <-time.After(2 * time.Second):
// 	// 	fmt.Println("Timeout: no messages received")
// 	// }

// 	for i := 0; i < 2; i++ {
// 		select {
// 		case msg1 := <-ch1:
// 			fmt.Println("Received from channel 1:", msg1)
// 		case msg2 := <-ch2:
// 			fmt.Println("Received from channel 2:", msg2)
// 		case <-time.After(1 * time.Second):
// 			fmt.Println("Timeout: no messages received")
// 		}
// 	}
// }

// For Select Loop

func doWork(done <-chan bool) {
	for {
		select {
		case <-done:
			fmt.Println("received done signal, exiting loop")
			return
		default:
			fmt.Println("working...")
		}
	}
}

// func main() {
// 	// ch := make(chan string, 3)
// 	// char := []string{"a", "b", "c"}

// 	// for _, c := range char {
// 	// 	select {
// 	// 	case ch <- c:
// 	// 	}
// 	// }
// 	// close(ch)

// 	// for v := range ch {
// 	// 	fmt.Println(v)
// 	// }

// 	done := make(chan bool)

// 	// go func(done <-chan bool) {
// 	// 	for {
// 	// 		select {
// 	// 		case <-done:
// 	// 			fmt.Println("received done signal, exiting goroutine")
// 	// 			return
// 	// 		default:
// 	// 			fmt.Println("working...")
// 	// 		}
// 	// 	}
// 	// }(done)

// 	go doWork(done)

// 	time.Sleep(time.Second * 2)
// 	close(done)
// 	// done <- true     //either we can close the channel or send a value to signal the goroutine to stop
// 	fmt.Println("done")

// }
