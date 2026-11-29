# Ep 18 · How long is café?

`len` counts bytes, not letters. Go source is UTF-8, and the `é` here is one code point (U+00E9) that takes two bytes, `195` and `169` (`c3 a9`). So `"café"` is 5 bytes, and `"cafe"` is 4.

```go
func main() {
	fmt.Println(len("café"))
	fmt.Println(len("cafe"))
}
// 5
// 4
```

```sh
go run .
```

If your editor saves the `é` as an `e` plus a combining accent, it's two code points and three bytes, and `len` prints 6.

Sources: Go spec: [String types](https://go.dev/ref/spec#String_types) ("A string value is a (possibly empty) sequence of bytes. The number of bytes is called the length of the string.") · [Length and capacity](https://go.dev/ref/spec#Length_and_capacity) ("string length in bytes") · [Source code representation](https://go.dev/ref/spec#Source_code_representation) ("Source code is Unicode text encoded in UTF-8.")
