# L2 Ep 2 · Methods on any type

Go has no classes, but you can declare methods on types. A method is a function with a receiver: `(c Celsius)` goes before the method name, and you call the method with a dot. `Celsius` isn't a struct: it's a new type whose underlying type is `float64`. Written as a plain function, the same code gives the same result; only the call changes.

```go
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
// 212 212
```

```sh
go run .
```

Try it: what does `fmt.Println(Celsius.F(0))` print?

Sources: [A Tour of Go: Methods](https://go.dev/tour/methods/1) ("A method is a function with a special receiver argument.") · [Methods are functions](https://go.dev/tour/methods/2) · [Methods continued](https://go.dev/tour/methods/3) · Go spec: [Method declarations](https://go.dev/ref/spec#Method_declarations), [Method expressions](https://go.dev/ref/spec#Method_expressions)
