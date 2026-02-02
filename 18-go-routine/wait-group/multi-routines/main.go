package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func worker(id int) {
	defer wg.Done()
	fmt.Println("Worker", id, "started")
	time.Sleep(time.Second)
	fmt.Println("Worker", id, "done")
}

func main() {
	for i := range 4 {
		wg.Add(1)
		go worker(i)
	}

	wg.Wait()
	fmt.Println("All workers done")
}
