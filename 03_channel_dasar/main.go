package main

import "fmt"

func sum(a, b int, result chan int) {
	result <- a + b
}

func main() {
	fmt.Println("=== CHANNEL BASICS ===")
	fmt.Println()

	fmt.Println("-- Example 1: Send & Receive --")
	ch := make(chan int)

	go sum(10, 20, ch)

	result := <-ch
	fmt.Println("Sum result:", result)

	fmt.Println()
	fmt.Println("-- Example 2: Channel as done signal --")

	done := make(chan bool)

	go func() {
		fmt.Println("Goroutine: working...")
		fmt.Println("Goroutine: done")
		done <- true
	}()

	<-done
	fmt.Println("Main: goroutine finished, continuing.")

	fmt.Println()
	fmt.Println("-- Example 3: Directional channels --")

	sender := func(ch chan<- string) {
		ch <- "hello from sender"
	}

	receiver := func(ch <-chan string) string {
		return <-ch
	}

	chMsg := make(chan string)
	go sender(chMsg)
	msg := receiver(chMsg)
	fmt.Println("Message received:", msg)
}
