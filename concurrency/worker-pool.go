package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID string
}

type Result struct {
	JobID string
	Data  string
}

func workerPool(workerId int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("this is worker pool ====")
	for job := range jobs {
		fmt.Printf("Worker %d processing job %s\n", workerId, job.ID)
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))
		results <- Result{
			JobID: job.ID,
			Data:  fmt.Sprintf("Result for job %s", job.ID),
		}
	}
}
