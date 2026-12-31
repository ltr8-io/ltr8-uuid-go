package uuids_test

import (
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

// The texts of sample in each form, as the hub's README writes them.
const (
	compactSample = "f81d4fae7dec11d0a76500a0c91e6bf6"
	bracedSample  = "{" + sample + "}"
)

// The accessor answers the form in force: FormHyphenated where none was given, and the form given
// else, whatever the other options. A format made again of its accessors reads and writes as it
// does.
func TestTheFormAccessor(t *testing.T) {
	for f, want := range map[*uuids.Format]uuids.Form{
		uuids.Standard: uuids.FormHyphenated, uuids.StandardCompact: uuids.FormCompact,
		uuids.StandardBraced: uuids.FormBraced,
	} {
		if got := f.Form(); got != want {
			t.Errorf("the standard format of form %d answers %d", want, got)
		}
		if v, ok := f.Variants(); v != nil || ok {
			t.Errorf("form %d: variants %v, %v", want, v, ok)
		}
		if v, ok := f.Versions(); v != nil || ok {
			t.Errorf("form %d: versions %v, %v", want, v, ok)
		}
	}
	r := rand.New(rand.NewPCG(11, 9562))
	for _, form := range []uuids.Form{uuids.FormHyphenated, uuids.FormCompact, uuids.FormBraced} {
		f, err := uuids.NewFormat(uuids.Options{Form: form, Variants: []uuids.Variant{uuids.VariantIETF},
			Versions: []int{4, 7}, ReadRefusal: heldRead{}, WriteRefusal: heldWrite{}})
		if err != nil || f.Form() != form {
			t.Fatalf("form %d: %v, answers %d", form, err, f.Form())
		}
		variants, _ := f.Variants()
		versions, _ := f.Versions()
		again, err := uuids.NewFormat(uuids.Options{Form: f.Form(), Variants: variants, Versions: versions,
			ReadRefusal: heldRead{}, WriteRefusal: heldWrite{}})
		if err != nil {
			t.Fatal(err)
		}
		for range 2000 {
			id := randomUUID(r)
			text := spelling(form, id)
			_, a := f.Parse(text)
			_, b := again.Parse(text)
			wa, ea := f.Append(nil, id)
			wb, eb := again.Append(nil, id)
			if !reflect.DeepEqual(a, b) || string(wa) != string(wb) || !reflect.DeepEqual(ea, eb) {
				t.Fatalf("form %d, %v: %v and %v, %q and %q", form, id, a, b, wa, wb)
			}
		}
	}
	if got, err := uuids.NewFormat(uuids.Options{}); err != nil || got.Form() != uuids.FormHyphenated {
		t.Errorf("the format of no option: %v, %v", got, err)
	}
}

// A value of the type that is none of the three forms is refused when the format is made, as a bad
// option is, with an error that is neither of a text's, and no format; the form is judged first.
func TestAFormThatIsNoneIsRefused(t *testing.T) {
	for _, tc := range []struct {
		options uuids.Options
		message string
	}{
		{uuids.Options{Form: 3}, "uuids: Form is 3, which is no form"},
		{uuids.Options{Form: 255}, "uuids: Form is 255, which is no form"},
		{uuids.Options{Form: 3, Variants: []uuids.Variant{}}, "uuids: Form is 3, which is no form"},
		{uuids.Options{Form: 4, Versions: []int{16}}, "uuids: Form is 4, which is no form"},
	} {
		f, err := uuids.NewFormat(tc.options)
		if f != nil || err == nil || err.Error() != tc.message {
			t.Errorf("%+v: %v, %v", tc.options, f, err)
			continue
		}
		if _, ok := err.(uuids.ParserError); ok {
			t.Errorf("%+v: the refusal of an option is a %T", tc.options, err)
		}
	}
}

// The format of no form is the format of FormHyphenated, and both answer as Standard: every read,
// check and write of random texts near each form, of no option and under the variants and
// versions, answers alike, refusals compared whole.
func TestTheFormatOfNoFormIsHyphenated(t *testing.T) {
	r := rand.New(rand.NewPCG(12, 9562))
	for _, options := range []uuids.Options{
		{}, {Variants: []uuids.Variant{uuids.VariantIETF}}, {Versions: []int{1, 4, 7}},
		{Variants: []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF}, Versions: []int{0}},
	} {
		unset, err := uuids.NewFormat(options)
		if err != nil {
			t.Fatal(err)
		}
		options.Form = uuids.FormHyphenated
		hyphenated, err := uuids.NewFormat(options)
		if err != nil {
			t.Fatal(err)
		}
		pairs := [][2]*uuids.Format{{unset, hyphenated}}
		if options.Variants == nil && options.Versions == nil {
			pairs = append(pairs, [2]*uuids.Format{uuids.Standard, unset})
		}
		for range 20000 {
			text := randomTextIn(r, uuids.Form(r.IntN(3)))
			id := randomUUID(r)
			for _, p := range pairs {
				if got, want := answersOf(p[0], text, id), answersOf(p[1], text, id); !reflect.DeepEqual(got, want) {
					t.Fatalf("%+v, %q: %v, want %v", options, text, got, want)
				}
			}
		}
	}
}

