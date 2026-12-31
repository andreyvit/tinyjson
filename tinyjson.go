package tinyjson

import (
	"strconv"
	"strings"
	"unsafe"
)

// Token is a read-only slice of the input JSON representing a single token,
// or nil at [EOF].
type Token []byte

// Kind identifies the syntactic kind of a [Token]. It is generally the token's
// first byte, 0 for [EOF], and '9' for [Number].
type Kind byte

const (
	EOF         Kind = 0   // end of JSON input
	StartObject Kind = '{' // opening object brace '{'
	EndObject   Kind = '}' // closing object brace '}'
	StartArray  Kind = '[' // opening array bracket '['
	EndArray    Kind = ']' // closing array bracket ']'
	String      Kind = '"' // quoted JSON string
	Number      Kind = '9' // JSON number
	True        Kind = 't' // JSON boolean true
	False       Kind = 'f' // JSON boolean false
	Null        Kind = 'n' // JSON literal null
	Colon       Kind = ':' // object key/value separator ':'
	Comma       Kind = ',' // member or element separator ','
)

var kindByByte = [256]Kind{
	'{': StartObject,
	'}': EndObject,
	'[': StartArray,
	']': EndArray,
	'"': String,
	'-': Number,
	'.': Number,
	'0': Number,
	'1': Number,
	'2': Number,
	'3': Number,
	'4': Number,
	'5': Number,
	'6': Number,
	'7': Number,
	'8': Number,
	'9': Number,
	't': True,
	'f': False,
	'n': Null,
	':': Colon,
	',': Comma,
}

// Raw returns the source JSON text of the token, or "" for a nil [EOF] token.
// The returned string always borrows the input buffer via [unsafe.String].
func (t Token) Raw() string {
	if t == nil {
		return ""
	}
	return unsafe.String(&t[0], len(t))
}

// Kind returns the [Kind] of the token, or [EOF] if t is nil.
func (t Token) Kind() Kind {
	if t == nil {
		return EOF
	}
	return kindByByte[t[0]]
}

// Scalar returns the Go scalar value for t: nil for [EOF] or [Null], float64
// for [Number], string for [String], and bool for [True] or [False]. Unescaped
// strings borrow the input buffer via [unsafe.String]. Scalar panics on any
// other token kind, an out-of-range float, or a malformed \u escape or
// trailing backslash in a string.
func (t Token) Scalar() any {
	switch t.Kind() {
	case EOF, Null:
		return nil
	case Number:
		return t.Float()
	case String:
		return unquoteString(t)
	case True:
		return true
	case False:
		return false
	default:
		panic("unexpected JSON: " + t.Raw())
	}
}

// Str returns the unquoted Go string for t, decoding escape sequences when
// present. It returns "" for [Null] or [EOF], and the raw JSON text for
// [True], [False], and [Number]. Unescaped strings and raw text for [True],
// [False], and [Number] borrow the input buffer via [unsafe.String]. Str
// panics on any other token kind, or on a malformed \u escape or trailing
// backslash in a string.
func (t Token) Str() string {
	switch t.Kind() {
	case EOF, Null:
		return ""
	case String:
		return unquoteString(t)
	case True, False, Number:
		return t.Raw()
	default:
		panic("unexpected JSON: " + t.Raw())
	}
}

// Int parses a [Number] token as a base-10 int using the platform's native int
// width. It panics if t is not a valid base-10 int or overflows int.
func (t Token) Int() int {
	if t.Kind() == Number {
		if v, err := strconv.ParseInt(t.Raw(), 10, 0); err == nil {
			return int(v)
		}
	}
	panic("unexpected JSON: " + t.Raw())
}

// Int64 parses a [Number] token as a base-10 int64 across the full 64-bit
// range on all targets. It panics if t is not a valid base-10 int64 or
// overflows.
func (t Token) Int64() int64 {
	if t.Kind() == Number {
		if v, err := strconv.ParseInt(t.Raw(), 10, 64); err == nil {
			return v
		}
	}
	panic("unexpected JSON: " + t.Raw())
}

// Uint64 parses a [Number] token as a base-10 uint64 across the full 64-bit
// range on all targets. It panics if t is not a valid base-10 uint64 or
// overflows.
func (t Token) Uint64() uint64 {
	if t.Kind() == Number {
		if v, err := strconv.ParseUint(t.Raw(), 10, 64); err == nil {
			return v
		}
	}
	panic("unexpected JSON: " + t.Raw())
}

// Float parses a [Number] token as a float64. It panics if t is not a valid
// float64 or overflows.
func (t Token) Float() float64 {
	if t.Kind() == Number {
		if v, err := strconv.ParseFloat(t.Raw(), 64); err == nil {
			return v
		}
	}
	panic("unexpected JSON: " + t.Raw())
}

