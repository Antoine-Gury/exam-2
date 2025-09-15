package main

import "fmt"

func main() {
	fmt.Println(CountIf("hello"))
}

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for _, value := range tab {
		if f(value) {
			count++
		}
	}
	return count
} //je vois pas comment le test