// answersOf is what every read, check and write of f answers of text and of id.
func answersOf(f *uuids.Format, text string, id uuid.UUID) []any {
	octets := []byte(text)
	most, least := halvesOf(id)
	var out []any
	add := func(values ...any) { out = append(out, values...) }
	add(f.Parse(text))
	add(f.ParseRange(text, 0, len(text)))
	add(f.ParseBytes(octets, 0, len(octets)))
	add(f.TryParse(text))
	add(f.ParseString(text))
	add(f.TryParseString(text))
	add(uuids.ParseValue(f, text, ofHalves))
	add(f.Valid(text), f.WritableString(text), f.Writable(id), f.WritableHalves(most, least))
	add(f.Append(nil, id))
	add(f.AppendHalves(nil, most, least))
	add(f.AppendString(nil, text))
	return out
}

// The value is the same UUID under every form, and its own text is the host's: a text of each form
// of one UUID reads to the same uuid.UUID, whose String is RFC 9562's text in lower case, and each
// format writes it in its own form.
func TestTheValueIsTheSameUnderEveryForm(t *testing.T) {
	want := uuid.MustParse(sample)
	for f, texts := range map[*uuids.Format][]string{
		uuids.Standard:        {sample, strings.ToUpper(sample)},
		uuids.StandardCompact: {compactSample, strings.ToUpper(compactSample)},
		uuids.StandardBraced:  {bracedSample, strings.ToUpper(bracedSample)},
	} {
		for _, text := range texts {
			id, err := f.Parse(text)
			if err != nil || id != want || id.String() != sample {
				t.Errorf("form %d, %q: %v, %v, its text %s", f.Form(), text, id, err, id.String())
			}
			// The write is lower case, whatever the case read.
			if written, err := f.Append(nil, id); err != nil || string(written) != texts[0] {
				t.Errorf("form %d: Append writes %q, %v", f.Form(), written, err)
			}
			most, least := halvesOf(id)
			if written, err := f.AppendHalves(nil, most, least); err != nil || string(written) != texts[0] {
				t.Errorf("form %d: AppendHalves writes %q, %v", f.Form(), written, err)
			}
			// A text is written as given, its case kept.
			if written, err := f.AppendString(nil, text); err != nil || string(written) != text {
				t.Errorf("form %d: AppendString writes %q, %v", f.Form(), written, err)
			}
			if got, err := f.ParseString(text); err != nil || got != text {
				t.Errorf("form %d: ParseString answers %q, %v", f.Form(), got, err)
			}
		}
	}
}

