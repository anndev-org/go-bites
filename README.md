# Go Bites

The code from **Go Bites**, a short-video Go course for developers on TikTok [@anndev.org](https://www.tiktok.com/@anndev.org). It follows [A Tour of Go](https://go.dev/tour) and the official docs at [go.dev/doc](https://go.dev/doc/), using **Go 1.27**.

There's one folder per episode, and each one is a standalone module:

```sh
cd l1e01-why-go
go run .
```

Some episodes show code that **intentionally doesn't build**, so you can see Go's error for yourself. Their README says so, and `expected.txt` holds the error text you should get.

## Episodes

### Level 1: Go Basics

| Ep | Title | Source | Code |
| --- | --- | --- | --- |
| 1 | Why does Go exist? | [Go FAQ: Origins](https://go.dev/doc/faq#Origins) | [l1e01-why-go](l1e01-why-go) |
| 2 | Hello, Go | [Tutorial: Get started with Go](https://go.dev/doc/tutorial/getting-started) | [l1e02-hello-go](l1e02-hello-go) |
| 3 | Unused variable? Won't compile | [Go FAQ: unused variables and imports](https://go.dev/doc/faq#unused_variables_and_imports) | [l1e03-unused-var](l1e03-unused-var), [l1e03-unused-import](l1e03-unused-import), [l1e03-blank](l1e03-blank) |
| 4 | Capital letter = public | [A Tour of Go: Exported names](https://go.dev/tour/basics/3) | [l1e04-exported](l1e04-exported), [l1e04-unexported](l1e04-unexported), [l1e04-println](l1e04-println) |
| 5 | `:=` vs `var` | [A Tour of Go: Short variable declarations](https://go.dev/tour/basics/10) | [l1e05-short-decl](l1e05-short-decl), [l1e05-outside](l1e05-outside), [l1e05-redeclare](l1e05-redeclare) |
| 6 | No uninitialized variables | [A Tour of Go: Zero values](https://go.dev/tour/basics/12) | [l1e06-zero-values](l1e06-zero-values), [l1e06-var-n](l1e06-var-n) |
| 7 | `int + float64`? No | [A Tour of Go: Type conversions](https://go.dev/tour/basics/13) | [l1e07-conversions](l1e07-conversions), [l1e07-mismatched](l1e07-mismatched), [l1e07-untyped](l1e07-untyped) |
| 8 | Two return values | [A Tour of Go: Multiple results](https://go.dev/tour/basics/6) | [l1e08-atoi](l1e08-atoi), [l1e08-divmod](l1e08-divmod), [l1e08-blank](l1e08-blank), [l1e08-mismatch](l1e08-mismatch) |
| 9 | Go has no `while` | [A Tour of Go: For is Go's "while"](https://go.dev/tour/flowcontrol/3) | [l1e09-while](l1e09-while), [l1e09-classic](l1e09-classic), [l1e09-forever](l1e09-forever) |
| 10 | `switch` without `break` | [A Tour of Go: Switch](https://go.dev/tour/flowcontrol/9) | [l1e10-switch](l1e10-switch), [l1e10-fallthrough](l1e10-fallthrough), [l1e10-nocond](l1e10-nocond) |
| 11 | `defer`: last in, first out | [A Tour of Go: Defer](https://go.dev/tour/flowcontrol/12) | [l1e11-defer](l1e11-defer), [l1e11-args](l1e11-args) |
| 12 | Pointers, but safe | [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1) | [l1e12-pointers](l1e12-pointers), [l1e12-no-arith](l1e12-no-arith) |
| 13 | Return a pointer to a local? Fine | [Effective Go: Composite literals](https://go.dev/doc/effective_go#composite_literals), [Go FAQ: heap or stack](https://go.dev/doc/faq#stack_or_heap) | [l1e13-return-local](l1e13-return-local) |
| 14 | Structs, no classes | [A Tour of Go: Structs](https://go.dev/tour/moretypes/2) | [l1e14-structs](l1e14-structs), [l1e14-pointer](l1e14-pointer) |
| 15 | Arrays vs slices | [A Tour of Go: Slices](https://go.dev/tour/moretypes/7), [Effective Go: Arrays](https://go.dev/doc/effective_go#arrays) | [l1e15-slices](l1e15-slices), [l1e15-copy](l1e15-copy) |
| 16 | The `append` surprise | [A Tour of Go: Slice length and capacity](https://go.dev/tour/moretypes/11), [Go spec: Appending to and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices) | [l1e16-append](l1e16-append), [l1e16-grow](l1e16-grow) |
| 17 | Maps | [A Tour of Go: Maps](https://go.dev/tour/moretypes/19), [Go spec: Index expressions](https://go.dev/ref/spec#Index_expressions) | [l1e17-nil](l1e17-nil), [l1e17-maps](l1e17-maps) |
| 18 | How long is café? | [Go spec: String types](https://go.dev/ref/spec#String_types), [Go spec: For statements with range clause](https://go.dev/ref/spec#For_range) | [l1e18-len](l1e18-len), [l1e18-range](l1e18-range) |

### Level 2: Methods, Interfaces and Errors

| Ep | Title | Source | Code |
| --- | --- | --- | --- |
| 1 | Functions are values | [A Tour of Go: Function values](https://go.dev/tour/moretypes/24), [Function closures](https://go.dev/tour/moretypes/25), [Go spec: Function literals](https://go.dev/ref/spec#Function_literals) | [l2e01-closure](l2e01-closure), [l2e01-counter](l2e01-counter) |
| 2 | Methods on any type | [A Tour of Go: Methods](https://go.dev/tour/methods/1), [Methods are functions](https://go.dev/tour/methods/2), [Methods continued](https://go.dev/tour/methods/3), [Go spec: Method declarations](https://go.dev/ref/spec#Method_declarations) | [l2e02-celsius](l2e02-celsius), [l2e02-int](l2e02-int) |

## Checking the examples

`./check.sh` checks every episode with the current Go release. Each one must be `gofmt`-clean and pass `go vet` and `go build`, print exactly its `output.txt` if it has one, or fail with the error text in its `expected.txt`. CI runs this every week, so the examples stay true on the latest Go.

## License

Our own code is under the [BSD Zero Clause License](LICENSE) (0BSD): copy it into anything, no notice needed. Examples adapted from A Tour of Go or other Go documentation stay under the Go project's BSD-3-Clause license; those folders say so at the top of the file and include `LICENSE-GO`.

Not affiliated with the Go project or Google. Go is a trademark of Google LLC.
