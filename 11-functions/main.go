package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func add2(a int, b int) (int, int) {
	return a + b, a - b
}

// when all the parameters are of the same type, we can write it like this
func add3(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func processIt(fn func(int, int) int) int {
	return fn(4, 6)
}

func main() {
	// Functions are blocks of code that perform a specific task.

	result := add(1, 2)
	fmt.Println(result)

	// Functions can return multiple values
	result2, result3 := add2(1, 2)
	fmt.Println(result2, result3)

	// Variadic functions
	result4 := add3(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	fmt.Println(result4)

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	result5 := add3(nums...)
	fmt.Println(result5)

	// Anonymous functions
	add4 := func(a, b int) int {
		return a + b
	} 
	fmt.Println(add4(1, 2))

	// Functions can be passed as arguments to other functions
	result6 :=processIt(add4)
	fmt.Println(result6)

	// Functions can return other functions
	result7 := func() func(int, int) int {
		return func(a, b int) int {
			return a + b
		}
	}()
	fmt.Println(result7(1, 2))
}
