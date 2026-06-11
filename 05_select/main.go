package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== SELECT ===")
	fmt.Println()

	fmt.Println("-- Example 1: Basic select --")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Println("Received:", msg1)
	case msg2 := <-ch2:
		fmt.Println("Received:", msg2)
	}

	fmt.Println()
	fmt.Println("-- Example 2: Default case (non-blocking) --")
	chEmpty := make(chan int)

	select {
	case v := <-chEmpty:
		fmt.Println("Received:", v)
	default:
		fmt.Println("No data available, continuing (non-blocking)!")
	}

	fmt.Println()
	fmt.Println("-- Example 3: Timeout --")
	chSlow := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		chSlow <- "very slow response"
	}()

	select {
	case resp := <-chSlow:
		fmt.Println("Received:", resp)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Timeout! Goroutine took too long.")
	}

	fmt.Println()
	fmt.Println("-- Example 4: Fan-in with select --")

	genNums := func(start, count int) <-chan int {
		ch := make(chan int)
		go func() {
			for i := start; i < start+count; i++ {
				ch <- i
				time.Sleep(50 * time.Millisecond)
			}
			close(ch)
		}()
		return ch
	}

	chA := genNums(1, 3)
	chB := genNums(100, 3)

	for range 6 {
		select {
		case v, ok := <-chA:
			if ok {
				fmt.Println("From A:", v)
			}
		case v, ok := <-chB:
			if ok {
				fmt.Println("From B:", v)
			}
		}
	}
}
