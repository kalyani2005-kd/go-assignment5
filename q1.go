package main
import "fmt"

func squareSum(num int, ch chan int) {
	sum := 0
	for num > 0 {
		digit := num % 10
		sum += digit * digit
		num = num / 10
	}
	ch <- sum
}

func cubeSum(num int, ch chan int) {
	sum := 0
	for num > 0 {
		digit := num % 10
		sum += digit * digit * digit
		num = num / 10
	}
	ch <- sum
}

func main() {
	number := 123

	sqch := make(chan int)
	cuch := make(chan int)

	go squareSum(number, sqch)
	go cubeSum(number, cuch)

	squares := <-sqch
	cubes := <-cuch

	fmt.Println("Sum of squares =", squares)
	fmt.Println("Sum of cubes =", cubes)
	fmt.Println("Final sum =", squares+cubes)
}