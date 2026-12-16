package uuids_test

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	uuids "ltr8.io/uuid"
)

const sample = "f81d4fae-7dec-11d0-a765-00a0c91e6bf6"

func refusal(t *testing.T, text string) *uuids.SyntaxError {
	t.Helper()
	_, err := uuids.Parse(text)
	syntax, ok := errors.AsType[*uuids.SyntaxError](err)
	if !ok {
		t.Fatalf("%q: got %v, want a refusal of its text", text, err)
	}
	return syntax
}

// The forms other software writes are refused, where the standard library reads them.
func TestOtherFormsAreRefused(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		reason     uuids.Reason
		index      int
	}{
		{"braces", "{" + sample + "}", uuids.ReasonDigit, 0},
		{"a urn", "urn:uuid:" + sample, uuids.ReasonDigit, 0},
		{"32 digits", strings.ReplaceAll(sample, "-", ""), uuids.ReasonSeparator, 8},
		{"a space before", " " + sample, uuids.ReasonDigit, 0},
		{"a space after", sample + " ", uuids.ReasonLength, 36},
		{"a line feed after", sample + "\n", uuids.ReasonLength, 36},
		{"the empty text", "", uuids.ReasonLength, 0},
		{"one hyphen", "-", uuids.ReasonDigit, 0},
		{"hyphens where digits belong", "1-2-3-4-5", uuids.ReasonDigit, 1},
		{"a hyphen in a group", "f81d4fae-7dec-11d0-a76-5-00a0c91e6bf6", uuids.ReasonDigit, 22},
		{"a digit in place of a hyphen", "f81d4fae07dec-11d0-a765-00a0c91e6bf6", uuids.ReasonSeparator, 8},
		{"a short text", sample[:35], uuids.ReasonLength, 35},
		{"a long text", sample + "0", uuids.ReasonLength, 36},
		{"a long text of nothing a UUID has", sample + "\xff\xff", uuids.ReasonLength, 36},
	} {
		if got := refusal(t, tc.text); got.Reason != tc.reason || got.Index != tc.index {
			t.Errorf("%s: %s at %d, want %s at %d", tc.name, got.Reason, got.Index, tc.reason, tc.index)
		}
		if uuids.Valid(tc.text) {
			t.Errorf("%s: Valid", tc.name)
		}
	}
}

// The standard library's Parse is no stand-in: it reads what the form refuses. A host that stops
// reading one of these changes what the doc comment of the package says.
func TestTheHostReadsWhatThisRefuses(t *testing.T) {
	for _, text := range []string{"{" + sample + "}", "urn:uuid:" + sample, strings.ReplaceAll(sample, "-", "")} {
		if _, err := uuid.Parse(text); err != nil {
			t.Errorf("uuid.Parse refuses %q: %v", text, err)
		}
		if uuids.Valid(text) {
			t.Errorf("%q is read", text)
		}
	}
}

// A digit is ASCII 0 to 9, a to f or A to F. The characters that other scripts and other forms
// give a digit's value, and the ones that sit beside the ASCII ranges, are not.
func TestDigitsAreASCII(t *testing.T) {
	for _, notDigit := range []string{
		"٠", "۰", "०", "０", "ａ", "\U0001D7CE", "²", "①", "١٢",
		"g", "G", "/", ":", "@", "`", "\x00", "\x7f", "\x80", "\xb0", "\xff", "\xef\xbc\x90", "+", "_", " ",
	} {
		for _, at := range []int{0, 7, 9, 12, 14, 17, 19, 22, 24, 35} {
			text := sample[:at] + notDigit + sample[at+1:]
			if got := refusal(t, text); got.Reason != uuids.ReasonDigit || got.Index != at {
				t.Errorf("%q: %s at %d", text, got.Reason, got.Index)
			}
		}
	}
}

// Every character before a refusal's index is ASCII, so an index counts bytes as it counts anything
// else. A character beyond ASCII is refused at its first byte, and a sequence that is no UTF-8 is
// judged octet by octet.
func TestAnIndexCountsBytes(t *testing.T) {
	for _, text := range []string{"é" + sample, "ab\U0001F600" + sample[5:], sample[:8] + "‐" + sample[9:]} {
		got := refusal(t, text)
		if i := strings.IndexFunc(text, func(r rune) bool { return r > 0x7f }); got.Index != i {
			t.Errorf("%q: index %d, want %d", text, got.Index, i)
		}
	}
}

// The characters are judged before the length: a text that is too long and also wrong in its form
// is refused for the form, and one that is too short is refused for its length only where it is
// right as far as it goes.
func TestCharactersAreJudgedBeforeTheLength(t *testing.T) {
	long := strings.Repeat("x", 100)
	if got := refusal(t, long); got.Reason != uuids.ReasonDigit || got.Index != 0 {
		t.Errorf("a long text of x: %v", got)
	}
	if got := refusal(t, sample[:20]+"x"+sample[21:]+long); got.Reason != uuids.ReasonDigit || got.Index != 20 {
		t.Errorf("a long text with a fault: %v", got)
	}
	if got := refusal(t, sample[:20]+"x"); got.Reason != uuids.ReasonDigit || got.Index != 20 {
		t.Errorf("a short text with a fault: %v", got)
	}
	if got := refusal(t, sample[:20]); got.Reason != uuids.ReasonLength || got.Index != 20 {
		t.Errorf("a short text: %v", got)
	}
	// 35 ASCII characters and one outside the Basic Multilingual Plane are 36 characters, and are
	// 37 UTF-16 units, and 39 bytes.
	if got := refusal(t, sample[:35]+"\U0001F600"); got.Reason != uuids.ReasonDigit || got.Index != 35 {
		t.Errorf("a character beyond the plane: %v", got)
	}
}

