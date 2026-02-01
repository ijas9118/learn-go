package main

import "fmt"

func main() {
	var a string = "initial"
	fmt.Println(a)

	// You can declare multiple variables at once.
	var b, c int = 1, 2
	fmt.Println(b, c)

	// Go automatically infers the type of the variable.
	var d = true
	fmt.Println(d)

	// Variables declared without a corresponding initialization are zero-valued.
	var e int
	fmt.Println(e)

	// You can use the := syntax to declare and initialize a variable. 
	// This syntax is only available inside functions.
	f := "apple"
	fmt.Println(f)

	likes, comments := 100, 50
	fmt.Println(likes, comments)

	// You can use float32 or float64 for floating point numbers.
	var g float64 = 50.5
	fmt.Println(g)
}
