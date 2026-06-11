package main

import "fmt"

func main() {
	fmt.Println("=== BUFFERED CHANNEL ===")
	fmt.Println()

	fmt.Println("-- Unbuffered: sender blocks until receiver is ready --")

	fmt.Println()
	fmt.Println("-- Buffered channel capacity 3 --")
	chBuf := make(chan int, 3)

	chBuf <- 10
	chBuf <- 20
	chBuf <- 30
	fmt.Println("Sent 3 values without a goroutine")

	fmt.Println(<-chBuf)
	fmt.Println(<-chBuf)
	fmt.Println(<-chBuf)

	fmt.Println()
	fmt.Println("-- Range & Close --")

	nums := make(chan int, 5)

	go func() {
		for i := 1; i <= 5; i++ {
			nums <- i
		}
		close(nums)
	}()

	for v := range nums {
		fmt.Println("Received:", v)
	}

	fmt.Println()
	fmt.Println("-- Check channel status with two return values --")
	chStatus := make(chan string, 1)
	chStatus <- "data"
	close(chStatus)

	val, ok := <-chStatus
	fmt.Printf("value=%q, channel open=%v\n", val, ok)

	val2, ok2 := <-chStatus
	fmt.Printf("value=%q, channel open=%v\n", val2, ok2)
}
