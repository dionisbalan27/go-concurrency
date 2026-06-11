package main

import (
	"fmt"
	"math"
)

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func filterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
		close(out)
	}()
	return out
}

func fanOut(in <-chan int, count int) []<-chan int {
	result := make([]<-chan int, count)
	for i := 0; i < count; i++ {
		result[i] = square(in)
	}
	return result
}

func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	done := make(chan struct{})

	send := func(ch <-chan int) {
		for v := range ch {
			out <- v
		}
		done <- struct{}{}
	}

	for _, ch := range channels {
		go send(ch)
	}

	go func() {
		for range channels {
			<-done
		}
		close(out)
	}()

	return out
}

func main() {
	fmt.Println("=== PIPELINE PATTERN ===")
	fmt.Println()

	fmt.Println("-- Pipeline: generate -> square -> filterEven --")
	nums := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squared := square(nums)
	even := filterEven(squared)

	for v := range even {
		fmt.Printf("  %v (sqrt: %.0f)\n", v, math.Sqrt(float64(v)))
	}

	fmt.Println()
	fmt.Println("-- Fan-Out & Fan-In (parallel processing) --")
	src := generate(1, 2, 3, 4, 5, 6)

	w1 := square(src)
	_ = w1

	src2 := generate(10, 20, 30)
	src3 := generate(100, 200, 300)

	merged := merge(
		square(src2),
		square(src3),
	)

	fmt.Println("Merged squared results:")
	for v := range merged {
		fmt.Println(" ", v)
	}
}
