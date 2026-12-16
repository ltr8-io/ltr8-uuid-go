# Changelog

What each version of `ltr8.io/uuid` changed. Its `MAJOR.MINOR` is the project's, the same in every
port; its patch is this port's own.

## Unreleased

- Changed: `*ParseError` is `*SyntaxError`, and `ParserError` is the interface of a refusal of a
  read, implemented by `*SyntaxError` and `*ConstraintError` alone, the target of `errors.As` for
  either (Refs ltr8-io/ltr8-uuid#45). The library has no limit and no length option, so its
  `*ConstraintError` has no `Bound`. The conformance suite is pinned to the hub's `main` of
  2026-12-16.
- Changed: the module depends on `ltr8.io/unicode-units` 1.0.0, the ltr8 library for text's units
  (Refs ltr8-io/ltr8-uuid#32). A `*SyntaxError` for `ReasonLength` states the text's length in
  code points, counted by it, each ill-formed subpart of UTF-8 one. The error has no field for it. A
  text of any size now costs a count to refuse for its length, where it cost the same as a short
  one.
- Changed: a refusal holds nothing of the input (Refs ltr8-io/ltr8-uuid#35). `ConstraintError`
  has no `UUID`, and its message never had one: a caller who wants the UUID reads the text with
  `Parse`. A caller who shows its text quotes it itself.

- Added: the first implementation of RFC 9562's UUID for Go (Refs ltr8-io/ltr8-uuid#25). A UUID is
  the standard library's `uuid.UUID`. The package `uuids` reads its one text of 36 characters
  strictly, and refuses braces, a `urn:uuid:` prefix and the form without hyphens, with a reason and
  an index. It makes a UUID of its 16 octets, answers its variant, its version in the IETF variant,
  and the time of a version 1, 6 or 7, and holds a parser to the variants and versions a caller
  lists. It makes no UUID.