// Bool returns the boolean value for a [True] or [False] token. It panics on
// any other token kind.
func (t Token) Bool() bool {
	switch t.Kind() {
	case True:
		return true
	case False:
		return false
	default:
		panic("unexpected JSON: " + t.Raw())
	}
}

func peekNextTokenKind(data []byte) (kind Kind, remainder []byte) {
	start := 0
	n := len(data)
	for {
		if start == n {
			return EOF, nil
		}
		if !isWhitespace(data[start]) {
			break
		}
		start++
	}

	k := kindByByte[data[start]]
	if k == 0 {
		panic("invalid JSON")
	}
	return k, data[start:]
}

func nextToken(data []byte) (token Token, remainder []byte) {
	start := 0
	n := len(data)
	for {
		if start == n {
			return nil, nil
		}
		if !isWhitespace(data[start]) {
			break
		}
		start++
	}

	c := data[start]
	switch c {
	case '"':
		return scanString(data[start:])
	case 't':
		return Token(data[start : start+4]), data[start+4:]
	case 'f':
		return Token(data[start : start+5]), data[start+5:]
	case 'n':
		return Token(data[start : start+4]), data[start+4:]
	default:
		k := kindByByte[c]
		if k == Number {
			return scanNumber(data[start:])
		} else if k != 0 {
			return Token(data[start : start+1]), data[start+1:]
		} else {
			panic("invalid JSON")
		}
	}
}

func scanString(data []byte) (Token, []byte) {
	n := len(data)
	for i := 1; i < n; i++ {
		switch data[i] {
		case '"':
			return Token(data[:i+1]), data[i+1:]
		case '\\':
			i++
		}
	}
	panic("invalid JSON")
}

func scanNumber(data []byte) (Token, []byte) {
	for i, c := range data {
		switch c {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '.', 'e', 'E', '+', '-':
			continue
		default:
			return Token(data[:i]), data[i:]
		}
	}
	return Token(data), nil
}

func unquoteString(s []byte) string {
	n := len(s)
	s = s[1 : n-1]
	n -= 2
	if !hasEscape(s) {
		return unsafe.String(unsafe.SliceData(s), len(s))
	}
	var buf strings.Builder
	buf.Grow(len(s))
	for i := 0; i < n; i++ {
		c := s[i]
		if c != '\\' {
			buf.WriteByte(c)
		} else {
			i++
			if i == n {
				panic("invalid JSON")
			}
			c = s[i]
			switch c {
			case 'b':
				buf.WriteByte('\b')
			case 'f':
				buf.WriteByte('\f')
			case 'n':
				buf.WriteByte('\n')
			case 'r':
				buf.WriteByte('\r')
			case 't':
				buf.WriteByte('\t')
			case 'u':
				if i+4 >= n {
					panic("invalid JSON")
				}
				u, err := strconv.ParseUint(unsafe.String(&s[i+1], 4), 16, 32)
				if err != nil {
					panic("invalid JSON")
				}
				i += 4
				r := rune(u)
				if 0xD800 <= r && r <= 0xDBFF && i+6 < n && s[i+1] == '\\' && s[i+2] == 'u' {
					low, err := strconv.ParseUint(unsafe.String(&s[i+3], 4), 16, 32)
					if err == nil && 0xDC00 <= low && low <= 0xDFFF {
						r = 0x10000 + (r-0xD800)<<10 + (rune(low) - 0xDC00)
						i += 6
					}
				}
				buf.WriteRune(r)
			default:
				buf.WriteByte(c)
			}
		}
	}
	return buf.String()
}

func hasEscape(s []byte) bool {
	for _, c := range s {
		if c == '\\' {
			return true
		}
	}
	return false
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\r' || b == '\t'
}

// Raw is a []byte cursor over the unparsed remainder of a JSON document.
// Its zero value (nil) represents [EOF].
type Raw []byte

// Next skips leading whitespace, consumes the next token from raw, and returns
// it (or nil at [EOF]). It panics on an unrecognized starting byte or
// unterminated string, and may panic or misread malformed JSON.
func (raw *Raw) Next() Token {
	token, remainder := nextToken(*raw)
	*raw = Raw(remainder)
	return token
}

// Peek returns the [Kind] of the next token (matching [Raw.Next] followed by
// [Token.Kind]) without consuming the token. Peek advances past leading
// whitespace so repeated calls run in amortized O(1) time. It panics if the
// next byte cannot start a JSON token; it does not validate the rest of the
// token.
func (raw *Raw) Peek() Kind {
	kind, remainder := peekNextTokenKind(*raw)
	*raw = Raw(remainder)
	return kind
}

