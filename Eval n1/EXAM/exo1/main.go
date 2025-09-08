package main

import "fmt"

func surprise_annexe(a byte) bool {
	return (a >= 'a' && a <= 'z') || (a >= 'A' && a <= 'Z')
}
func Surprise(s string) bool {
	if len(s) < 1 {
		return false
	}
	return surprise_annexe(s[0]) || Surprise(s[1:])
}
func main() {

	fmt.Println(Surprise("123"))
	fmt.Println(Surprise("123a"))
	fmt.Println(Surprise("!?@"))
	fmt.Println(Surprise("Hello!"))
	fmt.Println(Surprise(""))
}
