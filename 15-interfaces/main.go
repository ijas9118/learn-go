package main

import "fmt"

type paymenter interface {
	pay(amount float32)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	fmt.Println("Making payment using razorpay:", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("Making payment using stripe:", amount)
}

func processPayment(p paymenter, amount float32) {
	p.pay(amount)
}

func main() {
	r := razorpay{}
	processPayment(r, 55.00)

	s := stripe{}
	processPayment(s, 55.00)
}
