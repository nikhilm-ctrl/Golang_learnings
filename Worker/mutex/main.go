package main

import (
	"context"
	"fmt"
	"sync"
)


func Worker(ctx context.Context,wg *sync.WaitGroup,WorkerID int,jobs <-chan int,mu *sync.Mutex,sum *int){
	defer wg.Done()
	for job:=range jobs{
		// result:=job*2
		mu.Lock()
		*sum+=job
		mu.Unlock()
		fmt.Printf("Worker %d processes job %d\n",WorkerID,job)
	}

}
func main() {
	workerCount := 5
	jobsCount := 100

	jobs := make(chan int, jobsCount)

	var wg sync.WaitGroup
	var mu sync.Mutex
	sum := 0

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go Worker(ctx, &wg, i,jobs, &mu, &sum)
	}

	for i := 1; i <= jobsCount; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	fmt.Println("Final sum", sum)

}