// Each form refuses as the hub's README states, with the reason, the index and the message whole:
// a place that holds no digit refuses another character for SEPARATOR, which never occurs in the
// compact form; the characters are judged before the length; and LENGTH is at the end of a short
// text and at the form's length of a long one.
func TestEachFormRefusesAsTheHubStates(t *testing.T) {
	const (
		digit   = "uuids: no hexadecimal digit at index %d"
		hyphen  = "uuids: no hyphen at index %d"
		opening = "uuids: no opening brace at index %d"
		closing = "uuids: no closing brace at index %d"
	)
	for _, tc := range []struct {
		f       *uuids.Format
		text    string
		reason  uuids.Reason
		index   int
		message string
	}{
		{uuids.StandardBraced, sample, uuids.ReasonSeparator, 0, opening},
		{uuids.StandardBraced, compactSample, uuids.ReasonSeparator, 0, opening},
		{uuids.StandardBraced, "urn:uuid:" + sample, uuids.ReasonSeparator, 0, opening},
		{uuids.StandardBraced, "(" + sample + ")", uuids.ReasonSeparator, 0, opening},
		{uuids.StandardBraced, "{" + sample, uuids.ReasonLength, 37,
			"uuids: text of 37 code points ends at index 37, before its 38th character"},
		{uuids.StandardBraced, "{" + sample + ")", uuids.ReasonSeparator, 37, closing},
		{uuids.StandardBraced, "{" + sample + "0}", uuids.ReasonSeparator, 37, closing},
		{uuids.StandardBraced, "{" + sample[:35] + "}", uuids.ReasonDigit, 36, digit},
		{uuids.StandardBraced, "{f81d{fae-7dec-11d0-a765-00a0c91e6bf6}", uuids.ReasonDigit, 5, digit},
		{uuids.StandardBraced, "{f81d4fae{7dec-11d0-a765-00a0c91e6bf6}", uuids.ReasonSeparator, 9, hyphen},
		{uuids.StandardBraced, "{" + compactSample + "}", uuids.ReasonSeparator, 9, hyphen},
		{uuids.StandardBraced, bracedSample + "}", uuids.ReasonLength, 38,
			"uuids: text of 39 code points continues past its 38th character, at index 38"},
		{uuids.StandardBraced, bracedSample + "\U0001F600", uuids.ReasonLength, 38,
			"uuids: text of 39 code points continues past its 38th character, at index 38"},
		{uuids.StandardBraced, "", uuids.ReasonLength, 0,
			"uuids: text of 0 code points ends at index 0, before its 38th character"},
		{uuids.StandardBraced, "{}", uuids.ReasonDigit, 1, digit},
		{uuids.StandardCompact, sample, uuids.ReasonDigit, 8, digit},
		{uuids.StandardCompact, bracedSample, uuids.ReasonDigit, 0, digit},
		{uuids.StandardCompact, "{" + compactSample + "}", uuids.ReasonDigit, 0, digit},
		{uuids.StandardCompact, "urn:uuid:" + compactSample, uuids.ReasonDigit, 0, digit},
		{uuids.StandardCompact, compactSample[:31], uuids.ReasonLength, 31,
			"uuids: text of 31 code points ends at index 31, before its 32nd character"},
		{uuids.StandardCompact, compactSample + "0", uuids.ReasonLength, 32,
			"uuids: text of 33 code points continues past its 32nd character, at index 32"},
		{uuids.StandardCompact, compactSample + "-", uuids.ReasonLength, 32,
			"uuids: text of 33 code points continues past its 32nd character, at index 32"},
		{uuids.StandardCompact, compactSample[:31] + "-", uuids.ReasonDigit, 31, digit},
		{uuids.StandardCompact, compactSample[:31] + "\xff", uuids.ReasonDigit, 31, digit},
		{uuids.Standard, compactSample, uuids.ReasonSeparator, 8, hyphen},
		{uuids.Standard, bracedSample, uuids.ReasonDigit, 0, digit},
		{uuids.Standard, sample + "}", uuids.ReasonLength, 36,
			"uuids: text of 37 code points continues past its 36th character, at index 36"},
	} {
		_, err := tc.f.Parse(tc.text)
		refusal, ok := err.(*uuids.SyntaxError)
		message := tc.message
		if strings.Contains(message, "%d") {
			message = strings.Replace(message, "%d", strconv.Itoa(tc.index), 1)
		}
		if !ok || refusal.Reason != tc.reason || refusal.Index != tc.index || err.Error() != message {
			t.Errorf("form %d, %q: %v, want %s at %d, %q", tc.f.Form(), tc.text, err, tc.reason, tc.index, message)
		}
		// The write of the text refuses it alike.
		if _, werr := tc.f.AppendString(nil, tc.text); !reflect.DeepEqual(werr, err) {
			t.Errorf("form %d, %q: AppendString refuses %v, and Parse %v", tc.f.Form(), tc.text, werr, err)
		}
	}
	// No text of the compact form is refused for SEPARATOR.
	r := rand.New(rand.NewPCG(13, 9562))
	for range 100000 {
		text := randomTextIn(r, uuids.Form(r.IntN(3)))
		if _, err := uuids.StandardCompact.Parse(text); err != nil &&
			err.(*uuids.SyntaxError).Reason == uuids.ReasonSeparator {
			t.Fatalf("%q: %v", text, err)
		}
	}
}

