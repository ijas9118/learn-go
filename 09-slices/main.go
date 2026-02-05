package main

import (
	"fmt"
	"slices"
)

func main() {
	// Slices are like dynamic arrays.
	/**
	Unlike arrays, slices are typed only by the elements they contain (not the number of elements).
	An uninitialized slice equals to nil and has length 0.
	*/

	var s []int
	fmt.Println("s:", s, s == nil, len(s), cap(s))

	s = make([]int, 3)
	fmt.Println("s:", s, s == nil, len(s), cap(s))

	s[0] = 1
	s[1] = 2
	s[2] = 3
	fmt.Println("s:", s, s == nil, len(s), cap(s))

	s = append(s, 4)
	fmt.Println("s:", s, s == nil, len(s), cap(s))

	// can also make slice with := syntax
	s2 := []int{1, 2, 3, 4, 5}
	fmt.Println("s2:", s2, s2 == nil, len(s2), cap(s2))

	// You can copy slices using the copy built-in function.
	s3 := make([]int, len(s2))
	copy(s3, s2)
	fmt.Println("s3:", s3, s3 == nil, len(s3), cap(s3))

	// Slicing
	fmt.Println(s2[1:3])
	fmt.Println(s2[:3])
	fmt.Println(s2[1:])
	fmt.Println(s2[:]) // creates a copy of the slice

	// creates a slice with length 2 and capacity 3
	s4 := s2[1:3:4]
	fmt.Println("s4:", s4, s4 == nil, len(s4), cap(s4)) // max capacity is 3 because 4 - 1 = 3

	// slices.Equal
	fmt.Println(slices.Equal(s2, s3))

	// Slices can be composed into multi-dimensional data structures. 
	// The length of the inner slices can vary, unlike with multi-dimensional arrays.
	twoD := make([][]int, 3)
	for i := range twoD {
		twoD[i] = make([]int, i+1)
		for j := range twoD[i] {
			twoD[i][j] = i + j
		}
	}
	fmt.Println(twoD)
}
