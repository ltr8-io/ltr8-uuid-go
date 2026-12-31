// Package uuids reads, writes and inspects a UUID, RFC 9562's, and makes none.
//
// A UUID is the standard library's [uuid.UUID], and the package defines no type for one. A [Format]
// reads one text of a UUID itself, its [Form], and writes it in lower case: by default RFC 9562's,
// 36 characters, the groups of 8, 4, 4, 4 and 12 hexadecimal digits parted by hyphens; or the 32
// digits alone, [FormCompact]; or those 36 characters inside braces, [FormBraced]. [uuid.Parse]
// reads each of them, and a "urn:uuid:" prefix too, so it is no stand-in. A UUID is ordered by
// [uuid.UUID.Compare], the standard library's.
//
// [Standard] is the format of no option, [StandardCompact] and [StandardBraced] those of no option
// but the form, and [NewFormat] makes one of [Options]: the form, the variants and versions it
// admits, and a caller's own refusals. A format's reads are Parse, TryParse,
// ParseString, TryParseString and Valid, each of a string, a range of one, and a range of octets,
// and [ParseValue] and its forms, which hand a caller's function the UUID's two halves. Its writes
// append to a []byte: Append of a UUID, AppendHalves of its halves and AppendString of a text, each
// with its Writable. A text that is no UUID's is refused with a [*SyntaxError], and a UUID that the
// options do not admit with a [*ConstraintError]. [VariantOf], [VersionOf], [TimestampField] and
// [TimeOf] say what the bits of a UUID mean.
//
// The package's name, uuids, differs from the standard library's, uuid, so that one file imports
// both.
//
// This is the Go port of ltr8-uuid, a library that answers alike in several languages:
// https://github.com/ltr8-io/ltr8-uuid.
package uuids
