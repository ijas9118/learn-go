package main

import "fmt"

// type OrderStatus int

/** Enum using iota. iota starts from 0 and increments by 1 */
// const (
// 	Received OrderStatus = iota
// 	Confirmed
// 	Prepared
// 	Delivered
// )

type OrderStatus string

const (
	Received OrderStatus = "received"
	Confirmed OrderStatus = "confirmed"
	Prepared OrderStatus = "prepared"
	Delivered OrderStatus = "delivered"
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing Order status to:", status)
}

func main() {
	changeOrderStatus(Confirmed)
	changeOrderStatus(Delivered)
	changeOrderStatus(Received)
}