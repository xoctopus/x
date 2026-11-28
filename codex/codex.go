package codex

// Code constrains the underlying integer type of an error code. It uses Go's
// type approximation (~int, ~int8, etc.) to allow integer-based types whose
// values always fit in int64, so ~uint is excluded.
type Code interface {
	~int | ~int8 | ~int16 | ~int32 | ~uint8 | ~uint16 | ~uint32
}

// HasMessageCode is implemented by code types that describe themselves. When the
// carried code implements it, the error message starts with Message instead of
// the default `Type[value]` form.
type HasMessageCode interface {
	// Message returns the error description string for the code.
	Message() string
}

// HasKeyCode is implemented by code types that identify themselves uniquely,
// such as `<DOMAIN>::<NAME>`.
type HasKeyCode interface {
	// CodeKey returns the unique key of the code.
	CodeKey() string
}

// HasTitleCode is implemented by code types that provide a short title for
// presentation. The title is the same for every occurrence of the code.
type HasTitleCode interface {
	// CodeTitle returns the title of the code, or empty if it has none.
	CodeTitle() string
}

// HasStatusCode is implemented by code types associated with a status code,
// such as the status of a transport. codex does not interpret it.
type HasStatusCode interface {
	// CodeStatus returns the status code associated with the code, or 0 if it
	// has none.
	CodeStatus() int
}

// CanBeCode is implemented by code types that can list all of their values,
// for example to document every code of a domain.
type CanBeCode interface {
	// CodeValues returns all defined values of the code type.
	CodeValues() []any
}
