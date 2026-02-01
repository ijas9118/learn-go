package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// The main function is the entry point for the application.
func main() {
	fmt.Println("hello world")
	fmt.Println("The time is:", time.Now())
	fmt.Println("A random number:", rand.Intn(10))
	fmt.Println("Square root of 49:", math.Sqrt(49))

	// Round PI to two decimal places
	fmt.Println("Value of PI:", math.Round(math.Pi * 100) / 100)
}
