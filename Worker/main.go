package main


import (
	"context"
	"fmt"
	"sync"
)

func Worker(ctx context.Context,id int, wg *sync.WaitGroup,jobs <-chan int,result chan<- int){
	defer wg.Done()
	for job:=range jobs{
		fmt.Printf("Worker %d processing jobs%d\n",id,job)
		result <-job*2
	}
}

func main() {

	worker := 3
	jobsCount := 100

	jobs := make(chan int, jobsCount)
	results := make(chan int, jobsCount)

	var wg sync.WaitGroup

	ctx,cancel:=context.WithCancel(context.Background())
	defer cancel()
	
	for i := 1; i <=worker; i++ {

		wg.Add(1)
		go Worker(ctx,i, &wg, jobs,results)
	}

	for i := 1; i <=jobsCount; i++ {
		jobs<-i
	}
	close(jobs)

	wg.Wait()

	close(results)

}
