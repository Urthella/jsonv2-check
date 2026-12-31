# jsonv2-check

[![ci](https://github.com/Urthella/jsonv2-check/actions/workflows/ci.yml/badge.svg)](https://github.com/Urthella/jsonv2-check/actions/workflows/ci.yml)

Finds the Go types whose JSON changes, or fails, when code moves from `encoding/json` to
`encoding/json/v2`.

Go 1.27 has a second JSON package. A program that switches to it still compiles, but a nil slice is
now `[]` instead of `null`, a `count,omitempty` that used to disappear at 0 is now written, a
`time.Duration` is a run-time error, and so on. `go vet` does not say so, and a request to add it
[was closed](https://github.com/golang/go/issues/82895), because vet cannot be sure which package
will encode a type. This tool assumes that you are about to switch.

```sh
go install github.com/Urthella/jsonv2-check@latest
jsonv2-check ./...
```

For this file:

```go
type Order struct {
	ID       string        `json:"id"`
	Items    []string      `json:"items"`
	Discount int           `json:"discount,omitempty"`
	Coupon   *string       `json:"coupon,omitempty"`
	Timeout  time.Duration `json:"timeout"`
	Digest   [4]byte       `json:"digest"`
	Note     string
}

func reply(w http.ResponseWriter, v any) {
	json.NewEncoder(w).Encode(v)
}
```

it says:

```text
order.go:11:2: Order.Items: a nil slice is null in v1 and [] in v2; json.FormatNilSliceAsNull(true) keeps null [nil]
order.go:12:2: Order.Discount: omitempty leaves out 0 in v1 but not in v2 [omitempty]
order.go:13:2: Order.Coupon: omitempty leaves out only a nil pointer in v1; v2 also leaves out one to a value whose JSON is null, "", [] or {} [omitempty]
order.go:14:2: Order.Timeout: time.Duration is a number of nanoseconds in v1 and an error in v2; FormatDurationAsNano(true) of encoding/json keeps the number [duration]
order.go:15:2: Order.Digest: [4]byte is an array of numbers in v1 and a base64 string in v2; FormatByteArrayAsArray(true) of encoding/json keeps the array [bytes]
order.go:16:2: Order: with no name in the tag, v2 reads only "Note"; v1 also reads any other case, such as "note" [case]
order.go:20:28: not checked: what is encoded here is not known, because it is an interface, a type parameter or a call through a function value [unknown]
```

It exits with 3 when it finds something, 1 when it cannot run, and 0 otherwise. It needs Go 1.27.

## What it looks at

- the values given to `Marshal`, `MarshalIndent`, `Unmarshal`, `Encode` and `Decode` of
  `encoding/json`, and everything inside them;
- every struct type with a `json` tag, because many types are encoded far away, through an `any`.

A field of another package is reported once per package, at the place that leads to it.

| Kind | What changes | Keeps v1's behavior |
|---|---|---|
| `nil` | a nil slice or map is `null` in v1, and `[]`, `{}` or `""` in v2 | `json.FormatNilSliceAsNull`, `json.FormatNilMapAsNull` |
| `omitempty` | v1 asks whether the Go value is empty, v2 whether its JSON is | `jsonv1.OmitEmptyWithLegacySemantics`, or `omitzero` in the tag |
| `duration` | `time.Duration` is an error in v2 | `jsonv1.FormatDurationAsNano` |
| `bytes` | `[N]byte` becomes base64, and `[]T` with a named byte type stops being base64 | `jsonv1.FormatByteArrayAsArray`, `jsonv1.FormatBytesWithLegacySemantics`, `jsonv1.UnmarshalArrayFromAnyLength` |
| `string` | v2 refuses the `string` option on anything but numbers | `jsonv1.StringifyWithLegacySemantics`, `jsonv1.ReportErrorsWithLegacySemantics` |
| `method` | v2 calls marshal methods that v1 skips: on values that are not addressable, and on map keys | `jsonv1.CallMethodsWithLegacySemantics`, `jsonv1.ReportErrorsWithLegacySemantics` |
| `order` | v2 does not sort the keys of a map | `json.Deterministic` |
| `case` | v2 reads a field only under its exact name | `json.MatchCaseInsensitiveNames` with `jsonv1.MatchCaseSensitiveDelimiter` |
| `array` | v2 refuses a JSON array of another length than the Go array | `jsonv1.UnmarshalArrayFromAnyLength` |
| `invalid` | v2 refuses the type: a wrong tag, two fields with one name, no exported fields | `jsonv1.ReportErrorsWithLegacySemantics` |
| `unknown` | not checked | |

`json` is `encoding/json/v2` here and `jsonv1` is `encoding/json`. `-skip nil,order` leaves kinds out,
for example those that you have already decided to keep with an option.

## Fixing omitempty

`jsonv2-check -fix ./...` rewrites the tags where one option means the same in both versions, so you can do
it before the switch and v1 keeps writing what it wrote:

| Field | `omitempty` becomes |
|---|---|
| a number, a boolean, a pointer or an interface | `omitzero` |
| a struct, or an array with a marshal method | nothing, because v1 never left it out |

Only a field with an `omitempty` finding changes. Left alone are fields whose type is a type parameter, and
numbers and pointers with an `IsZero` method, because `omitzero` asks it: a `*time.Time` to the zero time is
written with `omitempty` and left out with `omitzero`. The tests encode values of 20,000 random types with the
old and the new tag to check that v1 writes the same.

With `-fix` the tool shows no findings and exits with 0, so run it again without.

`-diff -fix` shows the changes and writes nothing.

## What it cannot see

These depend on the data and not on a type, so expect them at every call:

- v2 does not escape `<`, `>`, `&` and U+2028 (`jsontext.EscapeForHTML`, `jsontext.EscapeForJS`);
- v2 refuses invalid UTF-8 (`jsontext.AllowInvalidUTF8`) and repeated names in an object
  (`jsontext.AllowDuplicateNames`);
- a field **with** a name in its tag is also matched exactly in v2: `json:"id"` no longer reads `"ID"`;
- v2 is stricter about what it reads into a `[]byte` (`jsonv1.ParseBytesWithLooseRFC4648`; a JSON array of numbers is an
  error), a `time.Time` (`jsonv1.ParseTimeWithLooseRFC3339`) and a field with the `string` option;
- v2 rewrites the strings inside a `json.RawMessage`: `"\u0061"` becomes `"a"` (`jsontext.PreserveRawStrings`);
- `json.MarshalWrite` writes no newline at the end, as `Encode` does, and `json.UnmarshalRead` takes one value and
  not a stream of them;
- reading into a value that is not empty merges differently (`jsonv1.MergeWithLegacySemantics`).

Nor does it know what an interface holds, or what your own `MarshalJSON` methods write. A call through a
function value, such as `f := json.Marshal`, is an `unknown` and not a silent pass.

## Is it right?

The tests do not trust the author's reading of the documentation: they ask Go. For each type in
[cases.go](check/testdata/src/cases/cases.go) and for 20,000 random struct types, the test encodes and
decodes values with both packages. Where the analyzer says nothing, both must do the same, and where it
reports something, v2 must do the same as v1 again with the options in the table (and
`PreserveRawStrings`). This found mistakes in the analyzer that no documentation would have, such as
`time.Duration` as the key of a map.

The random types have no embedded and no unexported fields, because `reflect` cannot build them. Those
are only in the fixed cases.

## Development

```sh
nix develop   # or Go 1.27.2 or later
go test ./...
```

The tool runs with any Go 1.27, but one test fails before 1.27.2: `encoding/json` itself then called `MarshalText` on
map keys that are strings, which no other version of v1 does
([fixed in September 2026](https://github.com/golang/go/commit/1cfd8f011)).

MIT
