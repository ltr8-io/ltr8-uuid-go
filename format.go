package uuids

import (
	"errors"
	"fmt"
	"slices"
	"uuid"
)

// A Form is the text a [Format] reads and writes. Each is the same UUID's, and a value has none:
// [uuid.UUID.String] is the host's text, whatever the form. The zero Form is RFC 9562's text, the
// standard's.
type Form uint8

const (
	// FormHyphenated is RFC 9562's text, section 4: 36 characters, the groups of 8, 4, 4, 4 and 12
	// hexadecimal digits parted by hyphens, "f81d4fae-7dec-11d0-a765-00a0c91e6bf6".
	FormHyphenated Form = iota
	// FormCompact is the 32 hexadecimal digits of that text, with no hyphen,
	// "f81d4fae7dec11d0a76500a0c91e6bf6".
	FormCompact
	// FormBraced is the 36 characters of that text inside "{" and "}", 38 in all, the curly braced
	// GUID string of [MS-DTYP] section 2.3.4.3, "{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}".
	FormBraced
)

// Options are what a [Format] is made of: its form, the variants and the versions it admits, and
// its two refusals. The zero Options are RFC 9562's text of every UUID, with the library's errors,
// which is [Standard]. A list is the set that it holds, so a variant or a version named twice
// admits what it would named once, and its order is nothing to it.
type Options struct {
	// Form is the text read and written: FormHyphenated where it is not set. [NewFormat] refuses a
	// Form that is none of the three.
	Form Form
	// Variants admits the UUIDs of the variants listed, and refuses any other. A nil list is an
	// option not set, which admits every variant. A list that is empty and not nil admits nothing,
	// and [NewFormat] refuses it.
	Variants []Variant
	// Versions admits the UUIDs of [VariantIETF] whose version is listed, 0 to 15, and refuses any
	// other, those of another variant among them, since only that variant has a version. A nil list
	// is an option not set. A list that is empty and not nil admits nothing, and [NewFormat]
	// refuses it, as it does a version outside 0 to 15, and a list of versions beside a list of
	// variants that lacks [VariantIETF], which would admit nothing.
	Versions []int
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError] or a [*ConstraintError].
	ReadRefusal ReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, a [*SyntaxError] or a [*ConstraintError].
	WriteRefusal WriteRefusal
}

// A Format reads a text of a UUID in its form to a [uuid.UUID], and writes one, under the options
// it was made of. It is immutable and keeps nothing of what it reads or writes, so any number of
// goroutines may share one, as they may share its refusals: the library's own are safe.
//
// [NewFormat] makes one, and [Standard], [StandardCompact] and [StandardBraced] are those of no
// option but the form. The zero Format is none that a
// caller made, and panics where it is used. Two Formats cannot be compared with ==, which does not
// compile, since formats made from different options may admit the same UUIDs; two *Format are
// equal where they are the same format.
type Format struct {
	// Formats made from different options may admit the same UUIDs, and == would tell them apart.
	_ [0]func()

	made        bool
	layout      *layout // The form's, which is one of layouts.
	variantsSet bool
	variants    uint8 // A bit for each of variants, by its index.
	versionsSet bool
	versions    uint16 // A bit for each version.
	// The refusals, nil where they are the library's.
	readRefusal  ReadRefusal
	writeRefusal WriteRefusal
}

// Standard is the format of no option: RFC 9562's text of every UUID, and the library's errors.
var Standard = mustFormat(Options{})

// StandardCompact is the format of the 32 digits, [FormCompact], of every UUID, and of no other
// option.
var StandardCompact = mustFormat(Options{Form: FormCompact})

// StandardBraced is the format of the braced text, [FormBraced], of every UUID, and of no other
// option.
var StandardBraced = mustFormat(Options{Form: FormBraced})

func mustFormat(o Options) *Format {
	f, err := NewFormat(o)
	if err != nil {
		panic(err)
	}
	return f
}

