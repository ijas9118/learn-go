package main

import "fmt"

func sendData(ch chan int) {
	ch <- 10
}

func main() {
	ch := make(chan int)

	go sendData(ch)

	val := <-ch
	fmt.Println(val)
}
