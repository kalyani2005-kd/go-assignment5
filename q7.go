package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {

	defer wg.Done()

	fmt.Println("Worker", id, "is working")
	time.Sleep(time.Second)

	fmt.Println("Worker", id, "reached checkpoint")
}

func main() {

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()

	fmt.Println("All workers reached checkpoint. Assembling parts...")
}
