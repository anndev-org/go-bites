# Ep 18 · range walks runes

`range` over a string decodes one rune (a Unicode code point) at a time. The index is the byte where each rune starts, so the `é` starts at 3, and there is no index 4.

```go
func main() {
	for i, r := range "café" {
		fmt.Println(i, string(r))
	}
}
// 0 c
// 1 a
// 2 f
// 3 é
```

```sh
go run .
```

Try it: print `len([]rune("café"))`. What do you get?

Sources: Go spec: [For statements with range clause](https://go.dev/ref/spec#For_range) ("the index value will be the index of the first byte of successive UTF-8-encoded code points in the string, and the second value, of type rune, will be the value of the corresponding code point") · [Conversions to and from a string type](https://go.dev/ref/spec#Conversions_to_and_from_a_string_type) · [A Tour of Go: Basic types](https://go.dev/tour/basics/11) ("rune … represents a Unicode code point")
