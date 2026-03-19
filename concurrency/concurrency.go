package concurrency

import "math/rand"

func PutInChanel(chanel chan int) {
	for range 10 {
		chanel <- rand.Intn(100)
	}
	close(chanel)
}

func SquareChanel(chanel chan int, squareChanel chan int) {
	for val := range chanel {
		squareChanel <- val * val
	}
	close(squareChanel)
}
