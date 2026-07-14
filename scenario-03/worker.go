package main

import (
	"fmt"
	"sync"
)

type result struct {
	workerID int
	input    int
	square   int
}

func main() {
	jobs := make(chan int, 100)
	results := make(chan result, 100)
	var wg sync.WaitGroup

	for workerID := 1; workerID <= 3; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				results <- result{workerID: id, input: job, square: job * job}
			}
		}(workerID)
	}

	for i := 1; i <= 9; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("worker %d: %d squared = %d\n", result.workerID, result.input, result.square)
	}
}
