package main

import "fmt"

func main() {
	var m map[string]int
	fmt.Println(m["go"])
	m["go"] = 1
	fmt.Println(m)
}
