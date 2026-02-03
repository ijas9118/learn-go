package auth

import "fmt"

// To export a function, variable, or type, its name must start with a capital letter.
func LoginWithCredentials(username string, password string) {
	fmt.Println("User Logged in:", username, password)
}
