package uuids_test

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

// sameRefusal says whether got is the refusal want, of a text shift bytes further into a larger
// one: the same type, the same reason at the index shifted, or the same option.
func sameRefusal(got, want error, shift int) bool {
	switch want := want.(type) {
	case *uuids.SyntaxError:
		got, ok := got.(*uuids.SyntaxError)
		return ok && got.Reason == want.Reason && got.Index == want.Index+shift
	case *uuids.ConstraintError:
		got, ok := got.(*uuids.ConstraintError)
		return ok && *got == *want
	}
	return got == want
}

// checkForms holds every read, check and write of a text by a format to what its Parse answered:
// the reads of a range and of octets inside a larger text, the quiet reads, the reads by a value
// function and of the text as given, AppendString, and each check. A text read is written in lower
// case by Append and AppendHalves, and read back as the same UUID.
func checkForms(t *testing.T, f *uuids.Format, text string, id uuid.UUID, err error) {
	t.Helper()
	whole := pad + text + pad
	from, to := len(pad), len(pad)+len(text)
	octets := []byte(whole)
	read := err == nil
	for name, got := range map[string]struct {
		id    uuid.UUID
		err   error
		shift int
	}{
		"ParseRange":      {first(f.ParseRange(whole, from, to)), second(f.ParseRange(whole, from, to)), from},
		"ParseBytes":      {first(f.ParseBytes(octets, from, to)), second(f.ParseBytes(octets, from, to)), from},
		"ParseValue":      {first(uuids.ParseValue(f, text, ofHalves)), second(uuids.ParseValue(f, text, ofHalves)), 0},
		"ParseValueRange": {first(uuids.ParseValueRange(f, whole, from, to, ofHalves)), second(uuids.ParseValueRange(f, whole, from, to, ofHalves)), from},
		"ParseValueBytes": {first(uuids.ParseValueBytes(f, octets, from, to, ofHalves)), second(uuids.ParseValueBytes(f, octets, from, to, ofHalves)), from},
	} {
		if got.id != id || !sameRefusal(got.err, err, got.shift) {
			t.Fatalf("%q: %s answers %v, %v, and Parse %v, %v", text, name, got.id, got.err, id, err)
		}
	}
	for name, got := range map[string]struct {
		id uuid.UUID
		ok bool
	}{
		"TryParse":           pair(f.TryParse(text)),
		"TryParseRange":      pair(f.TryParseRange(whole, from, to)),
		"TryParseBytes":      pair(f.TryParseBytes(octets, from, to)),
		"TryParseValue":      pair(uuids.TryParseValue(f, text, ofHalves)),
		"TryParseValueRange": pair(uuids.TryParseValueRange(f, whole, from, to, ofHalves)),
		"TryParseValueBytes": pair(uuids.TryParseValueBytes(f, octets, from, to, ofHalves)),
	} {
		if got.id != id || got.ok != read {
			t.Fatalf("%q: %s answers %v, %v, and Parse %v, %v", text, name, got.id, got.ok, id, err)
		}
	}
	for name, valid := range map[string]bool{
		"Valid": f.Valid(text), "ValidRange": f.ValidRange(whole, from, to),
		"ValidBytes": f.ValidBytes(octets, from, to), "WritableString": f.WritableString(text),
	} {
		if valid != read {
			t.Fatalf("%q: %s answers %v, and Parse %v", text, name, valid, err)
		}
	}
	want := ""
	if read {
		want = text
	}
	for name, got := range map[string]struct {
		text  string
		err   error
		shift int
	}{
		"ParseString":      {first(f.ParseString(text)), second(f.ParseString(text)), 0},
		"ParseStringRange": {first(f.ParseStringRange(whole, from, to)), second(f.ParseStringRange(whole, from, to)), from},
		"ParseStringBytes": {first(f.ParseStringBytes(octets, from, to)), second(f.ParseStringBytes(octets, from, to)), from},
	} {
		if got.text != want || !sameRefusal(got.err, err, got.shift) {
			t.Fatalf("%q: %s answers %q, %v, and Parse %v", text, name, got.text, got.err, err)
		}
	}
	for name, got := range map[string]struct {
		id string
		ok bool
	}{
		"TryParseString":      pair(f.TryParseString(text)),
		"TryParseStringRange": pair(f.TryParseStringRange(whole, from, to)),
		"TryParseStringBytes": pair(f.TryParseStringBytes(octets, from, to)),
	} {
		if got.id != want || got.ok != read {
			t.Fatalf("%q: %s answers %q, %v, and Parse %v", text, name, got.id, got.ok, err)
		}
	}
	written, werr := f.AppendString([]byte("x"), text)
	if string(written) != "x"+want || !sameRefusal(werr, err, 0) {
		t.Fatalf("%q: AppendString writes %q, %v, and Parse %v", text, written, werr, err)
	}
	if read {
		checkWrite(t, f, id, "")
	}
}