// A ranged read counts its index from the start of the whole text under each form, as under
// RFC 9562's, and reads the range of the form's length.
func TestARangedReadOfEachFormCountsFromTheWholeText(t *testing.T) {
	const before = "\U0001F600=\xff"
	for _, tc := range []struct {
		f      *uuids.Format
		text   string
		reason uuids.Reason
		index  int
	}{
		{uuids.Standard, sample[:20] + "x" + sample[21:], uuids.ReasonDigit, 20},
		{uuids.Standard, sample[:8] + "x" + sample[9:], uuids.ReasonSeparator, 8},
		{uuids.Standard, sample[:30], uuids.ReasonLength, 30},
		{uuids.StandardCompact, compactSample[:20] + "x" + compactSample[21:], uuids.ReasonDigit, 20},
		{uuids.StandardCompact, compactSample[:30], uuids.ReasonLength, 30},
		{uuids.StandardCompact, compactSample + "0", uuids.ReasonLength, 32},
		{uuids.StandardBraced, sample + "}", uuids.ReasonSeparator, 0},
		{uuids.StandardBraced, bracedSample[:20] + "x" + bracedSample[21:], uuids.ReasonDigit, 20},
		{uuids.StandardBraced, bracedSample[:9] + "x" + bracedSample[10:], uuids.ReasonSeparator, 9},
		{uuids.StandardBraced, bracedSample[:37] + "x", uuids.ReasonSeparator, 37},
		{uuids.StandardBraced, bracedSample[:37], uuids.ReasonLength, 37},
		{uuids.StandardBraced, bracedSample + "0", uuids.ReasonLength, 38},
	} {
		whole := before + tc.text + "0;"
		from, to := len(before), len(before)+len(tc.text)
		for name, err := range map[string]error{
			"ParseRange":       second(tc.f.ParseRange(whole, from, to)),
			"ParseBytes":       second(tc.f.ParseBytes([]byte(whole), from, to)),
			"ParseStringRange": second(tc.f.ParseStringRange(whole, from, to)),
			"ParseValueRange":  second(uuids.ParseValueRange(tc.f, whole, from, to, ofHalves)),
			"ParseValueBytes":  second(uuids.ParseValueBytes(tc.f, []byte(whole), from, to, ofHalves)),
		} {
			refusal, ok := err.(*uuids.SyntaxError)
			if !ok || refusal.Reason != tc.reason || refusal.Index != from+tc.index {
				t.Errorf("form %d, %s of %q: %v, want %s at %d", tc.f.Form(), name, tc.text, err, tc.reason,
					from+tc.index)
			}
		}
	}
	// A range of each form's text, in a larger one, is read.
	for f, text := range map[*uuids.Format]string{
		uuids.Standard: sample, uuids.StandardCompact: compactSample, uuids.StandardBraced: bracedSample,
	} {
		whole := before + text + "0;"
		if id, err := f.ParseRange(whole, len(before), len(before)+len(text)); err != nil || id.String() != sample {
			t.Errorf("form %d: %v, %v", f.Form(), id, err)
		}
	}
}

