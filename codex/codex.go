package codex

// Code constrains the underlying integer type of an error code. It uses Go's
// type approximation (~int, ~int8, etc.) to allow integer-based types whose
// values always fit in int64, so ~uint is excluded.
type Code interface {
	~int | ~int8 | ~int16 | ~int32 | ~uint8 | ~uint16 | ~uint32
}

// ErrorMessage is implemented by code types that describe themselves.
//
// Deprecated: use HasMessageCode instead.
type ErrorMessage interface {
	// Message returns the error description string for the code.
	Message() string
}

// HasMessageCode is implemented by code types that describe themselves. When the
// carried code implements it, the error message starts with Message instead of
// the default `Type[value]` form.
type HasMessageCode interface {
	// Message returns the error description string for the code.
	Message() string
}

// HasIdentifierCode is implemented by code types that identify themselves
// uniquely, such as `<domain>__<NAME>`.
type HasIdentifierCode interface {
	// CodeIdentifier returns the unique identifier of the code.
	CodeIdentifier() string
}

// HasHintCode is implemented by code types that provide a short hint for
// presentation. The hint is the same for every occurrence of the code.
type HasHintCode interface {
	// CodeHint returns the hint of the code, or empty if it has none.
	CodeHint() string
}

// CanBeCode is implemented by code types that can list all of their values,
// for example to document every code of a domain.
type CanBeCode interface {
	// CodeValues returns all defined values of the code type.
	CodeValues() []any
}
