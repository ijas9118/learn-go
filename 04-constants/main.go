package main

import "fmt"

// Constants can be declared at the package level.
const s string = "constant"

func main() {
	fmt.Println(s)

	// constants are immutable
	// s = "apple"
	// fmt.Println(s)

	const n = 500000000
	fmt.Println(n)

	const d = 3e20 / n
	fmt.Println(d)

	// A numeric constant has no type until it’s given one, such as by an explicit conversion.
	fmt.Println(int64(d))

	// You can also use the const keyword to declare multiple constants.
	const ( 
		Big = 100
		Small = 99
	)
	fmt.Println(Small)
}
