package main

import "fmt"

func counter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}

func main() {
	nextCount := counter()

	fmt.Println(nextCount())
	fmt.Println(nextCount())
	fmt.Println(nextCount())

	nextCount2 := counter()
	fmt.Println(nextCount2())
}