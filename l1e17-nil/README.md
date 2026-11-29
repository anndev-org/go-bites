# Ep 17 · A nil map

`var m map[string]int` declares a map but never makes one, so `m` is `nil`. Reading from a nil map is fine: a missing key gives the zero value, here `0`. Writing to it panics.

```go
func main() {
	var m map[string]int
	fmt.Println(m["go"])
	m["go"] = 1
	fmt.Println(m)
}
```

```sh
$ go run .
0
panic: assignment to entry in nil map
```

(The goroutine trace and `exit status 2` that follow are cut. `check.sh` only builds this one, because the panic output includes file paths.)

Fix: `m := make(map[string]int)`, see [l1e17-maps](../l1e17-maps).

Sources: [A Tour of Go: Maps](https://go.dev/tour/moretypes/19) ("The zero value of a map is nil. A nil map has no keys, nor can keys be added.") · Go spec: [Index expressions](https://go.dev/ref/spec#Index_expressions) ("if the map is nil or does not contain such an entry, a[x] is the zero value" · "Assigning to an element of a nil map causes a run-time panic.")