// Parse is a function of the first 36 bytes and of the length: a 37th byte of any value shows that
// a text is too long, and nothing past it changes any answer. No clock is read.
// A UUID followed by any one byte is refused for its length at index 36, whatever the byte is.
func TestAnyByteAfterAUUIDIsRefusedForTheLength(t *testing.T) {
	for b := range 256 {
		text := sample + string([]byte{byte(b)})
		if got := refusal(t, text); got.Reason != uuids.ReasonLength || got.Index != 36 {
			t.Errorf("a UUID and the byte %#02x: %v", b, got)
		}
		if uuids.Valid(text) {
			t.Errorf("a UUID and the byte %#02x is valid", b)
		}
	}
}

func sameAnswer(a, b *uuids.SyntaxError) bool { return a.Reason == b.Reason && a.Index == b.Index }

func TestNothingPastThe36thByteChangesAnAnswer(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 9562))
	tail := strings.Repeat("x", 1<<16)
	for range 20000 {
		head := randomText(r)
		if len(head) > 37 {
			head = head[:37]
		}
		for _, text := range []string{head, head + tail, head + "\xff" + tail} {
			if len(head) < 37 && text != head {
				continue
			}
			_, a := uuids.Parse(head)
			_, b := uuids.Parse(text)
			// The reason and the index are the answer; a long text's count is of the whole of it.
			if (a == nil) != (b == nil) ||
				a != nil && !sameAnswer(a.(*uuids.SyntaxError), b.(*uuids.SyntaxError)) {
				t.Fatalf("%q: %v, and with more after it, %v", head, a, b)
			}
		}
	}
}

// A refusal makes the one allocation of its error over a text of any length: a read that copied or
// walked the text would make more, or cost more.
func TestARefusalOverALongTextAllocatesOnce(t *testing.T) {
	long := strings.Repeat("x", 1<<20)
	uuidAndLong := sample + long
	parser, err := uuids.NewParser(uuids.ParserOptions{Variants: []uuids.Variant{uuids.VariantNCSCompatible}})
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]func(){
		"a long text of x":             func() { _, _ = uuids.Parse(long) },
		"a UUID and a long text":       func() { _, _ = uuids.Parse(uuidAndLong) },
		"Parser.Parse of a long text":  func() { _, _ = parser.Parse(uuidAndLong) },
		"Parser.Parse of a constraint": func() { _, _ = parser.Parse(sample) },
	} {
		if n := testing.AllocsPerRun(20, f); n != 1 {
			t.Errorf("%s allocates %v times, want 1", name, n)
		}
	}
}

func TestNoReadAllocatesWhereItNeedNot(t *testing.T) {
	id := uuid.MustParse(sample)
	parser, err := uuids.NewParser(uuids.ParserOptions{Variants: []uuids.Variant{uuids.VariantIETF}})
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]func(){
		"Parse":              func() { _, _ = uuids.Parse(sample) },
		"Valid":              func() { uuids.Valid(sample) },
		"Valid of a refusal": func() { uuids.Valid(sample + "0") },
		"Parser.Parse":       func() { _, _ = parser.Parse(sample) },
		"Parser.Valid":       func() { parser.Valid(sample) },
		"Parser.Valid of a UUID the options refuse": func() { parser.Valid("00000000-0000-0000-0000-000000000000") },
		"FromBytes":      func() { _, _ = uuids.FromBytes(id[:]) },
		"VariantOf":      func() { uuids.VariantOf(id) },
		"VersionOf":      func() { uuids.VersionOf(id) },
		"TimestampField": func() { uuids.TimestampField(id) },
		"TimeOf":         func() { uuids.TimeOf(id) },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s allocates %v times", name, n)
		}
	}
}

// An error holds nothing of the text or of the UUID read from it, and its message quotes none, so
// both are safe to log: each field is an enumeration, an index or a count, and nothing else.
func TestErrorsHoldNoText(t *testing.T) {
	secret := "secret-1234-" + strings.Repeat("s", 40)
	for _, text := range []string{secret, "{" + secret + "}", strings.ReplaceAll(sample, "-", "") + secret, secret[:5]} {
		_, err := uuids.Parse(text)
		if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "{") {
			t.Errorf("%q: %v", text, err)
		}
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[uuids.SyntaxError](), reflect.TypeFor[uuids.ConstraintError]()} {
		for i := range typ.NumField() {
			if kind := typ.Field(i).Type.Kind(); kind != reflect.String && kind != reflect.Int {
				t.Errorf("%v.%s is a %v: it may hold the text", typ, typ.Field(i).Name, kind)
			}
		}
	}
	// The length is stated by the message alone: no exported field holds it.
	if typ := reflect.TypeFor[uuids.SyntaxError](); typ.NumField() != 3 || typ.Field(2).Name != "length" ||
		typ.Field(2).IsExported() {
		t.Errorf("a SyntaxError has %d fields, the last %s", typ.NumField(), typ.Field(typ.NumField()-1).Name)
	}
	if typ := reflect.TypeFor[uuids.ConstraintError](); typ.NumField() != 1 {
		t.Errorf("a ConstraintError has %d fields", typ.NumField())
	}
	// A refusal for the length states the text's code points, and a refusal for a digit or a hyphen
	// states none.
	_, err := uuids.Parse(sample + strings.Repeat("secret", 100))
	if want := "uuids: text of 636 code points continues past its 36th character, at index 36"; err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
	for _, text := range []string{"{" + sample, sample[:8] + "x" + sample[9:] + strings.Repeat("0", 100)} {
		_, err := uuids.Parse(text)
		if strings.Contains(err.Error(), "code points") {
			t.Errorf("a refusal of a character states a length: %v", err)
		}
	}
}

