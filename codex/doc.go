// Package codex identifies errors by typed integer codes.
//
// A code answers one question: which error is this. codex carries the code with
// the error and lets callers find it again. It does not define storage, encoding
// or presentation of codes. Capabilities are declared on the code type and
// interpreted by whoever consumes them.
//
// # Code Types
//
// A code type is an integer type satisfying Code, whose values always fit in
// int64. It may optionally implement:
//
//   - HasMessageCode: describes the code; used as the error message.
//   - HasKeyCode: identifies the code uniquely.
//   - HasTitleCode: a short title of the code for presentation.
//   - HasStatusCode: the status code associated with the code, interpreted by
//     whoever consumes it.
//   - CanBeCode: lists all values of the code type.
//
// # Creating Errors
//
//   - New: an error carrying a code.
//   - Errorf: like New, with a formatted detail.
//   - Wrap, Wrapf: an error carrying a code and caused by another error. They
//     return nil if the cause is nil.
//
// Every part of an error has its own audience:
//
//   - code: which error it is.
//   - detail, the format and args of Errorf and Wrapf: the explanation of this
//     occurrence. Consumers may present it to callers, so keep internal
//     information out of it.
//   - cause: the internal reason, for logging only.
//
// Error() contains all of them for logging; CodeDetail() returns the detail only.
//
// # Matching with a Known Code Type
//
//   - IsCode: whether the chain carries a specific code.
//   - Is: whether the chain carries any code of type C.
//   - As, AsCode: the first error or code of type C in the chain.
//   - CodableError: the code of type C (method Code) exposed by any error, not only the ones
//     created by this package.
//
// # Consuming with an Unknown Code Type
//
// Callers such as transport layers or loggers see only `error`. They define
// their own capability interfaces, or use the ones above, and look them up on
// the carried code:
//
//   - errors.As, errors.AsType: an error carrying a code can be viewed as its
//     code, so the lookup goes through the whole chain. The target must be an
//     interface type, or implement error; errors.AsType requires the latter, so
//     the code type must implement error to be found by it.
//   - Error: asserted on a single node by callers that walk the chain by
//     themselves. It provides CodeValue (the code as int64), CodeKey, CodeTitle,
//     CodeStatus and CodeDetail, and its As method views only this node as its
//     code.
//
// See Example_parts for how each part is consumed, and the other package
// examples for usage.
package codex
