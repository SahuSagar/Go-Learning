package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// channels
// wait groups
// mutexes
// sync package
// select statement
// context package
// goroutines

// type CityWeather struct {
// 	City string
// 	Temp int
// }

// func main() {
// 	start := time.Now()

// 	cities := []string{"surat", "ahmedabad", "vadodara"}
// 	result := make(chan *CityWeather, len(cities))
// 	var wg sync.WaitGroup

// 	for _, city := range cities {
// 		wg.Add(1)
// 		go func(c string) {
// 			defer wg.Done()
// 			fetchWeather2(c, result)
// 		}(city)

// 		// wg.Add(1)
// 		// go fetchWeather(city, result, &wg)
// 	}

// 	// Use the goroutine closer when you want to start consuming result immediately
// 	go func() {
// 		wg.Wait()
// 		close(result)
// 	}()

// 	// when you want main to block until all workers finish
// 	// wg.Wait()
// 	// close(result)

// 	for rs := range result {
// 		fmt.Printf("City: %s, Temp: %d\n", rs.City, rs.Temp)
// 	}

// 	fmt.Println("concurrency ===========", time.Since(start))
// }

// func fetchWeather(city string, result chan<- *CityWeather, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	time.Sleep(time.Millisecond * time.Duration(rand.Intn(300)))
// 	result <- &CityWeather{
// 		City: city,
// 		Temp: rand.Intn(5),
// 	}
// }

// func fetchWeather2(city string, result chan *CityWeather) {
// 	time.Sleep(time.Millisecond * time.Duration(rand.Intn(30)))
// 	result <- &CityWeather{
// 		City: city,
// 		Temp: rand.Intn(5),
// 	}
// }

func main() {
	// str := make(chan string)
	// num := make(chan int)

	// go produceStirngs(str)
	// go produceNumbers(num)

	// ctx, cancle := context.WithTimeout(context.Background(), time.Second*3)
	// defer cancle()

	// for {
	// 	select {
	// 	case s := <-str:
	// 		println("Received string:", s)
	// 	case n := <-num:
	// 		println("Received number:", n)

	// 	case <-ctx.Done():
	// 		println("Context timeout, exiting...")
	// 		return
	// 	}
	// }

	numOfJobs := 10
	jobs := make(chan Job, numOfJobs)
	results := make(chan Result, numOfJobs)
	worker := 3

	wg := sync.WaitGroup{}

	for i := 1; i <= worker; i++ {
		wg.Add(1)
		go workerPool(i, jobs, results, &wg)
	}

	for i := 1; i <= numOfJobs; i++ {
		jobs <- Job{
			ID: fmt.Sprintf("job-%d", i),
		}
	}

	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for re := range results {
		fmt.Printf("Received result for job %s: %s\n", re.JobID, re.Data)
	}

}

func produceStirngs(str chan<- string) {
	for {
		str <- "hureeeeeee"
		time.Sleep(time.Millisecond * 200)
	}
}

func produceNumbers(num chan<- int) {
	for {
		num <- rand.Intn(10)
		time.Sleep(time.Second * 2)
	}
}
