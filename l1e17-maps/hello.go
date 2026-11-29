package main

import "fmt"

func main() {
	m := make(map[string]int)
	m["go"] = 0
	v, ok := m["go"]
	w, ok2 := m["rust"]
	fmt.Println(v, ok, w, ok2)
}
