package main

import "fmt"

func main() {
	var nums [5]int
	fmt.Println(nums) // [0 0 0 0 0]

	nums[4] = 5
	fmt.Println(nums) 

	// The builtin len returns the length of an array.
	fmt.Println("len:", len(nums))

	// You can also provide string literals to construct an array.
	nums2 := [5]int{1, 2, 3, 4, 5}
	fmt.Println(nums2)
	
	// You can also have the compiler count the number of elements for you with ...
	nums3 := [...]int{1, 2, 3, 4, 5, 6}
	fmt.Println(nums3)
	fmt.Println("len:", len(nums3))

	// If you specify the index with :, the elements in between will be zeroed
	nums4 := [...]int{100, 3: 400, 500}
	fmt.Println("idx:", nums4)

	// 2D arrays
	var nums5 [2][3]int
	for i := range len(nums5) {
		for j := range len(nums5[i]) {
			nums5[i][j] = i + j
		}
	}
	fmt.Println(nums5)
}