// Every message is compared whole, for each reason and each constraint, over texts that end at 0,
// 13 and 35 and over a character beyond ASCII in a digit's place and in a hyphen's. None quotes any
// of the text, and a range of a larger text that starts past 0 has the index of the range.
func TestMessages(t *testing.T) {
	const (
		digit     = "uuids: no hexadecimal digit at index %d"
		separator = "uuids: no hyphen at index %d"
		ends      = "uuids: text of %d code points ends at index %d, before its 36th character"
	)
	at := func(format string, i int) string { return strings.Replace(format, "%d", strconv.Itoa(i), 1) }
	long := func(n int) string {
		if n == 0 { // An error that a caller builds states no count.
			return "uuids: text continues past its 36th character, at index 36"
		}
		return fmt.Sprintf("uuids: text of %d code points continues past its 36th character, at index 36", n)
	}
	short := func(i int) string { return fmt.Sprintf(ends, i, i) }
	for _, tc := range []struct {
		text, want string
	}{
		{"", short(0)},
		{sample[:13], short(13)},
		{sample[:35], short(35)},
		{sample + "0", long(37)},
		{sample + "\u00e9", long(37)},
		{sample + "\u20ac" + "\U0001F600", long(38)},
		{sample + "\xff\xc3\xe2\x82", long(39)}, // Each ill-formed subpart counts one.
		{sample + strings.Repeat("\u00e9", 1000), long(1036)},
		{"\u00e9" + sample[1:], at(digit, 0)},
		{sample[:3] + "\u00e9" + sample[5:], at(digit, 3)},
		{sample[:8] + "\u00e9" + sample[9:], at(separator, 8)},
		{sample[:13] + "\u2010" + sample[14:], at(separator, 13)},
		{sample[:18] + "0" + sample[19:], at(separator, 18)},
		{sample[:10] + "-" + sample[11:], at(digit, 10)},
		{sample[:35] + "\U0001F600", at(digit, 35)},
		{sample[:23] + "\xff" + sample[24:], at(separator, 23)},
	} {
		_, err := uuids.Parse(tc.text)
		if got := err.Error(); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.text, got, tc.want)
		}
		// The same text within a larger one, as a slice that starts past 0.
		larger := "ab" + tc.text + "cd"
		if _, err := uuids.Parse(larger[2 : 2+len(tc.text)]); err == nil || err.Error() != tc.want {
			t.Errorf("a slice of %q: %v", larger, err)
		}
	}
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&uuids.SyntaxError{Reason: uuids.ReasonLength, Index: 36}, long(0)},
		{&uuids.SyntaxError{Reason: uuids.ReasonLength, Index: 13}, short(13)},
		{&uuids.SyntaxError{}, "uuids:  at index 0"},
		{&uuids.ConstraintError{Constraint: uuids.ConstraintVariants},
			"uuids: the UUID is refused by Variants"},
		{&uuids.ConstraintError{Constraint: uuids.ConstraintVersions},
			"uuids: the UUID is refused by Versions"},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	parser, err := uuids.NewParser(uuids.ParserOptions{Variants: []uuids.Variant{uuids.VariantNCSCompatible}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = parser.Parse(sample)
	if got := err.Error(); got != "uuids: the UUID is refused by Variants" {
		t.Error(got)
	}
	parser, _ = uuids.NewParser(uuids.ParserOptions{Versions: []int{4}})
	_, err = parser.Parse(sample)
	if got := err.Error(); got != "uuids: the UUID is refused by Versions" {
		t.Error(got)
	}
}

// An option given alone is tested with lists that are valid and differ, each against the UUIDs that
// it admits and those it does not.
func TestEachOptionOnItsOwn(t *testing.T) {
	texts := map[string]string{ // By variant and version.
		"ncs": "00000000-0000-0000-0000-000000000000", "ietf0": "00000000-0000-0000-8000-000000000000",
		"ietf1": "c232ab00-9414-11ec-b3c8-9f6bdeced846", "ietf4": "919108f7-52d1-4320-9bac-f847db4148a8",
		"ietf7": "017f22e2-79b0-7cc3-98c4-dc0c0c07398f", "ietf15": "00000000-0000-f000-8000-000000000000",
		"ms": "00000000-0000-4000-c000-000000000000", "future": "ffffffff-ffff-ffff-ffff-ffffffffffff",
	}
	for _, tc := range []struct {
		name    string
		options uuids.ParserOptions
		admits  []string
	}{
		{"variants IETF", uuids.ParserOptions{Variants: []uuids.Variant{"IETF"}},
			[]string{"ietf0", "ietf1", "ietf4", "ietf7", "ietf15"}},
		{"variants NCS", uuids.ParserOptions{Variants: []uuids.Variant{"NCS_COMPATIBLE"}}, []string{"ncs"}},
		{"variants MS and future", uuids.ParserOptions{Variants: []uuids.Variant{"MICROSOFT_COMPATIBLE", "RESERVED_FUTURE"}},
			[]string{"ms", "future"}},
		{"variants NCS and MS", uuids.ParserOptions{Variants: []uuids.Variant{"NCS_COMPATIBLE", "MICROSOFT_COMPATIBLE"}},
			[]string{"ncs", "ms"}},
		{"versions 4", uuids.ParserOptions{Versions: []int{4}}, []string{"ietf4"}},
		{"versions 7", uuids.ParserOptions{Versions: []int{7}}, []string{"ietf7"}},
		{"versions 0 and 15", uuids.ParserOptions{Versions: []int{0, 15}}, []string{"ietf0", "ietf15"}},
		{"versions 1, 4 and 7", uuids.ParserOptions{Versions: []int{7, 1, 4}}, []string{"ietf1", "ietf4", "ietf7"}},
	} {
		parser, err := uuids.NewParser(tc.options)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		for name, text := range texts {
			_, err := parser.Parse(text)
			if want := slices.Contains(tc.admits, name); (err == nil) != want || parser.Valid(text) != want {
				t.Errorf("%s, %s: %v, want admitted: %v", tc.name, name, err, want)
			}
		}
	}
}

// A range of a larger text is read as a slice of it. What stands before and after changes no
// answer, and an index counts from the slice's start.
func TestARangeOfALargerText(t *testing.T) {
	for _, tc := range []struct {
		text       string
		wantReason uuids.Reason
		wantIndex  int
	}{
		{sample, "", 0},
		{sample[:20] + "x" + sample[21:], uuids.ReasonDigit, 20},
		{sample[:8] + "0" + sample[9:], uuids.ReasonSeparator, 8},
	} {
		for _, around := range [][2]string{{"", ""}, {"{", "}"}, {"id: ", ", next"}, {"\xff\xff", "é"}, {sample, sample}} {
			larger := around[0] + tc.text + around[1]
			from, to := len(around[0]), len(around[0])+len(tc.text)
			_, err := uuids.Parse(larger[from:to])
			if tc.wantReason == "" {
				if err != nil {
					t.Errorf("%q: %v", larger, err)
				}
				continue
			}
			if got, ok := errors.AsType[*uuids.SyntaxError](err); !ok || got.Reason != tc.wantReason || got.Index != tc.wantIndex {
				t.Errorf("%q: %v", larger, err)
			}
		}
	}
}

// 15 and 17 octets are no UUID. The conversion of a slice that the language has panics for 15 and
// drops the 17th in silence.
func TestOctetsOfAnotherNumber(t *testing.T) {
	for n := range 40 {
		octets := bytes.Repeat([]byte{0xab}, n)
		id, err := uuids.FromBytes(octets)
		if (err == nil) != (n == 16) {
			t.Errorf("%d octets: %v", n, err)
		}
		if err != nil && id != (uuid.UUID{}) {
			t.Errorf("%d octets: a UUID beside a refusal", n)
		}
	}
	if _, err := uuids.FromBytes(nil); err == nil {
		t.Error("nil octets are a UUID")
	}
	if err := func() (recovered any) {
		defer func() { recovered = recover() }()
		_ = uuid.UUID(make([]byte, 15))
		return nil
	}(); err == nil {
		t.Error("the host's conversion of 15 octets no longer panics")
	}
	seventeen := append(bytes.Repeat([]byte{1}, 16), 2)
	if id := uuid.UUID(seventeen); id != uuid.UUID(seventeen[:16]) {
		t.Error("the host's conversion of 17 octets no longer drops the last")
	}
	octets := bytes.Repeat([]byte{7}, 16)
	id, err := uuids.FromBytes(octets)
	if err != nil {
		t.Fatal(err)
	}
	octets[0] = 9
	if id[0] != 7 {
		t.Error("a UUID shares its octets with the caller's slice")
	}
}

func idOfOctet8(b byte) uuid.UUID {
	id := uuid.MustParse(sample)
	id[8] = b
	return id
}

// The variant is the leading bits of the ninth octet, 0, 10, 110 and 111, which are the first digit
// of the fourth group 0 to 7, 8 to b, c and d, and e and f.
func TestVariants(t *testing.T) {
	for b := range 256 {
		digit := "0123456789abcdef"[b>>4]
		var want uuids.Variant
		switch {
		case strings.IndexByte("01234567", digit) >= 0:
			want = uuids.VariantNCSCompatible
		case strings.IndexByte("89ab", digit) >= 0:
			want = uuids.VariantIETF
		case strings.IndexByte("cd", digit) >= 0:
			want = uuids.VariantMicrosoftCompatible
		default:
			want = uuids.VariantReservedFuture
		}
		if got := uuids.VariantOf(idOfOctet8(byte(b))); got != want {
			t.Errorf("octet %#02x: %s, want %s", b, got, want)
		}
	}
	if got := uuids.VariantOf(uuid.Nil()); got != uuids.VariantNCSCompatible {
		t.Errorf("the Nil UUID: %s", got)
	}
	if got := uuids.VariantOf(uuid.Max()); got != uuids.VariantReservedFuture {
		t.Errorf("the Max UUID: %s", got)
	}
	for v, text := range map[uuids.Variant]string{
		uuids.VariantNCSCompatible: "NCS_COMPATIBLE", uuids.VariantIETF: "IETF",
		uuids.VariantMicrosoftCompatible: "MICROSOFT_COMPATIBLE", uuids.VariantReservedFuture: "RESERVED_FUTURE",
	} {
		if string(v) != text {
			t.Errorf("%q is not the suite's text %q", v, text)
		}
	}
}

// A version is answered in the variant that RFC 9562 defines and in no other, as the field holds
// it: 0, and 9 to 15 among them.
func TestTheVersionIsOfTheIETFVariantAlone(t *testing.T) {
	for b := range 256 {
		for version := range 16 {
			id := idOfOctet8(byte(b))
			id[6] = byte(version<<4) | id[6]&0x0f
			got, ok := uuids.VersionOf(id)
			if want := b>>6 == 2; ok != want || ok && got != version || !ok && got != 0 {
				t.Errorf("octet %#02x, version %d: %d, %v", b, version, got, ok)
			}
		}
	}
	for _, id := range []uuid.UUID{uuid.Nil(), uuid.Max()} {
		if v, ok := uuids.VersionOf(id); ok {
			t.Errorf("%v has version %d", id, v)
		}
	}
}

// v1 makes a UUID of version 1 from a count of intervals, by the layout of RFC 9562 section 5.1 and
// not by the library's.
func makeV(version int, variant byte, high, mid, low uint64) uuid.UUID {
	var id uuid.UUID
	for i := range 4 {
		id[i] = byte(high >> (8 * (3 - i)))
	}
	id[4], id[5] = byte(mid>>8), byte(mid)
	id[6], id[7] = byte(version<<4)|byte(low>>8&0x0f), byte(low)
	id[8] = variant
	return id
}

func v1Of(ticks uint64) uuid.UUID {
	return makeV(1, 0x80, ticks&0xffffffff, ticks>>32&0xffff, ticks>>48)
}

// The time is answered for versions 1, 6 and 7 of the IETF variant and for no other.
func TestTheTimeIsOfThreeVersionsAlone(t *testing.T) {
	for b := range 256 {
		for version := range 16 {
			id := idOfOctet8(byte(b))
			id[6] = byte(version<<4) | id[6]&0x0f
			field, hasField := uuids.TimestampField(id)
			when, hasTime := uuids.TimeOf(id)
			want := b>>6 == 2 && (version == 1 || version == 6 || version == 7)
			if hasField != want || hasTime != want {
				t.Errorf("octet %#02x, version %d: %v, %v", b, version, hasField, hasTime)
			}
			if !want && (field != 0 || !when.IsZero()) {
				t.Errorf("octet %#02x, version %d: %d, %v beside none", b, version, field, when)
			}
		}
	}
}

const gregorianToUnix = 122192928000000000 // Intervals of 100 nanoseconds.

// A time and its milliseconds fall in the same millisecond: they round toward the past, down after
// 1970 and away from zero before it. A truncation would put -100 nanoseconds in the millisecond 0.
func TestMillisecondsRoundTowardThePast(t *testing.T) {
	for _, tc := range []struct {
		ticksFromEpoch int64
		nanos          int64
		millis         int64
	}{
		{0, 0, 0},
		{1, 100, 0},
		{9999, 999900, 0},
		{10000, 1000000, 1},
		{10001, 1000100, 1},
		{-1, -100, -1},
		{-9999, -999900, -1},
		{-10000, -1000000, -1},
		{-10001, -1000100, -2},
		{-gregorianToUnix, 0, -12219292800000}, // The first version 1 has no nanoseconds count in an int64.
	} {
		for _, id := range []uuid.UUID{
			v1Of(uint64(tc.ticksFromEpoch + gregorianToUnix)),
			makeV(6, 0x80, uint64(tc.ticksFromEpoch+gregorianToUnix)>>28, uint64(tc.ticksFromEpoch+gregorianToUnix)>>12&0xffff, uint64(tc.ticksFromEpoch+gregorianToUnix)&0xfff),
		} {
			when, ok := uuids.TimeOf(id)
			if !ok {
				t.Fatalf("%v has no time", id)
			}
			if got := when.UnixMilli(); got != tc.millis {
				t.Errorf("%d intervals from 1970: %d milliseconds, want %d", tc.ticksFromEpoch, got, tc.millis)
			}
			// The time is held exactly, in seconds and nanoseconds, where a count of nanoseconds
			// would not hold the first version 1.
			seconds, nanos := tc.nanos/1e9, tc.nanos%1e9
			if tc.nanos < 0 && nanos != 0 {
				seconds, nanos = seconds-1, nanos+1e9
			}
			if tc.ticksFromEpoch == -gregorianToUnix {
				seconds, nanos = -12219292800, 0
			}
			if want := time.Unix(seconds, nanos).UTC(); !when.Equal(want) {
				t.Errorf("%d intervals from 1970: %v, want %v", tc.ticksFromEpoch, when, want)
			}
			if when.Location() != time.UTC {
				t.Errorf("the time is in %v", when.Location())
			}
		}
	}
}

// A version 7 is read to the millisecond: the bits after the version, where its maker may have put
// a finer fraction, are no part of the time.
func TestVersion7IsReadToTheMillisecond(t *testing.T) {
	base := uuid.MustParse("017f22e2-79b0-7000-8000-000000000000")
	want, _ := uuids.TimeOf(base)
	for _, tail := range []string{"fff-bfff-ffffffffffff", "001-8000-000000000001", "abc-9234-56789abcdef0"} {
		id := uuid.MustParse("017f22e2-79b0-7" + tail)
		if got, ok := uuids.TimeOf(id); !ok || !got.Equal(want) || got.UnixMilli() != 1645557742000 {
			t.Errorf("%v: %v, %v", id, got, ok)
		}
	}
	if field, _ := uuids.TimestampField(base); field != 1645557742000 {
		t.Errorf("the field is %d", field)
	}
}

// The RFC contradicts itself over the order of version 1's fields. The vector of Appendix A.1 is
// followed: the lowest 32 bits come first, then the middle 16, then the highest 12.
func TestVersion1FollowsTheVector(t *testing.T) {
	id := uuid.MustParse("c232ab00-9414-11ec-b3c8-9f6bdeced846")
	field, _ := uuids.TimestampField(id)
	when, _ := uuids.TimeOf(id)
	if field != 0x1EC9414C232AB00 || !when.Equal(time.UnixMilli(1645557742000)) {
		t.Errorf("%#x, %v", field, when)
	}
	// Version 6 holds the same time with its bits in order.
	six := uuid.MustParse("1ec9414c-232a-6b00-b3c8-9f6bdeced846")
	if got, _ := uuids.TimestampField(six); got != 0x1EC9414C232AB00 {
		t.Errorf("version 6: %#x", got)
	}
}

// The text and the order are the standard library's. The suite holds them through the reader, and
// this test names them, so that a host that changes either is found.
func TestTheHostsOwnAnswers(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 9562))
	ids := make([]uuid.UUID, 500)
	for i := range ids {
		ids[i] = randomUUID(r)
	}
	for _, id := range ids {
		text := id.String()
		if text != strings.ToLower(text) || len(text) != 36 || !uuids.Valid(text) {
			t.Errorf("String gives %q", text)
		}
		if marshaled, err := id.MarshalText(); err != nil || string(marshaled) != text {
			t.Errorf("MarshalText gives %q, %v", marshaled, err)
		}
	}
	for i := range 2000 {
		a, b := ids[r.IntN(len(ids))], ids[r.IntN(len(ids))]
		if i%10 == 0 {
			b[0], b[1] = a[0], a[1]
		}
		if got, want := a.Compare(b), bytes.Compare(a[:], b[:]); got != want {
			t.Errorf("Compare(%v, %v) is %d, and the octets compare as %d", a, b, got, want)
		}
		if got, want := a.Compare(b), strings.Compare(a.String(), b.String()); got != want {
			t.Errorf("Compare(%v, %v) is %d, and the texts compare as %d", a, b, got, want)
		}
	}
	// The octets as unsigned numbers: the high bit of the first octet sorts last, and the high bit
	// of the ninth, which a comparison of signed halves would also put first.
	low, high := uuid.MustParse("7fffffff-ffff-ffff-ffff-ffffffffffff"), uuid.MustParse("80000000-0000-0000-0000-000000000000")
	if low.Compare(high) != -1 || high.Compare(low) != 1 || low.Compare(low) != 0 {
		t.Error("the order is not that of the octets as unsigned numbers")
	}
	low, high = uuid.MustParse("00000000-0000-0000-7fff-ffffffffffff"), uuid.MustParse("00000000-0000-0000-8000-000000000000")
	if low.Compare(high) != -1 {
		t.Error("the second half is compared as signed")
	}
	if uuid.Nil().Compare(uuid.Max()) != -1 || uuid.Nil() != (uuid.UUID{}) || uuid.Max().String() != "ffffffff-ffff-ffff-ffff-ffffffffffff" {
		t.Error("the Nil and the Max UUIDs are not the host's")
	}
	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, uuid.UUID.Compare)
	if !slices.IsSortedFunc(sorted, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) }) {
		t.Error("the order is not that of the text")
	}
}

