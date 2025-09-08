package main

import "fmt"

func comptelett(s string) int {
	count := 0
	for a := 0; a < len(s); a++ {
		b := s[a]
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') {
			count++
		}
	}
	return count
}

func main() {

	test1 := "Bonjour, monde!"
	test2 := "1234 !@#$"
	test3 := "GoLang est super 2025"

	fmt.Println("Test 1:", comptelett(test1))
	fmt.Println("Test 2:", comptelett(test2))
	fmt.Println("Test 3:", comptelett(test3))
}
