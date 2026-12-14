# Changelog

What each version of `github.com/ltr8-io/ltr8-uuid-go` changed. The versions are the project's, the
same in every port.

## Unreleased

- Added: the first implementation of RFC 9562's UUID for Go (`Refs ltr8-io/ltr8-uuid#25`). A UUID is
  the standard library's `uuid.UUID`. The package `uuids` reads its one text of 36 characters
  strictly, and refuses braces, a `urn:uuid:` prefix and the form without hyphens, with a reason and
  an index. It makes a UUID of its 16 octets, answers its variant, its version in the IETF variant,
  and the time of a version 1, 6 or 7, and holds a parser to the variants and versions a caller
  lists. It makes no UUID.
