package uuids

import (
	"fmt"
	"strconv"
	"uuid"

	units "ltr8.io/unicode-units"
)

// textLength is the length of RFC 9562's text, and maxLength that of the longest form, the braced,
// which bounds how much of any text is read.
const (
	textLength = 36
	maxLength  = 38
)

// A layout is a form's text place by place: its length, and at each place the one character it
// takes, or 0 where it takes a digit.
type layout struct {
	form   Form
	size   int
	places [maxLength]byte
}

// layouts are the forms' layouts, by the Form.
var layouts = [...]layout{
	FormHyphenated: newLayout(FormHyphenated),
	FormCompact:    newLayout(FormCompact),
	FormBraced:     newLayout(FormBraced),
}

func newLayout(form Form) layout {
	l := layout{form: form}
	hyphens, braces := form != FormCompact, form == FormBraced
	if braces {
		l.places[l.size] = '{'
		l.size++
	}
	for group, digits := range [...]int{8, 4, 4, 4, 12} {
		if hyphens && group > 0 {
			l.places[l.size] = '-'
			l.size++
		}
		l.size += digits
	}
	if braces {
		l.places[l.size] = '}'
		l.size++
	}
	return l
}

// A text is what a read judges: a string, or octets judged where they are. Each octet is judged
// alone, so the two are read alike.
type text interface{ string | []byte }

// scan reads text in the form of l, and answers the UUID or the reason and the index of the
// refusal. It reads at most the first l.size bytes and the length of the text, so a long text costs
// no more than a short one, and it allocates nothing.
func scan[T text](text T, l *layout) (id uuid.UUID, reason Reason, index int) {
	n := min(len(text), l.size)
	digit := 0 // The digits read, which are two to an octet.
	for i := range n {
		c := text[i]
		if want := l.places[i]; want != 0 {
			if c != want {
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
	if len(text) != l.size {
		return uuid.UUID{}, ReasonLength, n
	}
	return id, "", 0
}

// part answers text[from:to], and panics where the range is out of the text: from below 0, to
// below from, or to past len(text). A []byte slice expression checks to against the capacity and
// not the length, so the check is made here, for a string and a []byte alike, before any octet is
// read: a read never reaches octets past the length that the caller passed.
func part[T text](text T, from, to int) T {
	if from < 0 || to < from || to > len(text) {
		panic("uuids: the range [" + strconv.Itoa(from) + ":" + strconv.Itoa(to) +
			"] is out of a text of " + strconv.Itoa(len(text)) + " bytes")
	}
	return text[from:to]
}

// codePoints counts the code points of a text, each ill-formed subpart of UTF-8 one, as
// ltr8-unicode-units counts them.
func codePoints[T text](text T) int {
	if s, ok := any(text).(string); ok {
		return units.CodePointsInString(s)
	}
	return units.CodePoints(any(text).([]byte))
}

// stringOf answers text as a string: a string as it is, and octets copied.
func stringOf[T text](text T) string {
	if s, ok := any(text).(string); ok {
		return s
	}
	return string(any(text).([]byte))
}

// syntaxError is the library's refusal of text, the part read in the form of l, for the reason at
// index into it; from is where the part starts in the text given, which the index counts from. A
// text refused for its length is counted in code points, by ltr8-unicode-units, for the error to
// state.
func syntaxError[T text](text T, l *layout, from int, reason Reason, index int) *SyntaxError {
	e := &SyntaxError{Reason: reason, Index: from + index, form: l.form}
	switch reason {
	case ReasonLength:
		// Every byte before the end of a short text is ASCII, so a short text is its own count,
		// and a long one is counted, one for each ill-formed subpart.
		e.length, e.counted = codePoints(text), true
	case ReasonSeparator:
		e.opening, e.closing = l.places[index] == '{', l.places[index] == '}'
	}
	return e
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
