package uuids

import "fmt"

// A Reason is why a text is refused. The reasons are the same in every port of the library, and
// their text is the suite's. A later version may add one, so a switch over a Reason has a default.
type Reason string

const (
	// ReasonLength: every character up to the form's last is as the form requires, and the text has
	// fewer than the form's length or more: 36, 32 or 38. The index is the end of a short text, and
	// the form's length, its next character, of a long one.
	ReasonLength Reason = "LENGTH"
	// ReasonSeparator: the character at the index is not the form's own, in a place that holds no
	// digit: a hyphen at the 9th, 14th, 19th or 24th place of [FormHyphenated]; under [FormBraced]
	// "{" at the first, a hyphen at the 10th, 15th, 20th or 25th, and "}" at the 38th. Every place
	// of [FormCompact] holds a digit, and it never refuses for this.
	ReasonSeparator Reason = "SEPARATOR"
	// ReasonDigit: the character at the index is no hexadecimal digit, where a digit belongs. A
	// hyphen or a brace there is refused for it, and so is a digit of another script.
	ReasonDigit Reason = "DIGIT"
)

// A ParserError is a refusal of a read or of a write by the library: a [*SyntaxError] or a
// [*ConstraintError], and no other type implements it, so a caller finds either with errors.As and
// a pointer to a ParserError. A later version may add a kind of refusal, so a type switch over a
// ParserError has a default.
type ParserError interface {
	error
	parserError()
}

func (*SyntaxError) parserError()     {}
func (*ConstraintError) parserError() {}

// A SyntaxError is the refusal of a text that is no UUID's. The characters are judged before the
// length, from the first, so every byte before Index is ASCII. It holds nothing of the text: a
// reason, an index and a count, and its message quotes none and names no character of it.
type SyntaxError struct {
	// Reason is why the text is refused.
	Reason Reason
	// Index counts bytes from the start of the text given, and not from the start of a range of
	// it.
	Index int

	// length is the length in code points of the text read where the reason is ReasonLength,
	// which only the message states, and counted says that it was counted: an error a caller
	// builds has no count. Each ill-formed subpart of UTF-8 counts one.
	length  int
	counted bool
	// form is the form of the format that refused, whose length a message states, and opening and
	// closing say that the place refused for ReasonSeparator is a brace's. An error a caller builds
	// is of FormHyphenated, the zero Form.
	form             Form
	opening, closing bool
}

// Error says what is wrong and where, and quotes none of the text.
func (e *SyntaxError) Error() string {
	size := textLength
	if int(e.form) < len(layouts) {
		size = layouts[e.form].size
	}
	switch {
	case e.Reason == ReasonDigit:
		return fmt.Sprintf("uuids: no hexadecimal digit at index %d", e.Index)
	case e.Reason == ReasonSeparator && e.opening:
		return fmt.Sprintf("uuids: no opening brace at index %d", e.Index)
	case e.Reason == ReasonSeparator && e.closing:
		return fmt.Sprintf("uuids: no closing brace at index %d", e.Index)
	case e.Reason == ReasonSeparator:
		return fmt.Sprintf("uuids: no hyphen at index %d", e.Index)
	case e.Reason == ReasonLength && e.length > size: // An error a caller built has no count.
		return fmt.Sprintf("uuids: text of %d code points continues past its %s character, at index %d",
			e.length, ordinal(size), e.Index)
	case e.Reason == ReasonLength && e.counted:
		return fmt.Sprintf("uuids: text of %d code points ends at index %d, before its %s character",
			e.length, e.Index, ordinal(size))
	case e.Reason == ReasonLength && e.Index >= size:
		return fmt.Sprintf("uuids: text continues past its %s character, at index %d", ordinal(size), e.Index)
	case e.Reason == ReasonLength:
		// An error a caller built of a whole text: every byte before a short text's end is ASCII,
		// so its length is its index.
		return fmt.Sprintf("uuids: text of %d code points ends at index %d, before its %s character",
			e.Index, e.Index, ordinal(size))
	}
	return fmt.Sprintf("uuids: %s at index %d", e.Reason, e.Index)
}

// A Constraint is an option that a UUID breaks. Its text is the name of the option's field in
// [Options]. A later version may add one, so a switch over a Constraint has a default.
type Constraint string

const (
	// ConstraintVariants: the UUID's variant is not one of the options' Variants.
	ConstraintVariants Constraint = "Variants"
	// ConstraintVersions: the UUID has no version, being of another variant than [VariantIETF], or
	// its version is not one of the options' Versions.
	ConstraintVersions Constraint = "Versions"
)

// A ConstraintError is the refusal of a text that is a UUID, or of a UUID to write, for an option
// that the UUID breaks. It holds the option and nothing of the text or of the UUID, so it is safe
// to log. A caller who wants the UUID reads the text with [Standard], whose read admits every UUID.
type ConstraintError struct {
	// Constraint is the option that the UUID breaks.
	Constraint Constraint
}

// Error names the option that refuses the UUID.
func (e *ConstraintError) Error() string {
	return fmt.Sprintf("uuids: the UUID is refused by %s", e.Constraint)
}

// ordinal is the length of a form as an ordinal number: 32nd, 36th or 38th.
func ordinal(n int) string {
	if n%10 == 2 && n%100 != 12 {
		return fmt.Sprintf("%dnd", n)
	}
	return fmt.Sprintf("%dth", n)
}
