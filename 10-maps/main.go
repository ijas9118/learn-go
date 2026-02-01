package main

import "fmt"

func main() {
	// Maps are like dictionaries in Python.
	// They are used to store key-value pairs.
	m := make(map[string]int)

	m["one"] = 1
	m["two"] = 2
	m["three"] = 3

	fmt.Println(m)

	// Accessing values
	fmt.Println(m["one"])

	// Deleting values
	delete(m, "one")
	fmt.Println(m)

	// Checking if a key exists
	val, ok := m["two"]
	fmt.Println(val, ok)

	// Iterating over maps
	for key, value := range m {
		fmt.Println(key, value)
	}

	// Using map literal
	m2 := map[string]int{
		"one":   1,
		"two":   2,
		"three": 3,
	}
	fmt.Println(m2)

	// Clear a map
	clear(m2)
	fmt.Println(m2)
}
