package main

import (
	"fmt"
	"sync"
	"time"
)

func work(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Worker %d: started\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Worker %d: done\n", id)
}

func main() {
	var wg sync.WaitGroup

	workerCount := 5
	wg.Add(workerCount)

	for i := 1; i <= workerCount; i++ {
		go work(i, &wg)
	}

	fmt.Println("Waiting for all workers to finish")
	wg.Wait()
	fmt.Println("All workers done")
}
