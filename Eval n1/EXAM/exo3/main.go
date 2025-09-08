package main

import "fmt"

func main() {
	for c := '0'; c <= '9'; c++ {
		fmt.Print(string(c))
	}
	fmt.Print("\n")
}
