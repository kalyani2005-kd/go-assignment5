package main
import "fmt"

func even(ch chan int) {
	for v := range ch {
		fmt.Println("Even:", v)
	}
}

func odd(ch chan int) {
	for v := range ch {
		fmt.Println("Odd:", v)
	}
}

func main() {

	nums := []int{1,2,3,4,5,6,7,8}

	evenCh := make(chan int)
	oddCh := make(chan int)

	go even(evenCh)
	go odd(oddCh)

	for _, v := range nums {
		if v%2 == 0 {
			evenCh <- v
		} else {
			oddCh <- v
		}
	}

	close(evenCh)
	close(oddCh)
}