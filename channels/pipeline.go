package main

func sliceToChannel(nums []int) <-chan int {
	ch := make(chan int)
	go func() {
		for _, num := range nums {
			ch <- num
		}
		close(ch)
	}()

	return ch
}

func square(ch <-chan int) <-chan int {
	ch2 := make(chan int)

	go func() {
		for num := range ch {
			ch2 <- num * num
		}
		close(ch2)
	}()

	return ch2
}

func main() {
	nums := []int{1, 2, 3, 4}

	// Stage 1: Send numbers to ch1
	ch1 := sliceToChannel(nums)

	// Stage 2: Read from ch1, square the numbers, and send to ch2
	ch2 := square(ch1)

	// Stage 3: Read from ch2 and print the results
	for squaredNum := range ch2 {
		println(squaredNum)
	}

}
