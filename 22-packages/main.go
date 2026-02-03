package main

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/ijas9118/learn-go/auth"
	"github.com/ijas9118/learn-go/user"
)

func main() {
	auth.LoginWithCredentials("ijas", "poiuytrewq")

	fmt.Println(auth.GetSession())

	user := user.User{
		Name:  "ijas",
		Email: "ijas@ijas.com",
		// username: "ijas",
		// password: "poiuytrewq",
	}

	color.Cyan(user.Email)
}
