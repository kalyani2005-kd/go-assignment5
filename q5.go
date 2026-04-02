package main
import "fmt"

func fibonacci(n int, ch chan int) {

	a := 0
	b := 1

	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}

	close(ch)
}

func main() {

	ch := make(chan int)

	go fibonacci(10, ch)

	for val := range ch {
		fmt.Print(val, " ")
	}
}