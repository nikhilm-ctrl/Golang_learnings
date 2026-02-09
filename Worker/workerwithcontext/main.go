	package main


	import (
		"context"
		"fmt"
		"sync"
	)

	func Worker(ctx context.Context,id int, wg *sync.WaitGroup,jobs <-chan int,result chan<- int){
		defer wg.Done()
		for{
			select{
			case <-ctx.Done():
				fmt.Printf("Worker %d stopping:%v\n",id,ctx.Err())
				return

			case job,ok:=<-jobs:
				if !ok{
					return
				}
				fmt.Printf("worker %d processong %d\n",id,job)
				result <-job*2
			}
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