func first[T, U any](a T, _ U) T { return a }

func pair[T any](a T, ok bool) struct {
	id T
	ok bool
} {
	return struct {
		id T
		ok bool
	}{a, ok}
}

// The zero Format is none that a caller made, and every method of it panics, naming the
// constructor: it would otherwise read with no option, a format the caller did not ask for. A nil
// *Format panics as Go does.
func TestTheZeroFormatPanics(t *testing.T) {
	id := uuid.MustParse(sample)
	calls := func(f *uuids.Format) map[string]func() {
		return map[string]func(){
			"Parse":               func() { _, _ = f.Parse(sample) },
			"ParseRange":          func() { _, _ = f.ParseRange(sample, 0, 36) },
			"ParseBytes":          func() { _, _ = f.ParseBytes([]byte(sample), 0, 36) },
			"TryParse":            func() { _, _ = f.TryParse(sample) },
			"TryParseRange":       func() { _, _ = f.TryParseRange(sample, 0, 36) },
			"TryParseBytes":       func() { _, _ = f.TryParseBytes([]byte(sample), 0, 36) },
			"ParseString":         func() { _, _ = f.ParseString(sample) },
			"ParseStringRange":    func() { _, _ = f.ParseStringRange(sample, 0, 36) },
			"ParseStringBytes":    func() { _, _ = f.ParseStringBytes([]byte(sample), 0, 36) },
			"TryParseString":      func() { _, _ = f.TryParseString(sample) },
			"TryParseStringRange": func() { _, _ = f.TryParseStringRange(sample, 0, 36) },
			"TryParseStringBytes": func() { _, _ = f.TryParseStringBytes([]byte(sample), 0, 36) },
			"Valid":               func() { _ = f.Valid(sample) },
			"ValidRange":          func() { _ = f.ValidRange(sample, 0, 36) },
			"ValidBytes":          func() { _ = f.ValidBytes([]byte(sample), 0, 36) },
			"ParseValue":          func() { _, _ = uuids.ParseValue(f, sample, ofHalves) },
			"TryParseValueBytes":  func() { _, _ = uuids.TryParseValueBytes(f, []byte(sample), 0, 36, ofHalves) },
			"Append":              func() { _, _ = f.Append(nil, id) },
			"AppendHalves":        func() { _, _ = f.AppendHalves(nil, 1, 2) },
			"AppendString":        func() { _, _ = f.AppendString(nil, sample) },
			"Writable":            func() { _ = f.Writable(id) },
			"WritableHalves":      func() { _ = f.WritableHalves(1, 2) },
			"WritableString":      func() { _ = f.WritableString(sample) },
			"Variants":            func() { _, _ = f.Variants() },
			"Versions":            func() { _, _ = f.Versions() },
			"Form":                func() { _ = f.Form() },
		}
	}
	const message = "uuids: the zero Format reads and writes nothing; NewFormat makes one"
	for _, zero := range []*uuids.Format{{}, new(uuids.Format)} {
		for name, call := range calls(zero) {
			if got := recovered(call); got != message {
				t.Errorf("%s of the zero Format: %v", name, got)
			}
		}
	}
	for name, call := range calls(nil) {
		if got := recovered(call); got == nil {
			t.Errorf("%s of a nil *Format answers", name)
		}
	}
}

// recovered answers what call panics with, or nil where it returns.
func recovered(call func()) (got any) {
	defer func() { got = recover() }()
	call()
	return nil
}

