package main

import "fmt"

// Pass by value 
func changeNum(num int) {
	num = 5
	fmt.Println("In changeNum:", num)
}

// Pass by refernce
func changeNumByRef(num *int) {
	*num = 5
}

func main() {
	num := 1

	changeNum(num)
	fmt.Println("After changeNum in main:", num)

	fmt.Println("Memory address:", &num);
	changeNumByRef(&num)
	fmt.Println("After changeNumByRef in main:", num)

}
