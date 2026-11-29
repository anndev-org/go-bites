package main

import "fmt"

func main() {
	for i, r := range "café" {
		fmt.Println(i, string(r))
	}
}
