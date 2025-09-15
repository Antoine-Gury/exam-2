package main

import "fmt"

func main() {
	fmt.Println(quelconque(h))
	fmt.Println(quelconque(e))
	fmt.Println(quelconque(y))
}

func quelconque(s string) []string {
	liste := []string{}
	mot := ""
	for _, v := range s {
		liste := append(liste, mot)
	}
	return liste
} //je sais qui manque pas grand chose je crois et ça m'énerve