// NewFormat makes the format of the options. It refuses options that admit no UUID, or that name
// what is no form, no variant or no version, with an error that is neither of the errors of a text;
// the form is judged first. The format holds none of the caller's slices. Beside an error it is
// nil.
func NewFormat(o Options) (*Format, error) {
	if int(o.Form) >= len(layouts) {
		return nil, fmt.Errorf("uuids: Form is %d, which is no form", o.Form)
	}
	f := &Format{made: true, layout: &layouts[o.Form], readRefusal: o.ReadRefusal,
		writeRefusal: o.WriteRefusal}
	if o.Variants != nil {
		if len(o.Variants) == 0 {
			return nil, errors.New("uuids: Variants is empty, and admits nothing")
		}
		f.variantsSet = true
		for _, v := range o.Variants {
			i := variantIndexOf(v)
			if i < 0 {
				return nil, fmt.Errorf("uuids: Variants holds %q, which is no variant", string(v))
			}
			f.variants |= 1 << i
		}
	}
	if o.Versions != nil {
		if len(o.Versions) == 0 {
			return nil, errors.New("uuids: Versions is empty, and admits nothing")
		}
		f.versionsSet = true
		for _, v := range o.Versions {
			if v < 0 || v > 15 {
				return nil, fmt.Errorf("uuids: Versions holds %d, which is no version, 0 to 15", v)
			}
			f.versions |= 1 << v
		}
		if f.variantsSet && f.variants&(1<<variantIndexOf(VariantIETF)) == 0 {
			return nil, errors.New(
				"uuids: Versions is set, and Variants lacks IETF, the one variant with a version")
		}
	}
	return f, nil
}

func variantIndexOf(v Variant) int {
	for i, known := range variants {
		if v == known {
			return i
		}
	}
	return -1
}

// Form answers the form the format reads and writes, FormHyphenated where none was given.
func (f *Format) Form() Form {
	f.check()
	return f.layout.form
}

// Variants answers the variants the format admits, in the order of RFC 9562's Table 1, each once,
// and whether the option is set: where it is not, every variant is admitted. The slice is the
// caller's own.
func (f *Format) Variants() ([]Variant, bool) {
	f.check()
	if !f.variantsSet {
		return nil, false
	}
	var listed []Variant
	for i, v := range variants {
		if f.variants&(1<<i) != 0 {
			listed = append(listed, v)
		}
	}
	return listed, true
}

// Versions answers the versions the format admits, from the least, each once, and whether the
// option is set: where it is not, every version is admitted. The slice is the caller's own.
func (f *Format) Versions() ([]int, bool) {
	f.check()
	if !f.versionsSet {
		return nil, false
	}
	var listed []int
	for v := range 16 {
		if f.versions&(1<<v) != 0 {
			listed = append(listed, v)
		}
	}
	return listed, true
}

func (f *Format) check() {
	if !f.made {
		panic("uuids: the zero Format reads and writes nothing; NewFormat makes one")
	}
}

// judge answers the option that id breaks, or "" where it breaks none. The variants are judged
// first.
func (f *Format) judge(id uuid.UUID) Constraint {
	if f.variantsSet && f.variants&(1<<variantIndex(id)) == 0 {
		return ConstraintVariants
	}
	if f.versionsSet {
		if version, ok := VersionOf(id); !ok || f.versions&(1<<version) == 0 {
			return ConstraintVersions
		}
	}
	return ""
}

// versionBits are the four bits of the version field as they are, 0 to 15, whatever the variant.
func versionBits(id uuid.UUID) int { return int(id[6] >> 4) }