// A range out of the text panics, with the library's message, before any byte is read: from below
// 0, to below from, and to past len(text). A []byte of spare capacity that holds a UUID past its
// length is the case a slice expression alone would read, since it checks against the capacity.
func TestARangeOutOfTheTextPanics(t *testing.T) {
	f := uuids.Standard
	held := []byte(sample + sample)[:20] // Its capacity holds the rest of a UUID past its length.
	for _, r := range []struct {
		text     string
		octets   []byte
		from, to int
		message  string
	}{
		{sample, []byte(sample), -1, 35, "uuids: the range [-1:35] is out of a text of 36 bytes"},
		{sample, []byte(sample), 5, 4, "uuids: the range [5:4] is out of a text of 36 bytes"},
		{sample, []byte(sample), 0, 37, "uuids: the range [0:37] is out of a text of 36 bytes"},
		{sample[:20], held, 0, 36, "uuids: the range [0:36] is out of a text of 20 bytes"},
	} {
		text, octets, from, to := r.text, r.octets, r.from, r.to
		for name, call := range map[string]func(){
			"ParseRange":          func() { _, _ = f.ParseRange(text, from, to) },
			"TryParseRange":       func() { _, _ = f.TryParseRange(text, from, to) },
			"ParseStringRange":    func() { _, _ = f.ParseStringRange(text, from, to) },
			"TryParseStringRange": func() { _, _ = f.TryParseStringRange(text, from, to) },
			"ValidRange":          func() { _ = f.ValidRange(text, from, to) },
			"ParseValueRange":     func() { _, _ = uuids.ParseValueRange(f, text, from, to, ofHalves) },
			"TryParseValueRange":  func() { _, _ = uuids.TryParseValueRange(f, text, from, to, ofHalves) },
			"ParseBytes":          func() { _, _ = f.ParseBytes(octets, from, to) },
			"TryParseBytes":       func() { _, _ = f.TryParseBytes(octets, from, to) },
			"ParseStringBytes":    func() { _, _ = f.ParseStringBytes(octets, from, to) },
			"TryParseStringBytes": func() { _, _ = f.TryParseStringBytes(octets, from, to) },
			"ValidBytes":          func() { _ = f.ValidBytes(octets, from, to) },
			"ParseValueBytes":     func() { _, _ = uuids.ParseValueBytes(f, octets, from, to, ofHalves) },
			"TryParseValueBytes":  func() { _, _ = uuids.TryParseValueBytes(f, octets, from, to, ofHalves) },
		} {
			if got := recovered(call); got != r.message {
				t.Errorf("%s of [%d:%d]: %v", name, from, to, got)
			}
		}
	}
	// The same range within the length is read, to the length's end and not past it.
	if _, err := f.ParseBytes(held, 0, 20); !sameRefusal(err, &uuids.SyntaxError{Reason: uuids.ReasonLength, Index: 20}, 0) {
		t.Errorf("the 20 bytes: %v", err)
	}
}

