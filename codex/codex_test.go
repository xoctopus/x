package codex_test

import (
	"fmt"
)

// ECode is a code type implementing HasMessageCode.
type ECode int8

const (
	ECODE_UNDEFINED ECode = iota + 1
	ECODE__REASON1        // reason1
	ECODE__REASON2        // reason2
)

func (e ECode) Message() string {
	prefix := fmt.Sprintf("[region:%d] ", e)

	switch e {
	case ECODE_UNDEFINED:
		return prefix + "undefined"
	case ECODE__REASON1:
		return prefix + "reason1"
	case ECODE__REASON2:
		return prefix + "reason2"
	default:
		return prefix + "unknown"
	}
}

// ECode2 is another code type implementing HasMessageCode.
type ECode2 int8

func (e ECode2) Message() string { return "" }

// ECode3 is a code type without any capability.
type ECode3 int8

// ECode4 is a code type implementing error and a consumer defined capability.
type ECode4 uint16

func (e ECode4) Error() string   { return "ecode4" }
func (e ECode4) StatusCode() int { return 400 + int(e) }

// StatusError is a consumer defined capability, codex is unaware of it.
type StatusError interface {
	error
	StatusCode() int
}

// CustomError exposes its code as CodableError without being created by codex.
type CustomError struct{ code ECode }

func (e CustomError) Error() string    { return "custom" }
func (e CustomError) CodeValue() ECode { return e.code }
