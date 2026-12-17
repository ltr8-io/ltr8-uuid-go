# ltr8-uuid-go

`uuids` is a Go package that reads, writes and inspects a UUID, the Universally Unique Identifier of
[RFC 9562](https://www.rfc-editor.org/rfc/rfc9562): a value of 128 bits, written as 32 hexadecimal
digits in five groups. It reads the one text of the RFC strictly, tells a caller why and where a
text is refused, answers the variant, the version and the time of a UUID, and holds a parser to the
variants and versions a caller lists. It makes no UUID: it has no clock, no source of randomness and
no hash.

A UUID is the standard library's `uuid.UUID`, which came with Go 1.27. The package defines no type
for one, and adds what that type lacks as functions over it. The packages are named apart, `uuid`
and `uuids`, so one file imports both.

It is the Go port of the ltr8-uuid project, one library in several languages, whose hub is
[ltr8-io/ltr8-uuid](https://github.com/ltr8-io/ltr8-uuid). This port's page is
https://ltr8.io/uuid/go/, and the documentation of the ltr8 libraries is published at
https://ltr8.io.

```
go get ltr8.io/uuid@v1.0.0
```

## Use

The package's name is `uuids`, and its import path ends in another, so the import names it:

```
import uuids "ltr8.io/uuid"
```

A read gives the standard library's UUID and an error. Beside an error the UUID is the zero value:

```go
id, err := uuids.Parse("017F22E2-79B0-7CC3-98C4-DC0C0C07398F")
if err != nil {
	panic(err)
}
version, _ := uuids.VersionOf(id)
when, _ := uuids.TimeOf(id)
fmt.Println(id, uuids.VariantOf(id), version, when)
fmt.Println(when.UnixMilli())
// Output:
// 017f22e2-79b0-7cc3-98c4-dc0c0c07398f IETF 7 2022-02-22 19:22:22 +0000 UTC
// 1645557742000
```

Its text is `id.String()` and its order `id.Compare(other)`, both the standard library's. The text
is in lower case, where RFC 9562 section 4 allows either case. The order is by the 16 octets as
unsigned numbers, the order of section 6.11. Its octets are
`id[:]`, and `uuids.FromBytes` makes a UUID of them.

### What it refuses

A read of a text that is no UUID's gives a `*SyntaxError`, which `errors.AsType` or `errors.As`
finds, and an option's refusal a `*ConstraintError`. Both are a `ParserError`, an interface that
these two types alone implement, so `errors.As` with a `ParserError` finds either, and a type switch
over one has a `default`: a later version may add a kind. A `*SyntaxError`'s `Reason` is one of
three, the same in every port of the project, and its `Index` counts bytes from the start of the
text given:

| `Reason` | What is wrong |
|---|---|
| `ReasonDigit` | a character that is no hexadecimal digit, where a digit belongs. A hyphen is one, as is a digit of another script |
| `ReasonSeparator` | a character that is no hyphen, at the 9th, 14th, 19th or 24th place |
| `ReasonLength` | every character is as the form requires, and there are fewer than 36, or more |

A minor version may add a reason; a caller that matches every reason keeps a default arm.

The characters are judged before the length, from the first. So `1-2-3-4-5` is refused for a digit
at index 1, a text that starts with a brace for a digit at index 0, and every byte before an index
is ASCII. A text of fewer than 36 characters is refused for its length at its end, and one of more
at index 36. At most 36 bytes are read to judge a text. A text refused for its length is counted
past them, in code points, by ltr8-unicode-units, so that the error states its length: a text of any
size costs a count, and no more, to refuse.

```go
_, err := uuids.Parse("urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
	fmt.Println(refusal.Reason, refusal.Index)
}
_, err = uuids.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf")
fmt.Println(err)
// Output:
// DIGIT 0
// uuids: text of 35 code points ends at index 35, before its 36th character
```

A read of a range of a larger text is a slice of it. Its index counts from the slice's start:

```go
line := "id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6;"
id, err := uuids.Parse(line[3:39])
fmt.Println(id, err)
_, err = uuids.Parse(line[3:40]) // An index counts from the slice's start.
if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
	fmt.Println(refusal.Reason, refusal.Index)
}
// Output:
// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
// LENGTH 36
```

`Valid` answers whether a text is a UUID's, and `FromBytes` refuses any number of octets but 16.
The language's conversion of a slice to an array panics for fewer and drops the rest of more, in
silence.

A caller who holds the text as bytes writes `uuids.Parse(string(octets))`. The conversion copies,
and 37 bytes of a long slice are enough to give every answer but the length that a refusal
states: `string(octets[:min(len(octets), 37)])`.

A message is for reading and may change, and the reason and the index are the contract. **A
refusal holds nothing of the input**, so an error and its message are safe to log. A `*SyntaxError`
holds a reason and an index, its message states the text's length in code points for
`ReasonLength`, and a `*ConstraintError` holds the option. A caller who shows its text quotes it
itself, and one who wants the UUID that a parser refused reads the text with `Parse`.

### The standard library's own reads

`uuid.Parse` reads more than the one text of RFC 9562: it takes braces, a `urn:uuid:` prefix and the
32 digits without hyphens too. So do `uuid.MustParse` and `UnmarshalText`, which `encoding/json`
calls, and `Rows.Scan` of `database/sql`, which reads a `string` into a `*uuid.UUID` with
`uuid.Parse`. It reads `[]byte` of 16 octets as the raw octets of the UUID, whatever they are, and
any other length with `UnmarshalText`. They are lax reads, and none of them is this library's.

`uuids.Parse` stands beside `uuid.Parse` for a caller who wants one text and no other, with the
reason and the index of a refusal. The two have one signature, so a name that lacks its `s` compiles
and takes the lax read. A caller who takes a UUID from a document, a header or a database is the one
to ask for it: scan a column into a `string`, and call `uuids.Parse` on it.

### Some variants and versions

A parser admits the UUIDs of the variants and versions that its options list, and refuses another
with a `*ConstraintError` that names the option. The zero `Parser` admits every UUID, and so is the
`Parser` beside an error of `NewParser`: **the error is not to be ignored**, since a `p, _ :=` of
options that admit nothing gives a parser that admits everything.

```go
parser, err := uuids.NewParser(uuids.ParserOptions{
	Variants: []uuids.Variant{uuids.VariantIETF},
	Versions: []int{4, 7},
})
if err != nil {
	panic(err)
}
_, err = parser.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
fmt.Println(err)
_, err = parser.Parse("c232ab00-9414-11ec-b3c8-9f6bdeced846") // A version 1.
if refusal, ok := errors.AsType[*uuids.ConstraintError](err); ok {
	fmt.Println(refusal.Constraint)
}
// Output:
// <nil>
// Versions
```

A list is a set, so a thing named twice admits what it would named once. An option that is `nil` is
not set. A list that is empty and not `nil` admits nothing, and `NewParser` refuses it, as it does
a variant that is none of the four, a version outside 0 to 15, and a list of versions beside a list
of variants that has no `IETF`, the one variant with a version. The parser holds none of the slices
given, so a change to one afterwards changes nothing.

### What the bits mean

| Read | Answers |
|---|---|
| `VariantOf(id)` | the `Variant`: `VariantNCSCompatible`, `VariantIETF`, `VariantMicrosoftCompatible` or `VariantReservedFuture` |
| `VersionOf(id)` | the version, 0 to 15 as the field holds it, and whether there is one: in `VariantIETF` alone |
| `TimestampField(id)` | the timestamp as RFC 9562 lays it out, in its own unit, and whether there is one |
| `TimeOf(id)` | the time exactly, a `time.Time` in UTC, and whether there is one |

The version and the time are answered in the IETF variant only. In another, the same bits are part
of a layout that RFC 9562 does not define. A time is answered for versions 1, 6 and 7. Versions 1
and 6 count intervals of 100 nanoseconds from 1582-10-15T00:00:00Z, and version 7 counts
milliseconds from 1970-01-01T00:00:00Z, read to the millisecond. `TimeOf(id)` is exact, and its
`UnixMilli` is the time in whole milliseconds, rounded toward the past, as the library chooses.
Its `UnixNano` is right from 1678 to 2262 alone and wraps outside them, and the JSON encoding of a
`time.Time` refuses a year past 9999, which a version 7 reaches: it goes to the year 10889.
Where RFC 9562 contradicts itself, the library follows its test vectors: for a version 1, the lowest
32 bits of the timestamp come first, and the first digit of the fourth group `0` to `7` is the
first variant, the Nil UUID's.

## Requirements

Go 1.27 or later, which is the first with the standard library's `uuid`, and one module besides:
[`ltr8.io/unicode-units`](https://github.com/ltr8-io/ltr8-unicode-units-go) 1.0.1, which counts the
code points a refusal states. Go reads it from its go-import tag, so a program or a build sets
`GOPRIVATE=github.com/ltr8-io/*,ltr8.io/*` to keep Go from asking a proxy or the checksum database
for any ltr8 module.

## Building

```sh
export GOPRIVATE='github.com/ltr8-io/*,ltr8.io/*'    # for every go command below
./scripts/fetch-references.sh    # the conformance suite the tests read, from the hub
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...         # where an int has 32 bits; it runs on x86 alone
```

## Issues and contributions

Every port of the project answers the same questions, and the ports agree on `MAJOR.MINOR`, and the
patch is each port's own: every port at one `MAJOR.MINOR` gives the same answers, but for the
[differences the hub lists](https://github.com/ltr8-io/ltr8-uuid/blob/main/docs/differences.md).

A problem with this library, or with the project, is reported at the hub's
[issues](https://github.com/ltr8-io/ltr8-uuid/issues), whichever port it concerns. Pull requests
are not accepted here: the ports must answer alike, so a change is made by the project across
every port at once, from an issue at the hub, which a pull request to one port cannot do. The
hub's [CONTRIBUTING.md](https://github.com/ltr8-io/ltr8-uuid/blob/main/CONTRIBUTING.md) gives the
policy in full.

## Origin

ltr8-uuid is written for [TSON](https://tson.io) (Typed Schema Object Notation), whose values
include UUIDs. It knows nothing of TSON and is useful without it.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