func TestZeroValues(t *testing.T) {
	var parser uuids.Parser
	for _, text := range []string{sample, "00000000-0000-0000-0000-000000000000", "ffffffff-ffff-ffff-ffff-ffffffffffff"} {
		if _, err := parser.Parse(text); err != nil || !parser.Valid(text) {
			t.Errorf("the zero Parser refuses %q: %v", text, err)
		}
	}
	if _, err := parser.Parse(sample[1:]); err == nil || parser.Valid(sample[1:]) {
		t.Error("the zero Parser reads what is no UUID's")
	}
	made, err := uuids.NewParser(uuids.ParserOptions{})
	if err != nil || !reflect.DeepEqual(made, parser) {
		t.Errorf("a parser made of no option is not the zero one: %v", err)
	}
	for _, s := range []string{(&uuids.SyntaxError{}).Error(), (&uuids.ConstraintError{}).Error()} {
		if s == "" {
			t.Error("the zero error says nothing")
		}
	}
}

func TestWhatCannotBeCompared(t *testing.T) {
	if reflect.TypeFor[uuids.Parser]().Comparable() {
		t.Error("a Parser can be compared")
	}
}

// A version that an int of 64 bits holds and one of 32 would wrap to 4 is refused, where a caller
// has such an int.
func TestAVersionOfAnotherWidth(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("an int of 32 bits cannot hold it")
	}
	var wide int64 = 1 << 32 // An int of 32 bits cannot hold it, so it is made at run time.
	version := int(wide) + 4
	if _, err := uuids.NewParser(uuids.ParserOptions{Versions: []int{version}}); err == nil {
		t.Error("a version of 2^32 + 4 makes a parser")
	}
}

