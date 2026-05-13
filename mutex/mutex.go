package main

import (
	"fmt"
	"sync"
)

type post struct {
	mu    sync.Mutex
	views int
}

func (p *post) increment(wg *sync.WaitGroup) {
	defer wg.Done()

	p.mu.Lock()
	defer p.mu.Unlock()

	p.views++
}

func main() {
	// fmt.Println("mutex in golang ==========")
	var wg sync.WaitGroup

	p := &post{views: 0}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go p.increment(&wg)
	}

	wg.Wait()

	fmt.Printf("Total views: %d\n", p.views)

}
