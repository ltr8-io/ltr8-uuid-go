# Changelog

What each version of `ltr8.io/uuid` changed. Its `MAJOR.MINOR` is the project's, the same in every
port; its patch is this port's own.

## 1.1.0 - YYYY-MM-DD

The parser becomes a format, which reads and writes a UUID under one set of options, for
ltr8-io/ltr8-io-standards#99, as the Java port's `UuidFormat` does. Against 1.0.0 it removes
released names; each break is listed here.

What a caller of 1.0.0 loses:

- `Parse` and `Valid`; `NewParser`, `Parser` with its `Parse` and `Valid`, and `ParserOptions`.

What it gains:

- `Format`, used as a `*Format`: one immutable value that reads a UUID's text and writes one, made
  by `NewFormat` from `Options`: `Variants`, `Versions`, and `ReadRefusal` and `WriteRefusal`.
  `Standard` is the format of no option. `Variants()` and `Versions()` answer the sets that hold in
  a format, in a slice of their own.
- Its reads, each of a `string`, a range of one and a range of a `[]byte`: `Parse`, `ParseRange`
  and `ParseBytes`; `TryParse` and its two, which answer `false` and make no error where the read
  refuses; `ParseString` and its two, which answer the text as given, judged as `Parse` judges it,
  and `TryParseString` and its two; and `Valid`, `ValidRange` and `ValidBytes`. An index of a range
  counts from the start of the text given. A read of octets judges them where they are.
- `ParseValue`, `ParseValueRange` and `ParseValueBytes`, and a `TryParseValue` of each: a value of
  the caller's made of the UUID's two halves, as `uint64`, by a function called only once the text
  and the options are judged.
- Its writes, which append to a `[]byte`: `Append` of a `uuid.UUID`, `AppendHalves` of the two
  halves and `AppendString` of a text, with `Writable`, `WritableHalves` and `WritableString`. A
  UUID is written in lower case, and a text as it was given. What a format writes its read reads
  back as the same UUID, and what its read would refuse of the text it would write the write
  refuses alike. A refused write answers the destination as it was.
- `ReadRefusal` and `WriteRefusal`, interfaces whose methods make the error a refused read or write
  returns, each handed the format: a read's `Syntax` and `Constraint` the very string the read was
  given and its range, a write's the text written, and each `Constraint` the option, the UUID's
  variant and the four bits of its version field. A nil one is the library's errors. A refusal
  that answers a nil error panics.

What it must change:

- Each removed call becomes a call on a format, and the README's table, From 1.0.0, gives the one
  for each. The format beside an error of `NewFormat` is nil, where the `Parser` beside one was the
  zero one, which admitted every UUID. The zero `Format` panics where it is used.
- A read of a range is `ParseRange` or `ParseBytes`, whose index counts from the start of the text
  given, where an index of a slice counted from the slice's start.
- A `*SyntaxError` of a read of a range for `ReasonLength` states the length of the range in code
  points, and its index in the text given. A `*SyntaxError` that a caller makes states its length
  from its index, as 1.0.0's did.
- `ConstraintError` and `ParserError` are the refusals of a write as well as of a read, under
  their names of 1.0.0.

No answer of a read changed: every text is read or refused as 1.0.0 read or refused it, for the
same reason at the same index.

A format reads and writes one of three forms of a UUID's text, by the option `Form`
(ltr8-io/ltr8-uuid#62):

- `Form`, a named type whose zero value is `FormHyphenated`, RFC 9562's 36 characters, which a
  format reads and writes where `Options.Form` is not set; `FormCompact`, the 32 digits with no
  hyphen; and `FormBraced`, the 36 characters inside `{` and `}`. `StandardCompact` and
  `StandardBraced` are the formats of no option but the form, and `Format.Form` answers the form
  in force. `NewFormat` refuses a `Form` that is none of the three.
- Each form reads its own text alone, a digit in either case, and writes it in lower case. Every
  read, check and write of a format takes its form: a write of a UUID or of its halves writes the
  form's text, and a caller's write refusal is handed it. A UUID's own text, `id.String()`, is the
  standard library's under every form.
- No reason is added. `ReasonSeparator` is widened to a character other than the form's own in a
  place that holds no digit: under `FormBraced`, `{` at 0 and `}` at 37 as well as the hyphens.
  `ReasonLength` is at the end of a text shorter than its form, and at 36, 32 or 38 of a longer
  one. `FormCompact` never refuses for `ReasonSeparator`.
- A format of no form reads, writes and refuses every text as before.

The suite's pin moves to the hub's `main`, at version 3 of the case format, asked by `hubsuite/`,
with the formats `uuid-compact` and `uuid-braced` beside `uuid`.

## 1.0.0 - 2026-12-17

The first release: RFC 9562's UUID for Go. It reads, writes and inspects a UUID, and makes none
([ltr8-io/ltr8-uuid#25](https://github.com/ltr8-io/ltr8-uuid/issues/25)).

- A UUID is the standard library's `uuid.UUID`. The package `uuids` reads its one text of 36
  characters strictly with `Parse` and `Valid`, and refuses braces, a `urn:uuid:` prefix and the
  form without hyphens. `FromBytes` makes a UUID of 16 octets and refuses any other number.
- `VariantOf` answers the variant, `VersionOf` the version in the IETF variant alone, and
  `TimestampField` and `TimeOf` the time of a version 1, 6 or 7.
- `NewParser` makes a `Parser` that admits only the variants and versions a caller lists, and
  refuses another UUID with a `*ConstraintError` that names the option.
- A text that is no UUID's is refused with a `*SyntaxError`, whose `Reason`, `ReasonLength`,
  `ReasonSeparator` or `ReasonDigit`, and `Index` are the same in every port of the project. Both
  kinds are a `ParserError`, an interface that they alone implement, the target of `errors.As` for
  either. A later version may add a kind, so a type switch over one has a `default`
  ([ltr8-io/ltr8-uuid#45](https://github.com/ltr8-io/ltr8-uuid/issues/45)).
- A refusal holds nothing of the input, and is safe to log: a reason and an index, or the option.
  A `*SyntaxError` for `ReasonLength` states the text's length in code points, each ill-formed
  subpart of UTF-8 one ([ltr8-io/ltr8-uuid#35](https://github.com/ltr8-io/ltr8-uuid/issues/35)).

It needs Go 1.27 or later, and depends on `ltr8.io/unicode-units` 1.0.1, which counts that length
([ltr8-io/ltr8-uuid#32](https://github.com/ltr8-io/ltr8-uuid/issues/32)).
