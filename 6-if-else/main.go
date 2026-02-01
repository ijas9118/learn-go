package main

import "fmt"

const num int = 10

func main() {
	if num > 5 {
		fmt.Println("num is greater than 5")
	} else {
		fmt.Println("num is less than or equal to 5")
	}

	/**
	A statement can precede conditionals;
	any variables declared in this statement
	are available in the current and all subsequent branches
	*/
	if num := 10; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		fmt.Println(num, "has 1 digit")
	} else {
		fmt.Println(num, "has multiple digits")
	}

	// There is no ternary if in Go, so you’ll need to use a full if statement even for basic conditions.
	// Example:
	// result := if num > 5 {
	// 	"greater than 5"
	// } else {
	// 	"less than or equal to 5"
	// }
}
