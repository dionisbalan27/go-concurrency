package main

import (
	"fmt"
	"sync"
)

func withoutMutex() {
	var counter int
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
		}()
	}
	wg.Wait()
	fmt.Println("Without mutex, counter:", counter, "(should be 1000, but often wrong!)")
}

func withMutex() {
	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("With mutex, counter:", counter, "(always 1000)")
}

type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func main() {
	fmt.Println("=== MUTEX & RACE CONDITION ===")
	fmt.Println()
	fmt.Println("Run with: go run . -race  (to detect race conditions)")
	fmt.Println()

	withoutMutex()
	withMutex()

	fmt.Println()
	fmt.Println("-- RWMutex on Cache --")
	cache := &Cache{data: make(map[string]string)}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.Set("name", "Budi")
		fmt.Println("Cache: set name=Budi")
	}()

	wg.Wait()

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			v, _ := cache.Get("name")
			fmt.Printf("Cache: goroutine %d read name=%s\n", id, v)
		}(i)
	}
	wg.Wait()
}
