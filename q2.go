package main
import (
	"fmt"
	"time"
)

func display(n int) {
	for i := 0; i <= 10; i++ {
		fmt.Println("Goroutine", n, ":", i)
		time.Sleep(time.Millisecond * 200)
	}
}

func main() {

	for i := 1; i <= 5; i++ {
		go display(i)
	}

	time.Sleep(time.Second * 3)
}