// StartObject consumes an opening brace ('{') and returns the first object key
// token (after its ':'), or nil for an empty object. It panics if the next
// token is not [StartObject], and may panic on malformed object syntax.
//
// Idiomatic usage:
//
//	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
//		switch key.Str() { ... }
//	}
func (raw *Raw) StartObject() Token {
	if t := raw.Next(); t.Kind() != StartObject {
		panic("unexpected JSON: " + t.Raw())
	}
	return raw.ContinueObject()
}

// ContinueObject skips any commas and returns the next object key token
// (consuming its following ':'), or consumes '}' and returns nil when no more
// keys remain. It panics on unexpected [EOF] or unrecognized syntax, and does
// not validate comma placement.
func (raw *Raw) ContinueObject() Token {
again:
	t := raw.Next()
	switch t.Kind() {
	case Comma:
		goto again
	case String:
		colon := raw.Next()
		if colon.Kind() != Colon {
			panic("invalid JSON")
		}
		return t
	case EndObject:
		return nil
	default:
		panic("invalid JSON")
	}
}

// StartArray consumes an opening bracket ('['). Follow with [Raw.ContinueArray]
// to iterate over the array elements:
//
//	for raw.StartArray(); raw.ContinueArray(); {
//		// process the next value via Next, Skip, Str, Int, etc.
//	}
//
// StartArray panics if the next token is not [StartArray].
func (raw *Raw) StartArray() {
	if t := raw.Next(); t.Kind() != StartArray {
		panic("unexpected JSON: " + t.Raw())
	}
}

// ContinueArray skips any commas and reports whether another array element
// follows. When it returns false, it has consumed the closing ']'. It panics
// on unexpected [EOF] or an unrecognized starting byte, and does not validate
// comma placement.
func (raw *Raw) ContinueArray() bool {
again:
	switch raw.Peek() {
	case Comma:
		raw.Next()
		goto again
	case EndArray:
		raw.Next()
		return false
	case EOF:
		panic("invalid JSON")
	default:
		return true
	}
}

// Null consumes the next token if it is [Null] and reports whether it did so.
// It may advance past leading whitespace even when it returns false, and panics
// if the next byte cannot start a JSON token.
func (raw *Raw) Null() bool {
	if raw.Peek() == Null {
		raw.Next()
		return true
	}
	return false
}

// Str consumes the next token and returns [Token.Str].
func (raw *Raw) Str() string { return raw.Next().Str() }

// Int consumes the next token and returns [Token.Int].
func (raw *Raw) Int() int { return raw.Next().Int() }

// Int64 consumes the next token and returns [Token.Int64].
func (raw *Raw) Int64() int64 { return raw.Next().Int64() }

// Uint64 consumes the next token and returns [Token.Uint64].
func (raw *Raw) Uint64() uint64 { return raw.Next().Uint64() }

// Float consumes the next token and returns [Token.Float].
func (raw *Raw) Float() float64 { return raw.Next().Float() }

// Bool consumes the next token and returns [Token.Bool].
func (raw *Raw) Bool() bool { return raw.Next().Bool() }

// Value decodes and returns the next JSON value, or nil at [EOF]. It decodes
// objects as map[string]any, arrays as []any (nil for an empty array), and
// scalars via [Token.Scalar]. Unescaped string keys and values borrow the
// input buffer via [unsafe.String]. Value panics on unexpected tokens and may
// panic or misread malformed JSON.
func (raw *Raw) Value() any {
	t := raw.Next()
	switch t.Kind() {
	case EOF:
		return nil
	case StartObject:
		result := make(map[string]any)
		for key := raw.ContinueObject(); key != nil; key = raw.ContinueObject() {
			result[key.Str()] = raw.Value()
		}
		return result
	case StartArray:
		var result []any
		for raw.ContinueArray() {
			result = append(result, raw.Value())
		}
		return result
	case String, Number, True, False, Null:
		return t.Scalar()
	default:
		panic("invalid JSON")
	}
}

// Skip advances past the next JSON value, including nested objects and arrays.
// It panics on [EOF] or unexpected tokens, and may panic or misread malformed
// JSON.
func (raw *Raw) Skip() {
	t := raw.Next()
	switch t.Kind() {
	case StartObject:
		for key := raw.ContinueObject(); key != nil; key = raw.ContinueObject() {
			raw.Skip()
		}
	case StartArray:
		for raw.ContinueArray() {
			raw.Skip()
		}
	case String, Number, True, False, Null:
		break
	default:
		panic("invalid JSON")
	}
}

// EnsureEOF skips trailing whitespace and panics if any trailing data remains in raw.
func (raw *Raw) EnsureEOF() {
	if raw.Peek() != EOF {
		panic("invalid JSON")
	}
}
