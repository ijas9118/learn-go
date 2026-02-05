// for is Go’s only looping construct
package main

import "fmt"

func main() {
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i++
	}

	// for can be used as a while loop
	for {
		fmt.Println("hello")
		break
	}

	// for can be used to iterate over a range of numbers
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}

	// can use range in for loop instead of j++. This is more modern way
	for i := range 10 {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}

}