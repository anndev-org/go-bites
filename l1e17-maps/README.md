# Ep 17 · make, and comma ok

`make` builds an empty map you can write to. A stored zero and a missing key both read as `0`, so ask for a second value: `ok` is `true` only when the key is in the map (the "comma ok" idiom).

```go
func main() {
	m := make(map[string]int)
	m["go"] = 0
	v, ok := m["go"]
	w, ok2 := m["rust"]
	fmt.Println(v, ok, w, ok2)
}
// 0 true 0 false
```

```sh
go run .
```

Try it: loop over a map with `range` three times and print the keys. The order isn't specified, and it can change from one loop to the next.

Sources: [A Tour of Go: Maps](https://go.dev/tour/moretypes/19) ("The make function returns a map of the given type, initialized and ready for use.") · [A Tour of Go: Mutating Maps](https://go.dev/tour/moretypes/22) · Go spec: [Index expressions](https://go.dev/ref/spec#Index_expressions) ("The value of ok is true if the key x is present in the map, and false otherwise.") · [Effective Go: Maps](https://go.dev/doc/effective_go#maps) (the "comma ok" idiom)
