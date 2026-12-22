# L2 Ep 1 · A closure shares n

`inc` holds a function literal. It doesn't copy `n`: it shares `n` with `main`, so both calls change the same `n`, and it prints 2. A function that uses variables from outside its body is a closure.

```go
func main() {
	n := 0
	inc := func() { n++ }
	inc()
	inc()
	fmt.Println(n)
}
// 2
```

```sh
go run .
```

Sources: Go spec: [Function literals](https://go.dev/ref/spec#Function_literals) ("Function literals are closures: they may refer to variables declared in a surrounding function. Those variables are then shared between the surrounding function and the function literal, and they survive as long as they are accessible.") · [A Tour of Go: Function closures](https://go.dev/tour/moretypes/25) ("A closure is a function value that references variables from outside its body.")
