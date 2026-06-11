package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID    int
	Input int
}

type Result struct {
	JobID  int
	Output int
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		duration := time.Duration(rand.Intn(300)+100) * time.Millisecond
		time.Sleep(duration)

		result := job.Input * job.Input
		fmt.Printf("  Worker %d: job #%d done (%dms)\n", id, job.ID, duration.Milliseconds())
		results <- Result{JobID: job.ID, Output: result}
	}

	fmt.Printf("Worker %d: jobs channel empty, stopping.\n", id)
}

func main() {
	fmt.Println("=== WORKER POOL ===")
	fmt.Println()

	const (
		workerCount = 3
		jobCount    = 10
	)

	jobs := make(chan Job, jobCount)
	results := make(chan Result, jobCount)
	var wg sync.WaitGroup

	fmt.Printf("Starting %d workers...\n", workerCount)
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	fmt.Printf("Sending %d jobs...\n\n", jobCount)
	for i := 1; i <= jobCount; i++ {
		jobs <- Job{ID: i, Input: i * 2}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println("\n--- All Results ---")
	for r := range results {
		fmt.Printf("  Job #%d -> output: %d\n", r.JobID, r.Output)
	}

	fmt.Println("\nAll jobs processed!")
}
