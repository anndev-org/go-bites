package main

import "fmt"

func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func main() {
	soup, tea := counter(), counter()
	soup()
	fmt.Println(soup(), tea())
}