func TestOptions(t *testing.T) {
	const (
		emptyVariants = "uuids: Variants is empty, and admits nothing"
		emptyVersions = "uuids: Versions is empty, and admits nothing"
		noIETF        = "uuids: Versions is set, and Variants lacks IETF, the one variant with a version"
	)
	noVariant := func(v string) string {
		return "uuids: Variants holds " + strconv.Quote(v) + ", which is no variant"
	}
	noVersion := func(v int) string {
		return "uuids: Versions holds " + strconv.Itoa(v) + ", which is no version, 0 to 15"
	}
	ietf, ncs := []uuids.Variant{uuids.VariantIETF}, []uuids.Variant{uuids.VariantNCSCompatible}
	repeated := slices.Repeat([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, 3)
	for _, tc := range []struct {
		name    string
		options uuids.ParserOptions
		refused string // The whole message, and "" where the options make a parser.
	}{
		{"no option", uuids.ParserOptions{}, ""},
		{"nil lists", uuids.ParserOptions{Variants: nil, Versions: nil}, ""},
		{"an empty list of variants", uuids.ParserOptions{Variants: []uuids.Variant{}}, emptyVariants},
		{"an empty list of versions", uuids.ParserOptions{Versions: []int{}}, emptyVersions},
		{"an empty list beside a full one", uuids.ParserOptions{Variants: ietf, Versions: []int{}}, emptyVersions},
		{"an empty list of variants beside versions", uuids.ParserOptions{Variants: []uuids.Variant{}, Versions: []int{4}}, emptyVariants},
		{"a variant named twice", uuids.ParserOptions{Variants: []uuids.Variant{uuids.VariantIETF, uuids.VariantIETF}}, ""},
		{"a version named twice", uuids.ParserOptions{Versions: []int{4, 4, 4}}, ""},
		{"versions named three times, more than 16 of them", uuids.ParserOptions{Versions: repeated}, ""},
		{"one version named 40 times", uuids.ParserOptions{Versions: slices.Repeat([]int{4}, 40)}, ""},
		{"every variant", uuids.ParserOptions{Variants: []uuids.Variant{"NCS_COMPATIBLE", "IETF", "MICROSOFT_COMPATIBLE", "RESERVED_FUTURE"}}, ""},
		{"every version", uuids.ParserOptions{Versions: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, ""},
		{"a variant in lower case", uuids.ParserOptions{Variants: []uuids.Variant{"ietf"}}, noVariant("ietf")},
		{"a variant of no text", uuids.ParserOptions{Variants: []uuids.Variant{""}}, noVariant("")},
		{"a variant with a space", uuids.ParserOptions{Variants: []uuids.Variant{"IETF "}}, noVariant("IETF ")},
		{"a variant that is no variant among variants", uuids.ParserOptions{Variants: []uuids.Variant{"IETF", "RFC4122"}}, noVariant("RFC4122")},
		{"a version below 0", uuids.ParserOptions{Versions: []int{-1}}, noVersion(-1)},
		{"a version of 16", uuids.ParserOptions{Versions: []int{16}}, noVersion(16)},
		{"a version of 16 among others", uuids.ParserOptions{Versions: []int{4, 16}}, noVersion(16)},
		{"a version of 16 after more than 16", uuids.ParserOptions{Versions: append(slices.Clone(repeated), 16)}, noVersion(16)},
		{"the greatest int", uuids.ParserOptions{Versions: []int{math.MaxInt}}, noVersion(math.MaxInt)},
		{"the least int", uuids.ParserOptions{Versions: []int{math.MinInt}}, noVersion(math.MinInt)},
		{"versions beside variants that lack IETF", uuids.ParserOptions{Variants: ncs, Versions: []int{4}}, noIETF},
		{"version 0 beside variants that lack IETF", uuids.ParserOptions{Variants: []uuids.Variant{"MICROSOFT_COMPATIBLE", "RESERVED_FUTURE"}, Versions: []int{0}}, noIETF},
		{"a version of 16 beside variants that lack IETF", uuids.ParserOptions{Variants: ncs, Versions: []int{16}}, noVersion(16)},
		{"versions beside variants that have IETF", uuids.ParserOptions{Variants: []uuids.Variant{"NCS_COMPATIBLE", "IETF"}, Versions: []int{4}}, ""},
		{"variants alone that lack IETF", uuids.ParserOptions{Variants: ncs}, ""},
	} {
		parser, err := uuids.NewParser(tc.options)
		if tc.refused == "" {
			if err != nil {
				t.Errorf("%s: %v", tc.name, err)
			}
			continue
		}
		if err == nil || err.Error() != tc.refused {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.refused)
			continue
		}
		if _, isSyntax := errors.AsType[*uuids.SyntaxError](err); isSyntax {
			t.Errorf("%s: options are refused with the error of a text", tc.name)
		}
		if _, isConstraint := errors.AsType[*uuids.ConstraintError](err); isConstraint {
			t.Errorf("%s: options are refused with the error of a UUID", tc.name)
		}
		// The parser beside the error is the zero one, which admits every UUID, and no half-built
		// one.
		if !reflect.DeepEqual(parser, uuids.Parser{}) {
			t.Errorf("%s: the parser beside the error is %+v", tc.name, parser)
		}
		for _, text := range []string{sample, "00000000-0000-0000-0000-000000000000",
			"ffffffff-ffff-ffff-ffff-ffffffffffff", "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"} {
			if _, err := parser.Parse(text); err != nil || !parser.Valid(text) {
				t.Errorf("%s: the parser beside the error refuses %s: %v", tc.name, text, err)
			}
		}
	}
}

// A list is a set: a thing named twice admits what it would named once, in any order.
func TestAListIsASet(t *testing.T) {
	once, err := uuids.NewParser(uuids.ParserOptions{Variants: []uuids.Variant{"IETF", "NCS_COMPATIBLE"}, Versions: []int{7, 4}})
	if err != nil {
		t.Fatal(err)
	}
	twice, err := uuids.NewParser(uuids.ParserOptions{
		Variants: []uuids.Variant{"NCS_COMPATIBLE", "IETF", "IETF", "NCS_COMPATIBLE"}, Versions: []int{4, 4, 7, 7, 4}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(once, twice) {
		t.Error("a list that names a thing twice makes another parser")
	}
	for _, text := range []string{
		"919108f7-52d1-4320-9bac-f847db4148a8", "017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
		"c232ab00-9414-11ec-b3c8-9f6bdeced846", "00000000-0000-0000-0000-000000000000",
		"ffffffff-ffff-ffff-ffff-ffffffffffff", "00000000-0000-4000-8000-000000000000",
	} {
		_, a := once.Parse(text)
		_, b := twice.Parse(text)
		if (a == nil) != (b == nil) {
			t.Errorf("%s: %v and %v", text, a, b)
		}
	}
}

// The options judge the variants first, and then the versions, which no UUID of another variant
// than the IETF's has.
func TestWhichOptionRefuses(t *testing.T) {
	parser, err := uuids.NewParser(uuids.ParserOptions{
		Variants: []uuids.Variant{"IETF", "NCS_COMPATIBLE"}, Versions: []int{4}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		text string
		want uuids.Constraint
	}{
		{"919108f7-52d1-4320-9bac-f847db4148a8", ""},
		{"017f22e2-79b0-7cc3-98c4-dc0c0c07398f", uuids.ConstraintVersions},
		{"00000000-0000-0000-0000-000000000000", uuids.ConstraintVersions}, // Of a variant that is admitted, with no version.
		{"00000000-0000-4000-c000-000000000000", uuids.ConstraintVariants},
		{"ffffffff-ffff-4fff-ffff-ffffffffffff", uuids.ConstraintVariants},
	} {
		id, err := parser.Parse(tc.text)
		constraint, isConstraint := errors.AsType[*uuids.ConstraintError](err)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.text, err)
		case tc.want != "" && (!isConstraint || constraint.Constraint != tc.want):
			t.Errorf("%s: %v", tc.text, err)
		case tc.want != "" && id != (uuid.UUID{}):
			t.Errorf("%s: a UUID beside a refusal", tc.text)
		}
	}
	// A text that is no UUID's is refused for that, before an option is judged.
	if _, err := parser.Parse("00000000-0000-0000-0000-00000000000"); !errors.As(err, new(*uuids.SyntaxError)) {
		t.Errorf("got %v", err)
	}
}

// A parser holds none of the caller's slices, so what the caller does to them afterwards changes
// nothing, and none of the caller's lists is changed by the making, sorted least of all.
func TestAParserKeepsNoSlice(t *testing.T) {
	variants := []uuids.Variant{uuids.VariantMicrosoftCompatible, uuids.VariantIETF, uuids.VariantNCSCompatible}
	versions := []int{7, 4, 7, 1}
	wantVariants, wantVersions := slices.Clone(variants), slices.Clone(versions)
	parser, err := uuids.NewParser(uuids.ParserOptions{Variants: variants, Versions: versions})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(variants, wantVariants) || !slices.Equal(versions, wantVersions) {
		t.Errorf("the lists are now %v and %v", variants, versions)
	}
	variants[1], versions[0], versions[1] = uuids.VariantReservedFuture, 9, 9
	for text, want := range map[string]bool{
		"919108f7-52d1-4320-9bac-f847db4148a8": true, "017f22e2-79b0-7cc3-98c4-dc0c0c07398f": true,
		"c232ab00-9414-11ec-b3c8-9f6bdeced846": true, "00000000-0000-9000-8000-000000000000": false,
		"00000000-0000-0000-0000-000000000000": false, "ffffffff-ffff-ffff-ffff-ffffffffffff": false,
	} {
		if parser.Valid(text) != want {
			t.Errorf("%s: a change of the caller's lists changed the parser", text)
		}
	}
}

// A parser is a value that no goroutine changes, so copies and calls from several goroutines
// agree.
func TestAParserIsAValue(t *testing.T) {
	parser, _ := uuids.NewParser(uuids.ParserOptions{Versions: []int{4}})
	copied := parser
	if copied.Valid("017f22e2-79b0-7cc3-98c4-dc0c0c07398f") || !copied.Valid("919108f7-52d1-4320-9bac-f847db4148a8") {
		t.Error("a copy answers otherwise")
	}
}
