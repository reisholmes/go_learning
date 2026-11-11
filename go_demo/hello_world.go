package main

import "fmt"

// takes in a function
func adder() func(int) int {
	var sum int
	return func(value int) int {
		sum += value
		return sum
	}
}

func main() {
	intAggregator := adder()
	intAggregator(1)
	intAggregator(4)
	intAggregator(2)

	fmt.Println(intAggregator(8))
}