// A ReadRefusal makes the error that a refused read of a [Format] returns, and the read returns it
// as it is. A format is made with one, or with nil for the library's own. A method is called only
// where a read refuses: never by a TryParse or a Valid. Each is handed the very string the read was
// given, the same string, and the range read; a read of a []byte hands the array up to the range's
// end as a new string, made for the call alone, whose every byte is the array's. Then the format
// that refused, and why. An error answered must not be nil: a nil one panics.
type ReadRefusal interface {
	// Syntax is the error for text[from:to], which is no UUID's text: why, and where, as a byte
	// index into text, counted from its start and not from from. Every byte before it is ASCII.
	Syntax(text string, from, to int, f *Format, reason Reason, index int) error
	// Constraint is the error for text[from:to], the text of a UUID that the format's options do
	// not admit: the option broken, the variants judged first, then the UUID's variant and the four
	// bits of its version field as they are, 0 to 15. They are a version only where the variant is
	// [VariantIETF], as [VersionOf] answers it.
	Constraint(text string, from, to int, f *Format, constraint Constraint, variant Variant, version int) error
}

// A WriteRefusal makes the error that a refused write of a [Format] returns, and the write returns
// it as it is, with the destination unchanged. A format is made with one, or with nil for the
// library's own. A method is called only where a write refuses: never by a Writable. Each is handed
// text and never the value: of [Format.AppendString] the caller's own string, and of a write of a
// UUID or of its halves the text the write would have appended, made for the call alone. Then the
// format that refused, and why. An error answered must not be nil: a nil one panics.
type WriteRefusal interface {
	// Syntax is the error for text, given to [Format.AppendString], which is no UUID's text: why,
	// and where, as a byte index into text. Every 128 bits have a text, so no write of a UUID or of
	// its halves calls it.
	Syntax(text string, f *Format, reason Reason, index int) error
	// Constraint is the error for a UUID that the format's options do not admit, of any write:
	// its text, of the format's form in lower case, the option broken, the variants judged first,
	// then the UUID's variant and the four bits of its version field as they are, 0 to 15, as a
	// read's refusal is handed them.
	Constraint(text string, f *Format, constraint Constraint, variant Variant, version int) error
}

func answered(err error, refusal, method string) error {
	if err == nil {
		panic("uuids: the " + refusal + "'s " + method + " answered a nil error")
	}
	return err
}

// handed is the text a caller's refusal of a read is handed: a string as it is, the very string
// given, and octets copied to the range's end, and no further, so that every index is one into the
// caller's array and a short range of a large one copies little.
func handed[T text](text T, to int) string {
	if s, ok := any(text).(string); ok {
		return s
	}
	return string(any(text).([]byte)[:to])
}

// read reads text[from:to], and answers the UUID or the error of its refusal.
func read[T text](f *Format, text T, from, to int) (uuid.UUID, error) {
	f.check()
	id, reason, index := scan(part(text, from, to), f.layout)
	if reason != "" {
		if f.readRefusal == nil {
			return uuid.UUID{}, syntaxError(text[from:to], f.layout, from, reason, index)
		}
		err := f.readRefusal.Syntax(handed(text, to), from, to, f, reason, from+index)
		return uuid.UUID{}, answered(err, "ReadRefusal", "Syntax")
	}
	if c := f.judge(id); c != "" {
		if f.readRefusal == nil {
			return uuid.UUID{}, &ConstraintError{Constraint: c}
		}
		err := f.readRefusal.Constraint(handed(text, to), from, to, f, c, VariantOf(id), versionBits(id))
		return uuid.UUID{}, answered(err, "ReadRefusal", "Constraint")
	}
	return id, nil
}

// tryRead reads text[from:to] as read does, and answers false where read refuses, making no error.
func tryRead[T text](f *Format, text T, from, to int) (uuid.UUID, bool) {
	f.check()
	id, reason, _ := scan(part(text, from, to), f.layout)
	if reason != "" || f.judge(id) != "" {
		return uuid.UUID{}, false
	}
	return id, true
}

