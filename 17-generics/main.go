package main

import "fmt"

func printSilce[T int | string](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// Can use generics in struct as well
type Stack[T any] struct {
	items []T
}

func main() {
	nums := []int{1, 2, 3, 4}
	names  := []string{"isha", "jean", "jeeva"}

	printSilce(nums)
	printSilce(names)
	// printSilce([]float64{1, 2, 3, 4}) // This will throw an error

	stack := Stack[int]{items: []int{1, 2, 3}}
	fmt.Println(stack)
}