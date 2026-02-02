package main

import (
	"fmt"
	"time"
)

// order struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
}

func newOrder(id string, amount float32) *order {
	myOrder := order{
		id:     id,
		amount: amount,
		status: "received",
	}

	return &myOrder
}

// Reciever function
func (o order) getStatus() string {
	return o.status
}

func (o *order) updateStatus(status string) {
	o.status = status
}

func main() {
	myOrder := newOrder("1", 50.00)

	myOrder.createdAt = time.Now()
	fmt.Println(myOrder.getStatus())

	myOrder.updateStatus("delivered")
	fmt.Println(myOrder.getStatus())

	// if struct type is only used for a single value, we can use inline struct
	language := struct {
		name   string
		isGood bool
	}{"golang", true}
	fmt.Println(language)
}
