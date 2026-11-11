package main

import "fmt"

type messageToSend struct {
	message   string
	recipient user
	sender    user
}

type user struct {
	name   string
	number int
}

func canSendMessage(mToSend messageToSend) bool {
	// or operator in go is ||
	r := mToSend.recipient
	s := mToSend.sender
	// !variable in go is only valid for boolean values
	if r.name == "" || s.name == "" {
		return false
	}
	if r.number == 0 || s.number == 0 {
		return false
	}
	return true
}

func main() {
	message := messageToSend{
		message: "WHAT?",
		recipient: user{
			name:   "Reis",
			number: 123,
		},
		sender: user{
			name:   "Frank",
			number: 456,
		},
	}

	fmt.Println(canSendMessage(message)) // should output true
}
