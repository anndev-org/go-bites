# L2 Ep 2 · A method on int

Part of [L2 Ep 2](../l2e02-celsius). It **doesn't build**, on purpose:

```
# example/hello
./hello.go:5:9: cannot define new methods on non-local type int
```

A method's receiver type must be declared in the same package as the method, and `int` is built in. To fix it, define your own type and put the method on that: `type Number int`, then `func (n Number) Double() Number`.

Sources: [A Tour of Go: Methods continued](https://go.dev/tour/methods/3) ("You cannot declare a method with a receiver whose type is defined in another package (which includes the built-in types such as int).") · Go spec: [Method declarations](https://go.dev/ref/spec#Method_declarations)
