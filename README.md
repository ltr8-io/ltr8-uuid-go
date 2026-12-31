# ltr8-uuid-go

`uuids` is a Go package that reads, writes and inspects a UUID, the Universally Unique Identifier of
[RFC 9562](https://www.rfc-editor.org/rfc/rfc9562): a value of 128 bits, written as 32 hexadecimal
digits in five groups. It reads the text of the RFC strictly, or by a format's form the 32 digits
alone or the RFC's text inside braces, tells a caller why and where a text is refused, answers the
variant, the version and the time of a UUID, and holds a format's reads and writes to the variants
and versions a caller lists. It makes no UUID: it has no clock, no source of randomness and no hash.

A UUID is the standard library's `uuid.UUID`, which came with Go 1.27. The package defines no type
for one, and adds what that type lacks as functions over it. The packages are named apart, `uuid`
and `uuids`, so one file imports both.

It is the Go port of the ltr8-uuid project, one library in several languages, whose hub is
[ltr8-io/ltr8-uuid](https://github.com/ltr8-io/ltr8-uuid). This port's page is
https://ltr8.io/uuid/go, and the documentation of the ltr8 libraries is published at
https://ltr8.io.

```
go get ltr8.io/uuid@v1.1.0
```

## Use

The package's name is `uuids`, and its import path ends in another, so the import names it:

```
import uuids "ltr8.io/uuid"
```

A **format** reads a text to a UUID and writes a UUID as text, under the options it was made of.
It is immutable and safe for any number of goroutines. `uuids.Standard` is the format of no
option, which reads and writes every UUID in RFC 9562's text, `uuids.StandardCompact` and
`uuids.StandardBraced` those of the two other forms, and `uuids.NewFormat` makes one of other
options.

A read gives the standard library's UUID and an error. Beside an error the UUID is the zero value:

```go
id, err := uuids.Standard.Parse("017F22E2-79B0-7CC3-98C4-DC0C0C07398F")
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
unsigned numbers, the order of section 6.11. Its octets are `id[:]`, and `uuids.FromBytes` makes a
UUID of them.

### The forms

A format reads and writes one form of the text, its `Form`, and refuses every other:

| `Form` | The text | Length |
|---|---|---:|
| `FormHyphenated`, the zero `Form` | RFC 9562's, section 4: groups of 8, 4, 4, 4 and 12 hexadecimal digits parted by hyphens, `f81d4fae-7dec-11d0-a765-00a0c91e6bf6` | 36 |
| `FormCompact` | its 32 digits with no hyphen, `f81d4fae7dec11d0a76500a0c91e6bf6` | 32 |
| `FormBraced` | its 36 characters inside `{` and `}`, the curly braced GUID string of [MS-DTYP] section 2.3.4.3, `{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}` | 38 |

Each form reads a digit in either case and writes lower case. A text of one form is refused by a
format of each other, as any character out of place is: the compact text by `Standard` for a hyphen
at index 8, the hyphenated by `StandardCompact` for a digit at 8, and either by `StandardBraced`
for its opening brace at 0. The value is the same `uuid.UUID` whatever the form read, and its own
text, `id.String()`, is the standard library's, the 36 characters in lower case, under every form.

```go
id := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
for _, f := range []*uuids.Format{uuids.Standard, uuids.StandardCompact, uuids.StandardBraced} {
	text, _ := f.Append(nil, id)
	back, err := f.Parse(strings.ToUpper(string(text)))
	fmt.Printf("%s %v %v\n", text, back == id, err)
}
_, err := uuids.StandardBraced.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
fmt.Println(err)
_, err = uuids.StandardCompact.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
fmt.Println(err)
_, err = uuids.StandardBraced.Parse("{f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
fmt.Println(err)
_, err = uuids.NewFormat(uuids.Options{Form: 3})
fmt.Println(err)
// Output:
// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 true <nil>
// f81d4fae7dec11d0a76500a0c91e6bf6 true <nil>
// {f81d4fae-7dec-11d0-a765-00a0c91e6bf6} true <nil>
// uuids: no opening brace at index 0
// uuids: no hexadecimal digit at index 8
// uuids: text of 37 code points ends at index 37, before its 38th character
// uuids: Form is 3, which is no form
```

### The reads

Each read takes a whole `string`, a range of one, or a range of a `[]byte`:

| Read | Of a `string` | Of a range | Of octets | Answers |
|---|---|---|---|---|
| the UUID | `Parse(text)` | `ParseRange(text, from, to)` | `ParseBytes(octets, from, to)` | a `uuid.UUID` and an error |
| quietly | `TryParse` | `TryParseRange` | `TryParseBytes` | a `uuid.UUID` and `false` where the read refuses, and no error |
| the text | `ParseString` | `ParseStringRange` | `ParseStringBytes` | the text as it was given, judged as `Parse` judges it |
| the text quietly | `TryParseString` | `TryParseStringRange` | `TryParseStringBytes` | the same, and `false` |
| a check | `Valid` | `ValidRange` | `ValidBytes` | whether the read takes the text |
| a value of the caller's | `ParseValue(f, text, of)` | `ParseValueRange` | `ParseValueBytes` | what `of(most, least)` makes of the two halves, and an error; and a `TryParseValue` of each |

A range is the bytes `text[from:to]`, judged where they are, and an index counts from the start of
the text given, not from the range's. A range out of the text panics, as a slice expression does,
and `ParseBytes` judges it against the length of the octets and not their capacity. A read of
octets copies none of them to judge them: `ParseStringBytes` makes the one string it answers.

```go
line := "id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6;"
id, err := uuids.Standard.ParseRange(line, 3, 39)
fmt.Println(id, err)
_, err = uuids.Standard.ParseRange(line, 3, 40) // An index counts from the start of line.
if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
	fmt.Println(refusal.Reason, refusal.Index)
}
octets := []byte(line)
id, err = uuids.Standard.ParseBytes(octets, 3, 39)
fmt.Println(id, err)
// Output:
// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
// LENGTH 39
// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
```

A value function is called once, after the text and the options are judged, with the UUID's first
64 bits and its last as `uint64`, and never for a text refused. A nil one panics.

```go
k, err := uuids.ParseValue(uuids.Standard, "017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
	func(most, least uint64) key { return key{most, least} })
fmt.Printf("%#x %#x %v\n", k.high, k.low, err)
dst, err := uuids.Standard.AppendHalves(nil, k.high, k.low)
fmt.Printf("%s %v\n", dst, err)
// Output:
// 0x17f22e279b07cc3 0x98c4dc0c0c07398f <nil>
// 017f22e2-79b0-7cc3-98c4-dc0c0c07398f <nil>
```

### What it refuses

A read of a text that is no UUID's gives a `*SyntaxError`, which `errors.AsType` or `errors.As`
finds, and an option's refusal a `*ConstraintError`. Both are a `ParserError`, an interface that
these two types alone implement, so `errors.As` with a `ParserError` finds either, and a type switch
over one has a `default`: a later version may add a kind. A `*SyntaxError`'s `Reason` is one of
three, the same in every port of the project, and its `Index` counts bytes from the start of the
text given:

| `Reason` | What is wrong |
|---|---|
| `ReasonDigit` | a character that is no hexadecimal digit, where a digit belongs. A hyphen or a brace is one, as is a digit of another script |
| `ReasonSeparator` | a character that is not the form's own, where the form holds no digit: no hyphen at the 9th, 14th, 19th or 24th place of `FormHyphenated`; and in `FormBraced` no `{` at the first, no hyphen at the 10th, 15th, 20th or 25th, and no `}` at the 38th. Every place of `FormCompact` holds a digit, so it never refuses for this |
| `ReasonLength` | every character is as the form requires, and there are fewer than the form's length, 36, 32 or 38, or more |

A minor version may add a reason; a caller that matches every reason keeps a default arm.

The characters are judged before the length, from the first. So `1-2-3-4-5` is refused for a digit
at index 1, a text that starts with a brace for a digit at index 0 by `Standard`, and every byte of
the range before an index is ASCII. A text shorter than its form is refused for its length at its
end, and a longer one at the form's length: 36, 32 or 38. So a braced text whose closing brace is
missing is refused for its length at 37, and one with another character there for a separator at
37. At most the form's length is read to judge a text. The library's own error
of a text refused for its length counts it past them, in code points, by ltr8-unicode-units, so that
the error states its length: a text of any size costs a count, and no more, to refuse. A check, a
quiet read and a caller's refusal count nothing.

```go
_, err := uuids.Standard.Parse("urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
	fmt.Println(refusal.Reason, refusal.Index)
}
_, err = uuids.Standard.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf")
fmt.Println(err)
// Output:
// DIGIT 0
// uuids: text of 35 code points ends at index 35, before its 36th character
```

`FromBytes` refuses any number of octets but 16. The language's conversion of a slice to an array
panics for fewer and drops the rest of more, in silence.

A message is for reading and may change, and the reason and the index are the contract. **A
refusal holds nothing of the input**, so an error and its message are safe to log. A `*SyntaxError`
holds a reason and an index, its message states the length in code points of the text or the range
for `ReasonLength`, and a `*ConstraintError` holds the option. A caller who shows its text quotes it
itself, or makes a refusal of its own (A caller's own refusal), and one who wants the UUID that a
format refused reads the text with `Standard.Parse`.

### The writes

A format writes by appending to the caller's `[]byte`, as Go's own writers do, and answers the
longer slice:

| Write | Of | Its check |
|---|---|---|
| `Append(dst, id)` | a `uuid.UUID` | `Writable(id)` |
| `AppendHalves(dst, most, least)` | the two halves of a caller's own value, as a value function is handed them | `WritableHalves(most, least)` |
| `AppendString(dst, text)` | a text, as it is, where `ParseString` reads it | `WritableString(text)` |

A UUID is written in the format's form in lower case, the standard library's spelling and RFC
9562's recommendation.
`AppendString` writes the text as it was given, in the case it was given, where the format's read
takes it, and refuses it with the read's reason and index where the read refuses it.

```go
id := uuid.MustParse("F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6")
dst, err := uuids.Standard.Append([]byte("id="), id)
fmt.Printf("%s %v\n", dst, err)
dst, err = uuids.Standard.AppendString(nil, "F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6")
fmt.Printf("%s %v\n", dst, err)
_, err = uuids.Standard.AppendString(nil, "{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}")
fmt.Println(err)
// Output:
// id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
// F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6 <nil>
// uuids: no hexadecimal digit at index 0
```

**What a format writes, its read reads back as the same UUID, and what its read would refuse of
the text it would write, the write refuses**, with the same constraint. Every UUID has a text, so a
write of a value is refused by an option alone: `Standard` writes every UUID, the Nil and the Max
among them, and the zero `uuid.UUID` is the Nil UUID. A refused write answers `dst` as it was, and
writes nothing past its length either. The checks answer what the writes would, and make nothing.

To a `bytes.Buffer`, `buf.Write(f.Append(buf.AvailableBuffer(), id))` copies nothing. There is no
write to an `io.Writer`: a write to one may fail half done, and a refused write writes nothing.

### The standard library's own reads

`uuid.Parse` reads more than the one text of RFC 9562: it takes braces, a `urn:uuid:` prefix and the
32 digits without hyphens too. So do `uuid.MustParse` and `UnmarshalText`, which `encoding/json`
calls, and `Rows.Scan` of `database/sql`, which reads a `string` into a `*uuid.UUID` with
`uuid.Parse`. It reads `[]byte` of 16 octets as the raw octets of the UUID, whatever they are, and
any other length with `UnmarshalText`. They are lax reads, and none of them is this library's.

`uuids.Standard.Parse` stands beside `uuid.Parse` for a caller who wants one text and no other, as
`StandardCompact` and `StandardBraced` do for the other two,
with the reason and the index of a refusal. A caller who takes a UUID from a document, a header or a
database is the one to ask for it: scan a column into a `string`, and read it with a format.

### Options

| Field of `Options` | Where it is not set | What it is |
|---|---|---|
| `Form` | `FormHyphenated` | the text a format reads and writes, `FormHyphenated`, `FormCompact` or `FormBraced` (The forms) |
| `Variants` | every variant | the variants a format reads and writes, a `[]Variant` |
| `Versions` | every version | the versions of the IETF variant it reads and writes, a `[]int` of 0 to 15 |
| `ReadRefusal` | the library's errors | what makes the error of a refused read |
| `WriteRefusal` | the library's errors | what makes the error of a refused write |

A format admits the UUIDs of the variants and versions that its options list, and refuses another
with a `*ConstraintError` that names the option, `Variants` or `Versions`, the variants judged
first. A UUID of the IETF variant has a version, and one of another variant has none, so `Versions`
refuses every UUID of another variant.

```go
format, err := uuids.NewFormat(uuids.Options{
	Variants: []uuids.Variant{uuids.VariantIETF},
	Versions: []int{4, 7},
})
if err != nil {
	panic(err)
}
_, err = format.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
fmt.Println(err)
_, err = format.Parse("c232ab00-9414-11ec-b3c8-9f6bdeced846") // A version 1.
if refusal, ok := errors.AsType[*uuids.ConstraintError](err); ok {
	fmt.Println(refusal.Constraint)
}
dst, err := format.Append([]byte("id="), uuid.Nil())
fmt.Printf("%s %v\n", dst, err)
// Output:
// <nil>
// Versions
// id= uuids: the UUID is refused by Variants
```

A list is a set, so a thing named twice admits what it would named once. An option that is `nil` is
not set. A list that is empty and not `nil` admits nothing, and `NewFormat` refuses it, as it does
a `Form` that is none of the three, a variant that is none of the four, a version outside 0 to 15,
and a list of versions beside a list of variants that has no `IETF`, the one variant with a
version. **The error is not to be ignored**: the `*Format` beside it is nil. A format holds none of
the slices given, so a change to one afterwards changes nothing. Its accessors answer what holds in
it: `Form()` the form, and `Variants()` and `Versions()` the set and whether the option is set, the
variants in the order of RFC 9562's Table 1 and the versions ascending, in a slice of their own, so
a format made again from them reads and writes as it does. The zero `Format` is none that a caller
made, and panics where it is used.

### A caller's own refusal

A format made with a `ReadRefusal` or a `WriteRefusal` returns the error that it answers, as it
is, where a read or a write refuses, and makes none of the library's. Each method is handed what
was read or written, then the format that refused, then why:

| Method | Reached by | Handed | A caller does with it |
|---|---|---|---|
| `ReadRefusal.Syntax(text, from, to, f, reason, index)` | every read of a text that is no UUID's | the very string the read was given, the same string, and the range; the index into it | says what was wrong and where, quoting the caller's own text |
| `ReadRefusal.Constraint(text, from, to, f, constraint, variant, version)` | every read of a UUID an option refuses | the same, the option, the UUID's variant and the four bits of its version field | says which UUID the field holds and what it may hold |
| `WriteRefusal.Syntax(text, f, reason, index)` | `AppendString` of a text the read refuses | the caller's own string | as the read's |
| `WriteRefusal.Constraint(text, f, constraint, variant, version)` | every write of a UUID an option refuses | the caller's own string of `AppendString`, or the text `Append` and `AppendHalves` would have written, in the format's form, made for the call alone | as the read's |

The version bits are those of the field whatever the variant, as RFC 9562 lays the field out in
the IETF variant; `VersionOf` answers whether they are a version. A read of octets hands its refusal
the array up to the range's end as a new string, made for the call alone, whose every byte is the
array's, so that an index into it is one into the array. A method is called only where a read or a
write refuses: never by a `TryParse`, a check, or a read or a write that succeeds. Each answers an
error and never a value; a nil error panics. The library's own errors are what a format of a nil
refusal returns, and a caller that answers some kinds itself makes the library's for the rest,
`&uuids.ConstraintError{Constraint: constraint}`, since their fields are exported.

```go
// errField is a caller's own error, which names the field the text was read for.
type errField struct{ field string }

func (e errField) Error() string { return "the field " + e.field + " is no UUID" }

// fieldRefusal is a caller's own refusal of a read.
type fieldRefusal struct{ field string }

func (r fieldRefusal) Syntax(text string, from, to int, f *uuids.Format, reason uuids.Reason,
	index int) error {
	return errField{r.field}
}

func (r fieldRefusal) Constraint(text string, from, to int, f *uuids.Format,
	constraint uuids.Constraint, variant uuids.Variant, version int) error {
	return fmt.Errorf("the field %s is a UUID of %s, version bits %d, and %s refuses it",
		r.field, variant, version, constraint)
}
```

```go
format, err := uuids.NewFormat(uuids.Options{
	Versions:    []int{7},
	ReadRefusal: fieldRefusal{"order"},
})
if err != nil {
	panic(err)
}
_, err = format.Parse("not a UUID")
fmt.Println(err, errors.As(err, new(errField)))
_, err = format.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
fmt.Println(err)
// Output:
// the field order is no UUID true
// the field order is a UUID of IETF, version bits 4, and Versions refuses it
```

### Binding one read and one write

A method value is a function: `f.Parse` is a `func(string) (uuid.UUID, error)`, `f.ParseRange` a
`func(string, int, int) (uuid.UUID, error)` and `f.Append` a `func([]byte, uuid.UUID) ([]byte,
error)`, and of a `string` there are `f.ParseString`, `f.ParseStringRange` and `f.AppendString`. A
format has one read of each of those shapes and one write for each type, so a caller that binds a
field's type finds them by signature. A caller's own type binds through a value function closed
over when the binding is made and `AppendHalves`. The test `tie/tie_test.go` binds so.

### From 1.0.0

| 1.0.0 | Now |
|---|---|
| `Parse(text)` | `Standard.Parse(text)` |
| `Valid(text)` | `Standard.Valid(text)` |
| `NewParser(ParserOptions{...})` | `NewFormat(Options{...})` |
| `Parser`, `parser.Parse`, `parser.Valid` | `*Format`, `f.Parse`, `f.Valid` |
| `ParserOptions` | `Options` |
| `Parse(text[from:to])`, whose index counts from `from` | `Standard.ParseRange(text, from, to)`, whose index counts from 0 |
| `Parse(string(octets))` | `Standard.ParseBytes(octets, 0, len(octets))`, which copies nothing |
| `id.String()`, which no option judges | `f.Append(dst, id)`, held to the format's options |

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
code points a refusal states.

## Building

```sh
./scripts/fetch-references.sh    # the hub's conformance suite and its tools, at the pinned commit
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 30s -fuzzminimizetime 10x .
go test -race -run 'TestAFormatIsSafeForConcurrentUse' .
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

## Cost

A read and a write make nothing. What allocates, as `TestNoReadAllocatesWhereItNeedNot` and
`TestARefusalOverALongTextAllocatesOnce` count it, is the same under every form:

| Call | Allocations |
|---|---|
| every read, quiet read and check, of a text read and of one refused | none, but the error of a refusal |
| `ParseStringBytes` and `TryParseStringBytes` of a UUID | the string answered, once |
| a refusal of the library's | the error, once |
| a refusal through a caller's refusal that answers a held error | none, but the string of a read of octets, of the array to the range's end, and the text `Append` and `AppendHalves` would have written |
| `Append`, `AppendHalves` and `AppendString`, into a buffer that holds what they write | none |

## Origin

ltr8-uuid is written for [TSON](https://tson.io) (Typed Schema Object Notation), whose values
include UUIDs. It knows nothing of TSON and is useful without it.

This port is written from [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562) and the hub's
documents: the surface of every port in
[`docs/surface.md`](https://github.com/ltr8-io/ltr8-uuid/blob/main/docs/surface.md), the answers
where the standard leaves a choice in
[`docs/answers.md`](https://github.com/ltr8-io/ltr8-uuid/blob/main/docs/answers.md), and where the
ports differ in
[`docs/differences.md`](https://github.com/ltr8-io/ltr8-uuid/blob/main/docs/differences.md). It is
held to the hub's conformance suite,
[`conformance/cases`](https://github.com/ltr8-io/ltr8-uuid/tree/main/conformance/cases), which its
tests read.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
