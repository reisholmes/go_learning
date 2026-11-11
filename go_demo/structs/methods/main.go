package main

import "fmt"

type authenticationInfo struct {
	username string
	password string
}

// Receiver: the (ai authenticationInfo) before the function name defines this as a method. It attaches the function to the struct so you can call it using the dot notion of auth.getBasicAuth()
// Note (ai authenticationInfo) is a value receiver, meaning it receives a copy of the struct. If the struct was very large or required modifiying the username and password inside the method, then use a pointer receiver instead: func (ai *authenticationInfo) getBasicAuth()
func (ai authenticationInfo) getBasicAuth() string {
	return fmt.Sprintf("Authorization: Basic %s:%s", ai.username, ai.password)
}

func main() {

	var auth = authenticationInfo{
		username: "Reis",
		password: "Holmes",
	}

	fmt.Println(auth.getBasicAuth())
}
