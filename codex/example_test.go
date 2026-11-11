package codex_test

import (
	"errors"
	"fmt"

	"github.com/xoctopus/x/codex"
)

type OrderError int8

const (
	ORDER_ERROR_UNDEFINED OrderError = iota
	ORDER_ERROR__NOT_FOUND
	ORDER_ERROR__CLOSED
)

func (e OrderError) Message() string {
	switch e {
	case ORDER_ERROR__NOT_FOUND:
		return "order not found"
	case ORDER_ERROR__CLOSED:
		return "order closed"
	default:
		return "undefined"
	}
}

func (OrderError) CodeValues() []any {
	return []any{ORDER_ERROR__NOT_FOUND, ORDER_ERROR__CLOSED}
}

func (e OrderError) CodeIdentifier() string {
	switch e {
	case ORDER_ERROR__NOT_FOUND:
		return "ORDER__NOT_FOUND"
	case ORDER_ERROR__CLOSED:
		return "ORDER__CLOSED"
	default:
		return "ORDER__UNDEFINED"
	}
}

func (e OrderError) CodeHint() string {
	switch e {
	case ORDER_ERROR__NOT_FOUND:
		return "the order does not exist"
	default:
		return ""
	}
}

// StatusCode is a capability defined for consumers, codex is unaware of it.
func (e OrderError) StatusCode() int {
	switch e {
	case ORDER_ERROR__NOT_FOUND:
		return 404
	case ORDER_ERROR__CLOSED:
		return 409
	default:
		return 0
	}
}

// StatusDescriber is defined by the consumer which needs the capability.
type StatusDescriber interface {
	StatusCode() int
}

func Example() {
	cause := errors.New("sql: no rows")
	err := fmt.Errorf("query order: %w", codex.Wrap(ORDER_ERROR__NOT_FOUND, cause))
	fmt.Println(err)

	// the code type is known
	fmt.Println(codex.IsCode(err, ORDER_ERROR__NOT_FOUND))
	code, _ := codex.AsCode[OrderError](err)
	fmt.Println(code.Message())

	// the code type is unknown: view the error as its code
	var d StatusDescriber
	if errors.As(err, &d) {
		fmt.Println(d.StatusCode())
	}

	// Output:
	// query order: order not found. [cause: sql: no rows]
	// true
	// order not found
	// 404
}

func Example_parts() {
	cause := errors.New("sql: no rows")
	err := codex.Wrapf(ORDER_ERROR__NOT_FOUND, cause, "order %d not found", 1024)

	var e codex.Error
	errors.As(err, &e)

	// code: which error it is, the same for every occurrence
	var id codex.HasIdentifierCode
	var hint codex.HasHintCode
	if e.As(&id) && e.As(&hint) {
		fmt.Printf("code:   %d %s %q\n", e.Code(), id.CodeIdentifier(), hint.CodeHint())
	}

	// detail: the explanation of this occurrence, may be presented to callers
	fmt.Printf("detail: %s\n", e.Detail())

	// cause: the internal reason, for logging only
	fmt.Printf("cause:  %v\n", e.Unwrap())

	// Error: all of the above, for logging
	fmt.Printf("log:    %v\n", err)

	// Output:
	// code:   1 ORDER__NOT_FOUND "the order does not exist"
	// detail: order 1024 not found
	// cause:  sql: no rows
	// log:    order not found. order 1024 not found. [cause: sql: no rows]
}
