// Package tinyjson implements a zero-dependency, zero-reflection JSON
// tokenizer and slice parser for producing small TinyGo WebAssembly binaries.
//
// Parse a JSON document by wrapping a complete []byte in [Raw] and advancing
// through objects, arrays, and scalars with [Raw.StartObject],
// [Raw.ContinueObject], [Raw.StartArray], [Raw.ContinueArray], [Raw.Skip],
// [Raw.Null], [Raw.Value], and the typed scalar readers. Call [Raw.EnsureEOF]
// after decoding a top-level value to reject trailing tokens.
//
// # Trusted input and panics
//
// Use tinyjson only with known-valid JSON of a known shape. It does not
// validate input syntax: malformed JSON may panic or be silently misread.
// Incompatible token types, out-of-range integers, and floating-point overflow
// panic.
//
// On TinyGo WebAssembly, compiling with -panic=trap shrinks binary size
// substantially; panics then trap the WASM module, so the host should catch
// the trap and discard the instance. Note that recover() may fail on older
// TinyGo versions and does not catch traps under -panic=trap.
//
// # Borrowing and allocations
//
// Every [Token] slices the input []byte directly, and [Token.Raw] always
// borrows those bytes via [unsafe.String] (even for escaped strings).
// Unescaped strings returned by [Token.Str], [Raw.Str], [Token.Scalar], and
// [Raw.Value] (including map[string]any keys and string values), as well as
// raw text returned by Str for booleans and numbers, also borrow the input
// []byte via [unsafe.String]. Do not mutate or reuse the input buffer while
// any returned [Token], string, or decoded value remains in use; copy retained
// strings with [strings.Clone].
//
// Parsing performs zero heap allocations except when decoding strings with
// escape sequences, boxing values via [Token.Scalar], or constructing dynamic
// values via [Raw.Value].
//
// # Integer widths
//
// [Token.Int64], [Token.Uint64], [Raw.Int64], and [Raw.Uint64] accept their
// full 64-bit ranges on every target, including 32-bit architectures and
// TinyGo WebAssembly. [Token.Int] and [Raw.Int] use the platform's native int
// width (32-bit on TinyGo WASM and 386).
//
// # Zero values and concurrency
//
// The zero value of [Raw] (nil) represents an empty input at [EOF], and a nil
// [Token] has kind [EOF].
//
// A [Raw] cursor mutates its slice header as it advances and is not safe for
// concurrent use by multiple goroutines without external synchronization.
// Independent [Raw] values reading the same immutable input []byte may be used
// concurrently.
package tinyjson
