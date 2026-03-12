# Complete Guide to Learn Go Fiber 🚀

Welcome to the complete guide to learning **Go Fiber**.

We provide examples and guides for both popular versions of Go Fiber:
- [Go Fiber v2](fiber-v2/)
- [Go Fiber v3](fiber-v3/)

Please navigate to the respective directory to learn how to use, see code examples, and discover specific features for the version you choose.

## How to Use This Repository

Each version folder contains various example files for specific topics:
* `01_app_creation_example.go` - Basic app creation
* `02_routing...go` - Various routing examples
* `03_middleware...go` - Using middleware
* ... and much more.

Because the code has been placed in a `fiberv2` and `fiberv3` package to avoid naming collisions, you can create a `main.go` file inside the directory and call the specific `Run*` function you want to test, for example:

```go
package main

import (
	"fiber-v3"
)

func main() {
	fiberv3.RunAppCreationExample()
}
```

Then run:

```bash
cd fiber-v3
go run main.go
```
