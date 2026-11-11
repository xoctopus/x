package codex_test

import (
	"errors"
	"fmt"

	"github.com/xoctopus/x/codex"
)

// OrderError and StatusDescriber are defined in the package example.

func ExampleError_As() {
	err := codex.Wrap(ORDER_ERROR__CLOSED, errors.New("sql: no rows"))

	// walk the chain node by node, viewing each node as its code
	if e, ok := err.(codex.Error); ok {
		fmt.Println(e.Code())
		var d StatusDescriber
		if e.As(&d) {
			fmt.Println(d.StatusCode())
		}
	}

	// Output:
	// 2
	// 409
}

func ExampleCanBeCode() {
	var c codex.CanBeCode = ORDER_ERROR_UNDEFINED

	for _, v := range c.CodeValues() {
		fmt.Printf("%d %s\n", v, v.(codex.HasMessageCode).Message())
	}

	// Output:
	// 1 order not found
	// 2 order closed
}
