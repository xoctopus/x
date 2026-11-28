package codex

import (
	"errors"
	"fmt"
	"reflect"
)

// Error is an error carrying a code. It is not generic, so callers that do not
// know the code type, such as transport layers or loggers, can assert it on each
// node of an error chain.
type Error interface {
	// Error formats as `code message[. detail][. [cause: cause]]`, for logging.
	Error() string
	// CodeValue returns the carried code as int64.
	CodeValue() int64
	// CodeKey returns the unique key of the code (HasKeyCode), or empty.
	CodeKey() string
	// CodeTitle returns the title of the code (HasTitleCode), or empty.
	CodeTitle() string
	// CodeStatus returns the status code of the code (HasStatusCode), or 0.
	CodeStatus() int
	// CodeDetail returns the explanation of this occurrence, formatted from the
	// format and args of Errorf or Wrapf. It is empty for New and Wrap. The
	// detail may be presented to callers, so internal information belongs to the
	// cause.
	CodeDetail() string
	// As views this node as its carried code: the code is assigned to target when
	// the code type is assignable to the element type of target. Unlike errors.As,
	// it never looks into the cause.
	As(target any) bool
	// Unwrap returns the cause.
	Unwrap() error
	// Is reports whether err carries the same code of the same type.
	Is(err error) bool
}

// CodableError is an error exposing its code as type C. Unlike As and AsCode,
// it is not limited to errors created by this package.
type CodableError[C Code] interface {
	// Code returns the carried code as its original type.
	Code() C
}

// New returns an error carrying code e.
func New[C Code](e C) error {
	return &coderr[C]{code: e}
}

// Errorf returns an error carrying code e, with a formatted detail appended to
// the code message.
func Errorf[C Code](e C, format string, args ...any) error {
	return &coderr[C]{code: e, msg: format, args: args}
}

// Wrap returns an error carrying code e and caused by cause. It returns nil if
// cause is nil.
func Wrap[C Code](e C, cause error) error {
	if cause == nil {
		return nil
	}
	return &coderr[C]{code: e, cause: cause}
}

// Wrapf is like Wrap, with a formatted detail appended to the code message.
func Wrapf[C Code](e C, cause error, format string, args ...any) error {
	if cause == nil {
		return nil
	}
	return &coderr[C]{code: e, cause: cause, msg: format, args: args}
}

// IsCode reports whether any error in e's chain carries code.
func IsCode[C Code](e error, code C) bool {
	return errors.Is(e, New(code))
}

// Is reports whether any error in e's chain carries a code of type C.
func Is[C Code](e error) bool {
	_, ok := errors.AsType[*coderr[C]](e)
	return ok
}

// As finds the first error in e's chain carrying a code of type C.
func As[C Code](e error) (Error, bool) {
	if target, ok := errors.AsType[*coderr[C]](e); ok {
		return target, true
	}
	return nil, false
}

// AsCode is like As, but returns the carried code directly.
func AsCode[C Code](e error) (C, bool) {
	if target, ok := errors.AsType[*coderr[C]](e); ok {
		return target.code, true
	}
	return *new(C), false
}

type coderr[C Code] struct {
	code  C
	msg   string
	args  []any // args of msg
	cause error
}

func (e *coderr[C]) Error() string {
	msg := fmt.Sprintf("%T[%d]", e.code, e.code)
	if x, ok := any(e.code).(HasMessageCode); ok {
		msg = x.Message()
	}
	if detail := e.CodeDetail(); detail != "" {
		msg += ". " + detail
	}
	if e.cause != nil {
		msg += fmt.Sprintf(". [cause: %+v]", e.cause)
	}
	return msg
}

func (e *coderr[C]) Code() C {
	return e.code
}

func (e *coderr[C]) CodeValue() int64 {
	return int64(e.code)
}

func (e *coderr[C]) CodeTitle() string {
	if x, ok := any(e.code).(HasTitleCode); ok {
		return x.CodeTitle()
	}
	return ""
}

func (e *coderr[C]) CodeKey() string {
	if x, ok := any(e.code).(HasKeyCode); ok {
		return x.CodeKey()
	}
	return ""
}

func (e *coderr[C]) CodeStatus() int {
	if x, ok := any(e.code).(HasStatusCode); ok {
		return x.CodeStatus()
	}
	return 0
}

func (e *coderr[C]) CodeDetail() string {
	if len(e.msg) == 0 {
		return ""
	}
	return fmt.Sprintf(e.msg, e.args...)
}

func (e *coderr[C]) As(target any) bool {
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return false
	}
	if rv = rv.Elem(); !reflect.TypeOf(e.code).AssignableTo(rv.Type()) {
		return false
	}
	rv.Set(reflect.ValueOf(e.code))
	return true
}

func (e *coderr[C]) Unwrap() error {
	return e.cause
}

func (e *coderr[C]) Is(err error) bool {
	target, ok := errors.AsType[*coderr[C]](err)
	return ok && target.Code() == e.Code()
}
