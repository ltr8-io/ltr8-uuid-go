package uuids

import (
	"fmt"
	"uuid"

	units "ltr8.io/unicode-units"
)

// textLength is the length of RFC 9562's text, which bounds how much of any text is read.
const textLength = 36

// scan reads text, and answers the UUID or the reason and the index of the refusal. It reads at
// most the first 36 bytes and the length of the text, so a long text costs no more than a short
// one, and it allocates nothing.
func scan(text string) (id uuid.UUID, reason Reason, index int) {
	n := min(len(text), textLength)
	digit := 0 // The digits read, which are two to an octet.
	for i := range n {
		c := text[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return uuid.UUID{}, ReasonSeparator, i
			}
			continue
		}
		var v byte
		switch {
		case '0' <= c && c <= '9':
			v = c - '0'
		case 'a' <= c && c <= 'f':
			v = c - 'a' + 10
		case 'A' <= c && c <= 'F':
			v = c - 'A' + 10
		default:
			return uuid.UUID{}, ReasonDigit, i
		}
		id[digit/2] |= v << (4 * uint(1-digit%2))
		digit++
	}
	if len(text) != textLength {
		return uuid.UUID{}, ReasonLength, n
	}
	return id, "", 0
}

// Parse reads text as RFC 9562's form of a UUID: 36 characters, the groups of 8, 4, 4, 4 and 12
// hexadecimal digits parted by single hyphens, the digits in either case. It reads nothing else:
// no braces, no "urn:uuid:" prefix, no form without hyphens, no space before or after, no digit of
// another script.
//
// A text that is refused gives a [*SyntaxError], and the UUID beside it is the zero value. At most
// 36 bytes are read to judge a text, and the length. A text refused for its length is counted in
// code points, by ltr8-unicode-units, for the error to state.
func Parse(text string) (uuid.UUID, error) {
	id, reason, index := scan(text)
	if reason != "" {
		length := 0
		if reason == ReasonLength {
			// Every byte before the index is ASCII, so a short text is its own count, and a long
			// one is counted by ltr8-unicode-units, one for each ill-formed subpart.
			length = units.CodePointsInString(text)
		}
		return uuid.UUID{}, &SyntaxError{Reason: reason, Index: index, length: length}
	}
	return id, nil
}

// Valid reports whether text is a UUID's, as [Parse] reads it.
func Valid(text string) bool {
	_, reason, _ := scan(text)
	return reason == ""
}

// FromBytes makes a UUID of its 16 octets, the first the most significant. It refuses any other
// number of octets and drops none, where the language's conversion of a slice to an array panics
// for fewer than 16 and silently drops the 17th and the rest.
func FromBytes(octets []byte) (uuid.UUID, error) {
	if len(octets) != len(uuid.UUID{}) {
		return uuid.UUID{}, fmt.Errorf("uuids: %d octets, and a UUID has %d",
			len(octets), len(uuid.UUID{}))
	}
	return uuid.UUID(octets), nil
}
