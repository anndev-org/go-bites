# L2 Ep 1 · Each counter, its own n

Functions are values: you can store them, pass them, and return them. `counter` returns a function. Each call to `counter` makes a new `n`, so `soup` and `tea` count on their own: `soup` has been called twice, `tea` once.

```go
func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func main() {
	soup, tea := counter(), counter()
	soup()
	fmt.Println(soup(), tea())
}
// 2 1
```

```sh
go run .
```

Try it: what does `fmt.Println(counter()())` print?

Sources: [A Tour of Go: Function values](https://go.dev/tour/moretypes/24) ("Functions are values too. They can be passed around just like other values.") · [A Tour of Go: Function closures](https://go.dev/tour/moretypes/25) ("Each closure is bound to its own sum variable.") · Go spec: [Function literals](https://go.dev/ref/spec#Function_literals)
