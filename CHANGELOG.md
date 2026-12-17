# Changelog

What each version of `ltr8.io/uuid` changed. Its `MAJOR.MINOR` is the project's, the same in every
port; its patch is this port's own.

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
