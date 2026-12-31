# <picture><source media="(prefers-color-scheme: dark)" srcset="_docs/mark-dark.svg"><source media="(prefers-color-scheme: light)" srcset="_docs/mark-light.svg"><img alt="" src="_docs/mark-light.svg" height="26"></picture> tinyjson

[![Go Reference](https://pkg.go.dev/badge/github.com/andreyvit/tinyjson.svg)](https://pkg.go.dev/github.com/andreyvit/tinyjson) [![CI](https://github.com/andreyvit/tinyjson/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/andreyvit/tinyjson/actions/workflows/ci.yml)

Zero-dependency, zero-reflection JSON tokenizer and slice parser for small TinyGo WebAssembly binaries. Use it instead of `encoding/json` or `github.com/json-iterator/tinygo` when WASM binary size matters: compiling the `Item` decoder below with TinyGo 0.45.0 (`-target=wasip1 -buildmode=c-shared -opt=z -no-debug`, Dec 2026) produces ~81 KB by default and ~36 KB with `-panic=trap`, compared to ~1,000 KB and ~729 KB with `encoding/json`.

[Quick start](#quick-start) · [Safety and borrowing](#safety-and-borrowing) · [TinyGo WASM](#tinygo-wasm) · [API overview](#api-overview) · [Contributing](#contributing)

> [!CAUTION]
> **Known-valid JSON of a known shape only.** `tinyjson` is not an input validator. Malformed JSON may panic or be silently misread; incompatible token types, out-of-range integers, and floating-point overflow panic (or trap under `-panic=trap`). Returned tokens and borrowed strings reference the input `[]byte` via `unsafe.String`: do not mutate or reuse that buffer while returned values are live, and copy retained strings with `strings.Clone`.

## Quick start

Requires Go 1.26+.

```sh
go get github.com/andreyvit/tinyjson@latest
```

Wrap a complete JSON `[]byte` in `tinyjson.Raw`, decode objects and arrays in place, and call `EnsureEOF` when done:

```go
type Item struct {
	Name string
	Tags []string
}

func (it *Item) DecodeJSON(raw *tinyjson.Raw) {
	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
		switch key.Str() {
		case "name":
			it.Name = raw.Str()
		case "tags":
			for raw.StartArray(); raw.ContinueArray(); {
				it.Tags = append(it.Tags, raw.Str())
			}
		default:
			raw.Skip()
		}
	}
}
```

Then run the decoder against a `tinyjson.Raw` slice:

```go
raw := tinyjson.Raw(`{"name":"tiny","tags":["go","wasm"],"extra":1}`)
var item Item
item.DecodeJSON(&raw)
raw.EnsureEOF()

fmt.Println(item.Name, item.Tags)
// Output: tiny [go wasm]
```

See [`example_test.go`](example_test.go) and the [pkg.go.dev examples](https://pkg.go.dev/github.com/andreyvit/tinyjson#pkg-examples) for complete runnable programs covering nested structs, `Skip`, `Null`, and dynamic `Value` decoding.

## Safety and borrowing

- **Known-valid input only:** `tinyjson` parses a complete `[]byte` and assumes well-formed JSON of an expected shape. It does not validate syntax, so malformed JSON may panic or be silently misread, and it stops after the value you read unless you call `EnsureEOF`.
- **When not to use `tinyjson`:** Do not pass untrusted JSON directly to `tinyjson`. Use `encoding/json` instead, or validate syntax, shape, and numeric ranges on the host before passing JSON into WASM.
- **Borrowed slices and strings:** Every `Token` slices the input `[]byte`, and `Token.Raw` always borrows those bytes via `unsafe.String` (even for escaped strings). Unescaped strings returned by `Token.Str`, `Raw.Str`, `Token.Scalar`, and `Raw.Value` (including `map[string]any` keys and string values), as well as raw text returned by `Str` for booleans and numbers, also borrow the input `[]byte` via `unsafe.String`. Keep the input buffer immutable while any returned value is live, or copy retained strings with `strings.Clone`.
- **Allocation contract:** Parsing performs zero allocations except when decoding strings with escape sequences, boxing values in `Token.Scalar`, or constructing dynamic containers in `Raw.Value`.
- **String coercion:** `Token.Str` and `Raw.Str` return `""` for `null` or EOF, and return the raw JSON text for `true`, `false`, and numbers. Call `Raw.Null` before reading when you need to distinguish `null` from `""`.
- **Concurrency:** A `*Raw` cursor mutates its slice header as it advances and is not safe for concurrent mutation. Separate `Raw` values reading the same immutable `[]byte` are safe to use concurrently.

## TinyGo WASM

Sizes for the `Item` decoder above exported via `//go:wasmexport`, measured Dec 2026 with TinyGo 0.45.0 (`-target=wasip1 -buildmode=c-shared -opt=z -no-debug`):

| Parser | Default panic | `-panic=trap` |
| --- | ---: | ---: |
| `tinyjson` (`Item.DecodeJSON`) | ~81 KB (80,693 B) | ~36 KB (35,952 B) |
| `encoding/json` (`json.Unmarshal`) | ~1,000 KB (999,853 B) | ~729 KB (728,871 B) |

- **Compile with `-panic=trap` for smallest binaries:** For the `Item` decoder above, `-panic=trap` cuts the `tinyjson` WASM binary from ~81 KB to ~36 KB. Panics then trap the WASM module, so the host should catch the trap and discard the instance.
- **`recover()` caveat:** `recover()` may fail on older TinyGo versions and does not catch traps under `-panic=trap`.
- **64-bit integers on 32-bit targets:** `Int64` and `Uint64` accept their full 64-bit ranges on every target, including 32-bit architectures and TinyGo WASM. `Int` uses the platform's native `int` width (32-bit on TinyGo WASM and `386`).

## API overview

Full API reference, zero values, and examples live on [pkg.go.dev/github.com/andreyvit/tinyjson](https://pkg.go.dev/github.com/andreyvit/tinyjson).

- **`Raw`**: `[]byte` cursor over unparsed JSON with `Next`, `Peek`, `StartObject` / `ContinueObject`, `StartArray` / `ContinueArray`, typed readers (`Str`, `Int`, `Int64`, `Uint64`, `Float`, `Bool`), and `EnsureEOF`.
- **`Token`**: read-only `[]byte` slice for one JSON token (`nil` at EOF), with `Kind`, `Raw`, `Str`, `Int`, `Int64`, `Uint64`, `Float`, `Bool`, and `Scalar`.
- **`Kind`**: single-byte token tag (`EOF`, `StartObject`, `EndObject`, `StartArray`, `EndArray`, `String`, `Number`, `True`, `False`, `Null`, `Colon`, `Comma`).
- **`Skip`, `Null`, and `Value`**: `Skip` discards any scalar, object, or array; `Null` consumes an optional `null` token; `Value` dynamically decodes arbitrary JSON into `nil`, `bool`, `float64`, `string`, `[]any`, or `map[string]any`.

## Contributing

> "I include what I think the Go team would choose to include if this were a standard library package."

I accept contributions that:

- improve documentation and examples;
- fix bugs;
- decrease compiled binary size.

Maintain 100% statement coverage. It is rarely the right bar, but it is for this library, and CI rejects any uncovered statement.

I recommend [modd](https://github.com/cortesi/modd) (`go install github.com/cortesi/modd/cmd/modd@latest`) for continuous testing during development. Run tests across 64-bit, TinyGo WASM, and (on a Linux amd64 host that can execute 32-bit binaries; `darwin/386` is unsupported on macOS) 32-bit targets:

```sh
go test -vet=all -cover ./...
CGO_ENABLED=0 GOARCH=386 go test -vet=all -cover ./...
tinygo test -target=wasip1 .
```

## License

BSD 2-Clause License, Copyright (c) 2024 Andrey Tarantsov. See [`LICENSE`](LICENSE) for the full text.