// Parse reads text in the format's form: by default RFC 9562's, 36 characters, the groups of 8, 4,
// 4, 4 and 12 hexadecimal digits parted by single hyphens; under [FormCompact] the 32 digits alone;
// under [FormBraced] the 36 characters inside "{" and "}". The digits are read in either case. It
// reads nothing else: no text of another form, no "urn:uuid:" prefix, no space before or after, no
// digit of another script. The characters are judged before the length, from the first, and a UUID
// of the form is then judged by the options, the variants first.
//
// The refusal is the format's ReadRefusal's, by default a [*SyntaxError] or a [*ConstraintError],
// and the UUID beside it is the zero value. At most the form's length, 36, 32 or 38 bytes, is read
// to judge a text, and its length; the library's error for a text refused for its length counts the
// text in code points, by ltr8-unicode-units, for its message to state.
func (f *Format) Parse(text string) (uuid.UUID, error) { return read(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [Format.Parse] reads a text. An index of a refusal counts from
// the start of text, and not from from. A range out of the text panics: from below 0, to below
// from, or to past len(text).
func (f *Format) ParseRange(text string, from, to int) (uuid.UUID, error) {
	return read(f, text, from, to)
}

// ParseBytes reads text[from:to], the octets of a text, as [Format.Parse] reads a text. It judges
// the octets where they are, each alone, and copies none. An index counts octets from the start of
// text. A range out of the array panics, and a to past len(text) is out of it, whatever the
// slice's capacity.
func (f *Format) ParseBytes(text []byte, from, to int) (uuid.UUID, error) {
	return read(f, text, from, to)
}

// TryParse reads text as [Format.Parse] does, and answers false where Parse refuses, with the zero
// UUID. It calls no refusal and makes no error.
func (f *Format) TryParse(text string) (uuid.UUID, bool) { return tryRead(f, text, 0, len(text)) }

// TryParseRange reads text[from:to] as [Format.ParseRange] does, and answers false where it
// refuses.
func (f *Format) TryParseRange(text string, from, to int) (uuid.UUID, bool) {
	return tryRead(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [Format.ParseBytes] does, and answers false where it
// refuses.
func (f *Format) TryParseBytes(text []byte, from, to int) (uuid.UUID, bool) {
	return tryRead(f, text, from, to)
}

func parseString[T text](f *Format, text T, from, to int) (string, error) {
	if _, err := read(f, text, from, to); err != nil {
		return "", err
	}
	return stringOf(text[from:to]), nil
}

func tryParseString[T text](f *Format, text T, from, to int) (string, bool) {
	if _, ok := tryRead(f, text, from, to); !ok {
		return "", false
	}
	return stringOf(text[from:to]), true
}

// ParseString reads text as [Format.Parse] does, judged by every option alike, and answers the text
// as it was given, the same string: its digits keep the case they were given in.
func (f *Format) ParseString(text string) (string, error) {
	return parseString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [Format.ParseString] does, and answers that slice of the
// text.
func (f *Format) ParseStringRange(text string, from, to int) (string, error) {
	return parseString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [Format.ParseString] does, and answers its octets as a
// new string.
func (f *Format) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseString(f, text, from, to)
}

// TryParseString reads text as [Format.ParseString] does, and answers false where it refuses.
func (f *Format) TryParseString(text string) (string, bool) {
	return tryParseString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [Format.ParseStringRange] does, and answers false
// where it refuses.
func (f *Format) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [Format.ParseStringBytes] does, and answers false
// where it refuses.
func (f *Format) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseString(f, text, from, to)
}

// Valid reports whether [Format.Parse] reads text. It makes nothing, allocates nothing, calls no
// refusal, and reads no more than the form's length of the text.
func (f *Format) Valid(text string) bool {
	_, ok := tryRead(f, text, 0, len(text))
	return ok
}

// ValidRange reports whether [Format.ParseRange] reads text[from:to].
func (f *Format) ValidRange(text string, from, to int) bool {
	_, ok := tryRead(f, text, from, to)
	return ok
}

// ValidBytes reports whether [Format.ParseBytes] reads text[from:to].
func (f *Format) ValidBytes(text []byte, from, to int) bool {
	_, ok := tryRead(f, text, from, to)
	return ok
}

// halves answers the first 8 octets of id and the last 8, each the first octet the most
// significant.
func halves(id uuid.UUID) (most, least uint64) {
	for i := range 8 {
		most = most<<8 | uint64(id[i])
		least = least<<8 | uint64(id[8+i])
	}
	return most, least
}

// fromHalves is the UUID of the halves that halves answers.
func fromHalves(most, least uint64) (id uuid.UUID) {
	for i := range 8 {
		id[7-i] = byte(most >> (8 * i))
		id[15-i] = byte(least >> (8 * i))
	}
	return id
}

func parseValue[T text, V any](f *Format, text T, from, to int, value func(most, least uint64) V) (V, error) {
	if value == nil {
		panic("uuids: the value function is nil")
	}
	id, err := read(f, text, from, to)
	if err != nil {
		var zero V
		return zero, err
	}
	return value(halves(id)), nil
}

func tryParseValue[T text, V any](f *Format, text T, from, to int, value func(most, least uint64) V) (V, bool) {
	if value == nil {
		panic("uuids: the value function is nil")
	}
	id, ok := tryRead(f, text, from, to)
	if !ok {
		var zero V
		return zero, false
	}
	return value(halves(id)), true
}

// ParseValue reads text as [Format.Parse] does, and answers what the function makes of the UUID's
// two halves, with no UUID made: most, its first 8 octets, and least, its last 8, each the first
// octet the most significant. The function is called once, after the text and the options are
// judged, and never for a text refused; what it answers is the read's. Beside a refusal the value
// is V's zero. A nil function is the caller's fault, and panics, in every form of the read.
func ParseValue[V any](f *Format, text string, value func(most, least uint64) V) (V, error) {
	return parseValue(f, text, 0, len(text), value)
}

// ParseValueRange reads text[from:to] as [ParseValue] reads a text.
func ParseValueRange[V any](f *Format, text string, from, to int, value func(most, least uint64) V) (V, error) {
	return parseValue(f, text, from, to, value)
}

// ParseValueBytes reads text[from:to] as [ParseValue] reads a text, judging the octets where they
// are.
func ParseValueBytes[V any](f *Format, text []byte, from, to int, value func(most, least uint64) V) (V, error) {
	return parseValue(f, text, from, to, value)
}

// TryParseValue reads text as [ParseValue] does, and answers false where it refuses, never calling
// the function then.
func TryParseValue[V any](f *Format, text string, value func(most, least uint64) V) (V, bool) {
	return tryParseValue(f, text, 0, len(text), value)
}

// TryParseValueRange reads text[from:to] as [ParseValueRange] does, and answers false where it
// refuses.
func TryParseValueRange[V any](f *Format, text string, from, to int, value func(most, least uint64) V) (V, bool) {
	return tryParseValue(f, text, from, to, value)
}

// TryParseValueBytes reads text[from:to] as [ParseValueBytes] does, and answers false where it
// refuses.
func TryParseValueBytes[V any](f *Format, text []byte, from, to int, value func(most, least uint64) V) (V, bool) {
	return tryParseValue(f, text, from, to, value)
}

const hexDigits = "0123456789abcdef"

// appendText appends the text of id in the form of l, in lower case. RFC 9562's text is written
// apart, so that a write of it is inlined.
func appendText(dst []byte, id uuid.UUID, l *layout) []byte {
	if l.form == FormHyphenated {
		return appendHyphenated(dst, id)
	}
	return appendOtherForm(dst, id, l)
}

// appendHyphenated appends RFC 9562's text of id in lower case, 36 characters.
func appendHyphenated(dst []byte, id uuid.UUID) []byte {
	dst = slices.Grow(dst, textLength)
	for i, b := range id {
		switch i {
		case 4, 6, 8, 10:
			dst = append(dst, '-')
		}
		dst = append(dst, hexDigits[b>>4], hexDigits[b&0xf])
	}
	return dst
}

// appendOtherForm appends the text of id in FormCompact or FormBraced, in lower case.
func appendOtherForm(dst []byte, id uuid.UUID, l *layout) []byte {
	dst = slices.Grow(dst, l.size)
	if l.form == FormCompact {
		for _, b := range id {
			dst = append(dst, hexDigits[b>>4], hexDigits[b&0xf])
		}
		return dst
	}
	dst = append(dst, '{')
	for i, b := range id {
		switch i {
		case 4, 6, 8, 10:
			dst = append(dst, '-')
		}
		dst = append(dst, hexDigits[b>>4], hexDigits[b&0xf])
	}
	return append(dst, '}')
}

// appendUUID appends the text of id where the options admit it, and refuses it else, with dst as it
// was.
func (f *Format) appendUUID(dst []byte, id uuid.UUID) ([]byte, error) {
	f.check()
	if c := f.judge(id); c != "" {
		if f.writeRefusal == nil {
			return dst, &ConstraintError{Constraint: c}
		}
		var spelt [maxLength]byte
		text := string(appendText(spelt[:0], id, f.layout))
		err := f.writeRefusal.Constraint(text, f, c, VariantOf(id), versionBits(id))
		return dst, answered(err, "WriteRefusal", "Constraint")
	}
	if f.layout.form == FormHyphenated {
		return appendHyphenated(dst, id), nil
	}
	return appendOtherForm(dst, id, f.layout), nil
}

// Append appends the text of the UUID to dst, and answers the longer slice: the format's form in
// lower case, under FormHyphenated 36 characters, the text of [uuid.UUID.String], under
// FormCompact the 32 digits, and under FormBraced the 36 inside braces, which the format's read
// reads back as the same UUID. Every 128 bits have a text, so a UUID is refused only where the
// options do not admit it, through the WriteRefusal's Constraint, the variants judged first. A
// refused write answers dst unchanged, with nothing written past its length either, and the
// refusal's error.
func (f *Format) Append(dst []byte, id uuid.UUID) ([]byte, error) { return f.appendUUID(dst, id) }

// AppendHalves appends the text of the UUID whose halves are most and least, as [ParseValue] hands
// them, as [Format.Append] writes a UUID: [ParseValue] reads it back as the same halves.
func (f *Format) AppendHalves(dst []byte, most, least uint64) ([]byte, error) {
	return f.appendUUID(dst, fromHalves(most, least))
}

// AppendString appends text as it is to dst, where [Format.ParseString] reads it, its digits in the
// case they were given in, and refuses it where that read does, with the same reason and index or
// the same option, through the WriteRefusal, which is handed the caller's own string. A refused
// write answers dst unchanged.
func (f *Format) AppendString(dst []byte, text string) ([]byte, error) {
	f.check()
	id, reason, index := scan(text, f.layout)
	switch {
	case reason != "" && f.writeRefusal == nil:
		return dst, syntaxError(text, f.layout, 0, reason, index)
	case reason != "":
		return dst, answered(f.writeRefusal.Syntax(text, f, reason, index), "WriteRefusal", "Syntax")
	}
	if c := f.judge(id); c != "" {
		if f.writeRefusal == nil {
			return dst, &ConstraintError{Constraint: c}
		}
		err := f.writeRefusal.Constraint(text, f, c, VariantOf(id), versionBits(id))
		return dst, answered(err, "WriteRefusal", "Constraint")
	}
	return append(dst, text...), nil
}

// Writable reports whether [Format.Append] writes the UUID. It makes nothing, allocates nothing,
// and calls no refusal.
func (f *Format) Writable(id uuid.UUID) bool {
	f.check()
	return f.judge(id) == ""
}

// WritableHalves reports whether [Format.AppendHalves] writes the UUID of the halves.
func (f *Format) WritableHalves(most, least uint64) bool {
	f.check()
	return f.judge(fromHalves(most, least)) == ""
}

// WritableString reports whether [Format.AppendString] writes text, which is where [Format.Valid]
// reads it.
func (f *Format) WritableString(text string) bool { return f.Valid(text) }
