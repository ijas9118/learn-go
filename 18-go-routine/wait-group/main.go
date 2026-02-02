package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup

func printNums() {
	defer wg.Done()
	for i := range 10 {
		fmt.Println(i)
	}
}

func main() {
	wg.Add(1)
	go printNums()

	wg.Wait()
	fmt.Println("Done")
}
