package main

import (
	"fmt"
	"time"
)

func printNumber(name string) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("[%s] number: %d\n", name, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	fmt.Println("-- Sequential --")
	printNumber("A")
	printNumber("B")

	fmt.Println()
	fmt.Println("-- Concurrent (with goroutine) --")

	go printNumber("X")
	go printNumber("Y")

	time.Sleep(700 * time.Millisecond)

	fmt.Println()
	fmt.Println("Output X and Y are interleaved because they run concurrently")
}
