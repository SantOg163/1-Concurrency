package main

import (
	randomapi "adv-project/2-random-api"
	// "adv-project/concurrency"
	// "fmt"
)

func main() {
	// capacity := 10
	// chanel := make(chan int, capacity)
	// squareChanel := make(chan int, capacity)
	// go concurrency.PutInChanel(chanel)
	// go concurrency.SquareChanel(chanel, squareChanel)
	// for val := range squareChanel {
	// 	fmt.Println(val)
	// }
	randomapi.RunServer()
}
