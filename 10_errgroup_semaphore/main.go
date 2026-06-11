package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type ErrGroup struct {
	wg   sync.WaitGroup
	mu   sync.Mutex
	errs []error
}

func (eg *ErrGroup) Go(fn func() error) {
	eg.wg.Add(1)
	go func() {
		defer eg.wg.Done()
		if err := fn(); err != nil {
			eg.mu.Lock()
			eg.errs = append(eg.errs, err)
			eg.mu.Unlock()
		}
	}()
}

func (eg *ErrGroup) Wait() error {
	eg.wg.Wait()
	if len(eg.errs) > 0 {
		return errors.Join(eg.errs...)
	}
	return nil
}

type Semaphore chan struct{}

func NewSemaphore(capacity int) Semaphore {
	return make(Semaphore, capacity)
}

func (s Semaphore) Acquire() { s <- struct{}{} }
func (s Semaphore) Release() { <-s }

func main() {
	fmt.Println("=== ERRGROUP & SEMAPHORE ===")
	fmt.Println()

	fmt.Println("-- ErrGroup: goroutines with error handling --")
	var eg ErrGroup

	tasks := []struct {
		name string
		fail bool
	}{
		{"fetch user", false},
		{"fetch product", true},
		{"fetch order", false},
		{"fetch payment", true},
	}

	for _, t := range tasks {
		task := t
		eg.Go(func() error {
			time.Sleep(100 * time.Millisecond)
			if task.fail {
				return fmt.Errorf("task '%s' failed", task.name)
			}
			fmt.Printf("  Task '%s' succeeded\n", task.name)
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		fmt.Println("Errors:", err)
	}

	fmt.Println()
	fmt.Println("-- Semaphore: limit concurrent goroutines (max 3) --")

	sem := NewSemaphore(3)
	var wg sync.WaitGroup

	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem.Acquire()
			defer sem.Release()

			fmt.Printf("  Goroutine %d: started (slots used: %d/3)\n", id, len(sem))
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("  Goroutine %d: done\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All done!")
}