// A nil value function is the caller's fault, and panics in every form of the read, before any
// text is judged.
func TestANilValueFunctionPanics(t *testing.T) {
	const message = "uuids: the value function is nil"
	var none func(uint64, uint64) int
	for name, call := range map[string]func(){
		"ParseValue":         func() { _, _ = uuids.ParseValue(uuids.Standard, "x", none) },
		"ParseValueRange":    func() { _, _ = uuids.ParseValueRange(uuids.Standard, "x", 0, 1, none) },
		"ParseValueBytes":    func() { _, _ = uuids.ParseValueBytes(uuids.Standard, []byte("x"), 0, 1, none) },
		"TryParseValue":      func() { _, _ = uuids.TryParseValue(uuids.Standard, sample, none) },
		"TryParseValueRange": func() { _, _ = uuids.TryParseValueRange(uuids.Standard, sample, 0, 36, none) },
		"TryParseValueBytes": func() { _, _ = uuids.TryParseValueBytes(uuids.Standard, []byte(sample), 0, 36, none) },
	} {
		if got := recovered(call); got != message {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// The value function is called once, after the text and the options are judged, and never for a
// text refused; what it answers is the read's, a nil slice among them.
func TestTheValueFunctionIsCalledOnceForATextRead(t *testing.T) {
	f, err := uuids.NewFormat(uuids.Options{Versions: []int{4}})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	count := func(most, least uint64) []byte { calls++; return nil }
	for _, text := range []string{"x", sample, "919108f7-52d1-4320-9bac-f847db4148a8"} {
		calls = 0
		got, err := uuids.ParseValue(f, text, count)
		_, ok := uuids.TryParseValue(f, text, count)
		if want := 0; err == nil {
			want = 2
			if calls != want || got != nil || !ok {
				t.Errorf("%q: %d calls, %v", text, calls, got)
			}
		} else if calls != want || ok {
			t.Errorf("%q: %d calls for a text refused", text, calls)
		}
	}
}

// The accessors answer the options as they hold in the format, each set once and in its order,
// and a slice the caller may change. A format made again of them reads and writes as the first.
func TestTheAccessors(t *testing.T) {
	if v, ok := uuids.Standard.Variants(); v != nil || ok {
		t.Errorf("Standard's variants: %v, %v", v, ok)
	}
	if v, ok := uuids.Standard.Versions(); v != nil || ok {
		t.Errorf("Standard's versions: %v, %v", v, ok)
	}
	f, err := uuids.NewFormat(uuids.Options{
		Variants: []uuids.Variant{uuids.VariantReservedFuture, uuids.VariantIETF, uuids.VariantIETF},
		Versions: []int{7, 4, 7, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	variants, ok := f.Variants()
	if !ok || !slices.Equal(variants, []uuids.Variant{uuids.VariantIETF, uuids.VariantReservedFuture}) {
		t.Errorf("variants %v, %v", variants, ok)
	}
	versions, ok := f.Versions()
	if !ok || !slices.Equal(versions, []int{0, 4, 7}) {
		t.Errorf("versions %v, %v", versions, ok)
	}
	again, err := uuids.NewFormat(uuids.Options{Variants: variants, Versions: versions})
	if err != nil {
		t.Fatal(err)
	}
	variants[0], versions[0] = uuids.VariantNCSCompatible, 9
	if v, _ := f.Variants(); v[0] != uuids.VariantIETF {
		t.Error("a change of the slice answered changes the format")
	}
	// Each version and each variant alone is answered as it is.
	for v := range 16 {
		f, err := uuids.NewFormat(uuids.Options{Versions: []int{v}})
		if got, ok := f.Versions(); err != nil || !ok || !slices.Equal(got, []int{v}) {
			t.Errorf("Versions of %d: %v, %v", v, got, err)
		}
	}
	for _, v := range []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF,
		uuids.VariantMicrosoftCompatible, uuids.VariantReservedFuture} {
		f, err := uuids.NewFormat(uuids.Options{Variants: []uuids.Variant{v}})
		if got, ok := f.Variants(); err != nil || !ok || !slices.Equal(got, []uuids.Variant{v}) {
			t.Errorf("Variants of %s: %v, %v", v, got, err)
		}
	}
	r := rand.New(rand.NewPCG(5, 9562))
	for range 2000 {
		id := randomUUID(r)
		_, a := f.Parse(id.String())
		_, b := again.Parse(id.String())
		if !reflect.DeepEqual(a, b) || f.Writable(id) != again.Writable(id) {
			t.Fatalf("%v: %v and %v", id, a, b)
		}
	}
}

// recording is a caller's refusal of a read and of a write that keeps what it is handed and
// answers an error of its own.
type recording struct{ handed []any }

var errRecorded = errors.New("the caller's own")

type readRecording struct{ *recording }

func (r readRecording) Syntax(text string, from, to int, f *uuids.Format, reason uuids.Reason, index int) error {
	r.handed = []any{"Syntax", text, from, to, f, reason, index}
	return errRecorded
}

func (r readRecording) Constraint(text string, from, to int, f *uuids.Format, c uuids.Constraint,
	variant uuids.Variant, version int) error {
	r.handed = []any{"Constraint", text, from, to, f, c, variant, version}
	return errRecorded
}

type writeRecording struct{ *recording }

func (r writeRecording) Syntax(text string, f *uuids.Format, reason uuids.Reason, index int) error {
	r.handed = []any{"Syntax", text, f, reason, index}
	return errRecorded
}

func (r writeRecording) Constraint(text string, f *uuids.Format, c uuids.Constraint, variant uuids.Variant,
	version int) error {
	r.handed = []any{"Constraint", text, f, c, variant, version}
	return errRecorded
}

// A caller's refusal is handed what its interface says, and its error is the one returned, as it
// is. A read's is handed the text, the range, the format, and the reason and the index into the
// text, or the option and the UUID's variant and the four bits of its version field; a read of
// octets the array to the range's end as a string. A write's is handed text and never the value:
// the caller's own of AppendString, and the lower-case spelling of a UUID written. The variant and
// the version bits are the value's own, for a UUID of each variant and of a version listed and
// not.
func TestACallersRefusalIsHandedWhatItSays(t *testing.T) {
	rec := &recording{}
	f, err := uuids.NewFormat(uuids.Options{
		Variants: []uuids.Variant{uuids.VariantIETF, uuids.VariantNCSCompatible}, Versions: []int{4},
		ReadRefusal: readRecording{rec}, WriteRefusal: writeRecording{rec},
	})
	if err != nil {
		t.Fatal(err)
	}
	expect := func(name string, err error, want ...any) {
		t.Helper()
		if err != errRecorded || !reflect.DeepEqual(rec.handed, want) {
			t.Errorf("%s: %v, handed %v, want %v", name, err, rec.handed, want)
		}
		rec.handed = nil
	}
	larger := "\U0001F600=" + sample[:20] + "x" + sample[21:] + ";"
	expect("Parse", second(f.Parse(sample[:9])), "Syntax", sample[:9], 0, 9, f, uuids.ReasonLength, 9)
	expect("ParseRange", second(f.ParseRange(larger, 5, 41)), "Syntax", larger, 5, 41, f, uuids.ReasonDigit, 25)
	expect("ParseBytes", second(f.ParseBytes([]byte(larger), 5, 41)), "Syntax", larger[:41], 5, 41, f,
		uuids.ReasonDigit, 25)
	expect("ParseStringRange", second(f.ParseStringRange(larger, 5, 41)), "Syntax", larger, 5, 41, f,
		uuids.ReasonDigit, 25)
	expect("ParseValueBytes", second(uuids.ParseValueBytes(f, []byte(larger), 5, 41, ofHalves)),
		"Syntax", larger[:41], 5, 41, f, uuids.ReasonDigit, 25)
	expect("AppendString", second(f.AppendString(nil, "{"+sample+"}")), "Syntax", "{"+sample+"}", f,
		uuids.ReasonDigit, 0)
	for _, tc := range []struct {
		text       string
		constraint uuids.Constraint
		variant    uuids.Variant
		version    int
	}{
		{"00000000-0000-c000-0000-000000000000", uuids.ConstraintVersions, uuids.VariantNCSCompatible, 12},
		{"00000000-0000-4000-c000-000000000000", uuids.ConstraintVariants, uuids.VariantMicrosoftCompatible, 4},
		{"FFFFFFFF-FFFF-1FFF-FFFF-FFFFFFFFFFFF", uuids.ConstraintVariants, uuids.VariantReservedFuture, 1},
		{"017F22E2-79B0-7CC3-98C4-DC0C0C07398F", uuids.ConstraintVersions, uuids.VariantIETF, 7},
		{"919108f7-52d1-0320-bbac-f847db4148a8", uuids.ConstraintVersions, uuids.VariantIETF, 0},
	} {
		id := uuid.MustParse(tc.text)
		lower := strings.ToLower(tc.text)
		around := "\xff" + tc.text + "0"
		most, least := halvesOf(id)
		expect("Parse", second(f.Parse(tc.text)), "Constraint", tc.text, 0, 36, f, tc.constraint, tc.variant, tc.version)
		expect("ParseRange", second(f.ParseRange(around, 1, 37)), "Constraint", around, 1, 37, f, tc.constraint,
			tc.variant, tc.version)
		expect("ParseBytes", second(f.ParseBytes([]byte(around), 1, 37)), "Constraint", around[:37], 1, 37, f,
			tc.constraint, tc.variant, tc.version)
		expect("Append", second(f.Append(nil, id)), "Constraint", lower, f, tc.constraint, tc.variant, tc.version)
		expect("AppendHalves", second(f.AppendHalves(nil, most, least)), "Constraint", lower, f, tc.constraint,
			tc.variant, tc.version)
		expect("AppendString", second(f.AppendString(nil, tc.text)), "Constraint", tc.text, f, tc.constraint,
			tc.variant, tc.version)
		if variant := uuids.VariantOf(id); variant != tc.variant {
			t.Errorf("%s: the variant handed is not the value's, %s", tc.text, variant)
		}
		if version, ok := uuids.VersionOf(id); ok != (tc.variant == uuids.VariantIETF) || ok && version != tc.version {
			t.Errorf("%s: the version handed is not the value's, %d", tc.text, version)
		}
	}
	// No refusal is called by a quiet read or a check, of a text or of a value.
	for _, text := range []string{"x", "00000000-0000-c000-0000-000000000000"} {
		f.TryParse(text)
		f.Valid(text)
		f.WritableString(text)
		uuids.TryParseValue(f, text, ofHalves)
		f.Writable(uuid.Nil())
		f.WritableHalves(0, 0)
		if rec.handed != nil {
			t.Errorf("%q: a refusal is called: %v", text, rec.handed)
		}
	}
	// The library's own refusal of a write holds the option alone, and nothing of the value.
	library, _ := uuids.NewFormat(uuids.Options{Versions: []int{4}})
	_, err = library.Append(nil, uuid.Max())
	if refusal, ok := err.(*uuids.ConstraintError); !ok || *refusal != (uuids.ConstraintError{Constraint: uuids.ConstraintVersions}) {
		t.Errorf("the library's write refusal is %#v", err)
	}
}

// nilAnswer is a refusal that answers a nil error: a read or a write that took it for a success
// would answer the zero UUID as read, or write nothing as written.
type nilAnswer struct{}

func (nilAnswer) Syntax(string, int, int, *uuids.Format, uuids.Reason, int) error { return nil }
func (nilAnswer) Constraint(string, int, int, *uuids.Format, uuids.Constraint, uuids.Variant, int) error {
	return nil
}

type nilWriteAnswer struct{}

func (nilWriteAnswer) Syntax(string, *uuids.Format, uuids.Reason, int) error { return nil }
func (nilWriteAnswer) Constraint(string, *uuids.Format, uuids.Constraint, uuids.Variant, int) error {
	return nil
}

// A refusal that answers a nil error is the caller's fault, and panics, naming the method.
func TestARefusalThatAnswersNilPanics(t *testing.T) {
	f, err := uuids.NewFormat(uuids.Options{Versions: []int{4}, ReadRefusal: nilAnswer{}, WriteRefusal: nilWriteAnswer{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		call func()
		want string
	}{
		{"a read's Syntax", func() { _, _ = f.Parse("x") }, "uuids: the ReadRefusal's Syntax answered a nil error"},
		{"a read's Constraint", func() { _, _ = f.Parse(sample) }, "uuids: the ReadRefusal's Constraint answered a nil error"},
		{"a write's Syntax", func() { _, _ = f.AppendString(nil, "x") }, "uuids: the WriteRefusal's Syntax answered a nil error"},
		{"a write's Constraint", func() { _, _ = f.Append(nil, uuid.Nil()) }, "uuids: the WriteRefusal's Constraint answered a nil error"},
	} {
		if got := recovered(tc.call); got != tc.want {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}

// typedNil is a refusal held in its interface as a nil pointer. It is a refusal the caller gave,
// and the format calls it as it is.
type typedNil struct{}

func (*typedNil) Syntax(string, int, int, *uuids.Format, uuids.Reason, int) error { return errRecorded }
func (*typedNil) Constraint(string, int, int, *uuids.Format, uuids.Constraint, uuids.Variant, int) error {
	return errRecorded
}

type typedNilWrite struct{}

func (*typedNilWrite) Syntax(string, *uuids.Format, uuids.Reason, int) error { return errRecorded }
func (*typedNilWrite) Constraint(string, *uuids.Format, uuids.Constraint, uuids.Variant, int) error {
	return errRecorded
}

func TestATypedNilRefusalIsCalled(t *testing.T) {
	var none *typedNil
	var noWrite *typedNilWrite
	f, err := uuids.NewFormat(uuids.Options{Versions: []int{4}, ReadRefusal: none, WriteRefusal: noWrite})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Parse("x"); err != errRecorded {
		t.Errorf("%v", err)
	}
	if _, err := f.Parse(sample); err != errRecorded {
		t.Errorf("%v", err)
	}
	if _, err := f.AppendString(nil, "x"); err != errRecorded {
		t.Errorf("%v", err)
	}
	if _, err := f.Append(nil, uuid.Nil()); err != errRecorded {
		t.Errorf("%v", err)
	}
}

// A refused write answers dst as it was given: its length, its contents, its array, and nothing
// written past its length in the spare capacity either, under the library's refusal and a
// caller's. A write that succeeds changes nothing below len(dst), and writes no more than 36 bytes
// past it.
func TestAWriteLeavesWhatDstHeld(t *testing.T) {
	rec := &recording{}
	formats := map[string]*uuids.Format{}
	for name, o := range map[string]uuids.Options{
		"the library's": {Versions: []int{4}},
		"a caller's":    {Versions: []int{4}, WriteRefusal: writeRecording{rec}},
	} {
		f, err := uuids.NewFormat(o)
		if err != nil {
			t.Fatal(err)
		}
		formats[name] = f
	}
	refused, admitted := uuid.MustParse(sample), uuid.MustParse("919108f7-52d1-4320-9bac-f847db4148a8")
	for name, f := range formats {
		for _, write := range []struct {
			name    string
			call    func([]byte) ([]byte, error)
			refuses bool
		}{
			{"Append", func(dst []byte) ([]byte, error) { return f.Append(dst, refused) }, true},
			{"AppendHalves", func(dst []byte) ([]byte, error) { m, l := halvesOf(refused); return f.AppendHalves(dst, m, l) }, true},
			{"AppendString", func(dst []byte) ([]byte, error) { return f.AppendString(dst, sample) }, true},
			{"AppendString of no UUID", func(dst []byte) ([]byte, error) { return f.AppendString(dst, sample[1:]) }, true},
			{"Append admitted", func(dst []byte) ([]byte, error) { return f.Append(dst, admitted) }, false},
			{"AppendHalves admitted", func(dst []byte) ([]byte, error) { m, l := halvesOf(admitted); return f.AppendHalves(dst, m, l) }, false},
			{"AppendString admitted", func(dst []byte) ([]byte, error) { return f.AppendString(dst, admitted.String()) }, false},
		} {
			backing := bytes.Repeat([]byte{'#'}, 100)
			copy(backing, "held")
			dst := backing[:4]
			got, err := write.call(dst)
			if write.refuses {
				if err == nil || len(got) != 4 || cap(got) != 100 || &got[0] != &backing[0] ||
					string(backing) != "held"+strings.Repeat("#", 96) {
					t.Errorf("%s, %s: %q, %v, and the array holds %q", name, write.name, got, err, backing)
				}
				continue
			}
			if err != nil || string(got) != "held"+admitted.String() || &got[0] != &backing[0] ||
				string(backing[40:]) != strings.Repeat("#", 60) {
				t.Errorf("%s, %s: %q, %v, and the array holds %q", name, write.name, got, err, backing)
			}
		}
	}
	// A nil dst is written to as an empty one, and the zero uuid.UUID is the Nil UUID.
	if got, err := uuids.Standard.Append(nil, uuid.UUID{}); err != nil || string(got) != "00000000-0000-0000-0000-000000000000" {
		t.Errorf("%q, %v", got, err)
	}
	if got, err := uuids.Standard.AppendHalves(nil, 0, 0); err != nil || string(got) != uuid.Nil().String() {
		t.Errorf("%q, %v", got, err)
	}
	// A text that is no UTF-8 is a text the read refuses, at its first fault, and nothing panics.
	for _, tc := range []struct {
		text   string
		reason uuids.Reason
		index  int
	}{
		{"\xff" + sample[1:], uuids.ReasonDigit, 0},
		{sample[:35] + "\xff", uuids.ReasonDigit, 35},
		{sample[:20] + "\xed\xa0\x80" + sample[23:], uuids.ReasonDigit, 20},
		{sample[:23] + "\xc3\xa9" + sample[24:], uuids.ReasonSeparator, 23},
		{sample + "\xff", uuids.ReasonLength, 36},
		{"", uuids.ReasonLength, 0},
	} {
		got, err := uuids.Standard.AppendString([]byte("held"), tc.text)
		if string(got) != "held" || !sameRefusal(err, &uuids.SyntaxError{Reason: tc.reason, Index: tc.index}, 0) ||
			uuids.Standard.WritableString(tc.text) {
			t.Errorf("AppendString of %q: %q, %v", tc.text, got, err)
		}
	}
}

// Nothing of the caller's is kept: a UUID read of octets is a value, and the text answered of
// octets is a copy, so a change of the array afterwards changes neither.
func TestAReadOfOctetsKeepsNoReference(t *testing.T) {
	octets := []byte("=" + sample)
	id, _ := uuids.Standard.ParseBytes(octets, 1, 37)
	text, _ := uuids.Standard.ParseStringBytes(octets, 1, 37)
	value, _ := uuids.ParseValueBytes(uuids.Standard, octets, 1, 37, ofHalves)
	quiet, _ := uuids.Standard.TryParseStringBytes(octets, 1, 37)
	for i := range octets {
		octets[i] = '0'
	}
	if id.String() != sample || text != sample || value != id || quiet != sample {
		t.Errorf("a change of the array changed %v, %q, %v, %q", id, text, value, quiet)
	}
}

// The write rule: what a format writes, its read reads back as the same UUID, and what it refuses
// to write is the UUID whose text its read refuses, with the same refusal, over random UUIDs and
// options.
func TestTheWriteRule(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 9562))
	names := []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF,
		uuids.VariantMicrosoftCompatible, uuids.VariantReservedFuture}
	for range 3000 {
		var o uuids.Options
		if r.IntN(2) == 0 {
			o.Variants = []uuids.Variant{names[r.IntN(4)], names[r.IntN(4)], uuids.VariantIETF}
		}
		if r.IntN(2) == 0 {
			o.Versions = []int{r.IntN(16), r.IntN(16)}
		}
		f, err := uuids.NewFormat(o)
		if err != nil {
			t.Fatal(err)
		}
		for range 20 {
			id := randomUUID(r)
			written, werr := f.Append(nil, id)
			read, rerr := f.Parse(id.String())
			switch {
			case werr == nil && (rerr != nil || read != id || string(written) != id.String()):
				t.Fatalf("%+v: %v is written %q and read back as %v, %v", o, id, written, read, rerr)
			case werr != nil && !reflect.DeepEqual(werr, rerr):
				t.Fatalf("%+v: %v is refused to write, %v, and to read, %v", o, id, werr, rerr)
			}
			// The upper case of the text is read as the same UUID, and written in lower case.
			if upper, err := f.Parse(strings.ToUpper(id.String())); werr == nil && (err != nil || upper != id) {
				t.Fatalf("%v in upper case: %v, %v", id, upper, err)
			}
		}
	}
}

// A format is immutable: any number of goroutines read and write through one, with a caller's
// refusals, and each answers as it does alone. go test -race finds a write to the format's memory.
func TestAFormatIsSafeForConcurrentUse(t *testing.T) {
	f, err := uuids.NewFormat(uuids.Options{
		Variants: []uuids.Variant{uuids.VariantIETF}, Versions: []int{4, 7},
		ReadRefusal: fieldRefusal{"id"}, WriteRefusal: heldWrite{},
	})
	if err != nil {
		t.Fatal(err)
	}
	texts := []string{sample, "919108f7-52d1-4320-9bac-f847db4148a8", "017F22E2-79B0-7CC3-98C4-DC0C0C07398F", "x"}
	type answer struct {
		id      uuid.UUID
		err     string
		written string
	}
	answerOf := func(text string) answer {
		id, err := f.Parse(text)
		var a answer
		a.id = id
		if err != nil {
			a.err = err.Error()
		}
		written, _ := f.Append([]byte("x"), uuid.MustParse(sample))
		w2, _ := f.AppendString(nil, text)
		a.written = string(written) + string(w2)
		return a
	}
	want := map[string]answer{}
	for _, text := range texts {
		want[text] = answerOf(text)
	}
	var wg sync.WaitGroup
	failures := make(chan string, 8)
	for g := range 8 {
		wg.Go(func() {
			for i := range 2000 {
				text := texts[(g+i)%len(texts)]
				if got := answerOf(text); got != want[text] {
					failures <- text
					return
				}
			}
		})
	}
	wg.Wait()
	close(failures)
	for text := range failures {
		t.Errorf("%q answers otherwise in a goroutine", text)
	}
}

// heldWrite is a caller's refusal of a write that answers an error it holds, and keeps nothing.
type heldWrite struct{}

func (heldWrite) Syntax(string, *uuids.Format, uuids.Reason, int) error { return errRecorded }
func (heldWrite) Constraint(string, *uuids.Format, uuids.Constraint, uuids.Variant, int) error {
	return errRecorded
}