// A caller's refusal is handed, under each form, the text, the range, the format that refused, and
// the reason and the index into the text, or the option and the UUID's variant and version bits;
// a write's refusal of a value the form's lower-case text, of a text the caller's own.
func TestACallersRefusalIsHandedWhatItSaysUnderEachForm(t *testing.T) {
	rec := &recording{}
	for _, tc := range []struct {
		form          uuids.Form
		text, lower   string
		fault         string
		reason        uuids.Reason
		index         int
		shortReason   uuids.Reason
		short, longer string
	}{
		{uuids.FormHyphenated, strings.ToUpper(sample), sample, sample[:8] + "x" + sample[9:],
			uuids.ReasonSeparator, 8, uuids.ReasonLength, sample[:35], sample + "0"},
		{uuids.FormCompact, strings.ToUpper(compactSample), compactSample, compactSample[:8] + "-" + compactSample[9:],
			uuids.ReasonDigit, 8, uuids.ReasonLength, compactSample[:31], compactSample + "0"},
		{uuids.FormBraced, strings.ToUpper(bracedSample), bracedSample, bracedSample[:37] + ")",
			uuids.ReasonSeparator, 37, uuids.ReasonSeparator, sample, bracedSample + "0"},
	} {
		f, err := uuids.NewFormat(uuids.Options{Form: tc.form, Versions: []int{4},
			ReadRefusal: readRecording{rec}, WriteRefusal: writeRecording{rec}})
		if err != nil {
			t.Fatal(err)
		}
		expect := func(name string, err error, want ...any) {
			t.Helper()
			if err != errRecorded || !reflect.DeepEqual(rec.handed, want) {
				t.Errorf("form %d, %s: %v, handed %v, want %v", tc.form, name, err, rec.handed, want)
			}
			rec.handed = nil
		}
		n := len(tc.text)
		around := "\xff=" + tc.fault + "0"
		expect("Parse", second(f.Parse(tc.fault)), "Syntax", tc.fault, 0, n, f, tc.reason, tc.index)
		expect("ParseRange", second(f.ParseRange(around, 2, 2+n)), "Syntax", around, 2, 2+n, f, tc.reason,
			2+tc.index)
		expect("ParseBytes", second(f.ParseBytes([]byte(around), 2, 2+n)), "Syntax", around[:2+n], 2, 2+n, f,
			tc.reason, 2+tc.index)
		expect("AppendString", second(f.AppendString(nil, tc.fault)), "Syntax", tc.fault, f, tc.reason, tc.index)
		expect("Parse of a short text", second(f.Parse(tc.short)), "Syntax", tc.short, 0, len(tc.short), f,
			tc.shortReason, map[bool]int{true: 0, false: len(tc.short)}[tc.form == uuids.FormBraced])
		expect("Parse of a longer text", second(f.Parse(tc.longer)), "Syntax", tc.longer, 0, len(tc.longer), f,
			uuids.ReasonLength, n)
		// sample is of version 1, which the format refuses.
		id := uuid.MustParse(sample)
		most, least := halvesOf(id)
		expect("Parse of a UUID refused", second(f.Parse(tc.text)), "Constraint", tc.text, 0, n, f,
			uuids.ConstraintVersions, uuids.VariantIETF, 1)
		expect("ParseRange of a UUID refused", second(f.ParseRange("\xff"+tc.text+"0", 1, 1+n)), "Constraint",
			"\xff"+tc.text+"0", 1, 1+n, f, uuids.ConstraintVersions, uuids.VariantIETF, 1)
		expect("Append", second(f.Append(nil, id)), "Constraint", tc.lower, f, uuids.ConstraintVersions,
			uuids.VariantIETF, 1)
		expect("AppendHalves", second(f.AppendHalves(nil, most, least)), "Constraint", tc.lower, f,
			uuids.ConstraintVersions, uuids.VariantIETF, 1)
		expect("AppendString of a UUID refused", second(f.AppendString(nil, tc.text)), "Constraint", tc.text, f,
			uuids.ConstraintVersions, uuids.VariantIETF, 1)
		if f.Form() != tc.form {
			t.Errorf("the format handed answers the form %d", f.Form())
		}
	}
}
