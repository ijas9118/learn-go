package main

import (
	"fmt"
	"time"
)

func main() {
	i := 3

	// switch doesn't need break. It automatically breaks after the case is executed.
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("many")
	}

	// If you want to execute multiple cases, you can use fallthrough
	day := 1

	switch day {
	case 1:
		fmt.Println("Monday")
		fallthrough
	case 2:
		fmt.Println("Tuesday")
		fallthrough
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Invalid day")
	}

	// comma separate multiple expressions in the same case statement.
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}

	/**
	A type switch compares types instead of values.
	You can use this to discover the type of an interface value.
	*/
	whatAmI := func(i any) {
		switch t := i.(type) {
		case int:
			fmt.Println("int")
		case string:
			fmt.Println("string")
		case bool:
			fmt.Println("bool")
		case float64:
			fmt.Println("float64")
		default:
			fmt.Printf("Don't know type %T\n", t)
		}
	}
	whatAmI(1)
	whatAmI("hello")
	whatAmI(true)
	whatAmI(1.23)
	whatAmI(nil)

}
