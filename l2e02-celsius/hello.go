package main

import "fmt"

type Celsius float64

func (c Celsius) F() float64 {
	return float64(c)*9/5 + 32
}

func F(c Celsius) float64 {
	return float64(c)*9/5 + 32
}

func main() {
	t := Celsius(100)
	fmt.Println(t.F(), F(t))
}
