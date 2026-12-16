// Package uuids reads, writes and inspects a UUID, RFC 9562's, and makes none.
//
// A UUID is the standard library's [uuid.UUID], and the package defines no type for one. It reads
// the one text of RFC 9562 itself: 36 characters, the groups of 8, 4, 4, 4 and 12 hexadecimal
// digits parted by hyphens. [uuid.Parse] reads braces, a "urn:uuid:" prefix and the 32 digits
// without hyphens too, so it is no stand-in. A text is written by [uuid.UUID.String], and ordered
// by [uuid.UUID.Compare], which are the standard library's.
//
// [Parse] refuses with a [*SyntaxError]. A [Parser] made from [ParserOptions] admits the UUIDs of
// some variants and versions alone, and refuses another with a [*ConstraintError]. [VariantOf],
// [VersionOf], [TimestampField] and [TimeOf] say what the bits of a UUID mean.
//
// The package's name, uuids, differs from the standard library's, uuid, so that one file imports
// both. [uuid.Parse] and [Parse] share a signature, so a name that lacks its "s" compiles and reads
// more than RFC 9562's text.
//
// This is the Go port of ltr8-uuid, a library that answers alike in several languages:
// https://github.com/ltr8-io/ltr8-uuid.
package uuids
