package main
import "fmt"

func main() {

	ch := make(chan int, 5)

	ch <- 10
	ch <- 20
	ch <- 30

	fmt.Println("Capacity:", cap(ch))
	fmt.Println("Length:", len(ch))

	fmt.Println(<-ch)
	fmt.Println(<-ch)

	fmt.Println("Modified Length:", len(ch))
}