package main

import "fmt"

func bonus(n int) int {
	if n == 0 {
		return 0
	}

	bit := n % 10

	return bit + 2*bonus(n/10)
}

func main() {
	fmt.Println(bonus(1011))
	fmt.Println(bonus(110))
	fmt.Println(bonus(1001))
}
