package uuids_test

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	uuids "ltr8.io/uuid"
)

// This file reads RFC 9562 a second way, apart from the library: the text by regular expressions
// of its prefixes and not by a scan, and the fields of the UUID from the digits of the text and not
// from its octets, in math/big. Neither shares a line with the library, so a mistake in one shows
// as a difference from the other.

const form = "hhhhhhhh-hhhh-hhhh-hhhh-hhhhhhhhhhhh"

// prefixes[k] matches exactly the first k characters of the form. RFC 9562 section 4 writes the
// groups as 8, 4, 4, 4 and 12 hexadecimal digits parted by hyphens.
var prefixes = func() (all [len(form) + 1]*regexp.Regexp) {
	for k := range all {
		pattern := strings.NewReplacer("h", "[0-9a-fA-F]").Replace(form[:k])
		all[k] = regexp.MustCompile("^" + pattern + "$")
	}
	return all
}()

// another is the second reading of a text's form: the digits without hyphens where it is a UUID's,
// and else the reason and the index of the first fault.
func another(text string) (digits, reason string, index int) {
	limit := min(len(text), len(form))
	k := 0
	for k < limit && prefixes[k+1].MatchString(text[:k+1]) {
		k++
	}
	switch {
	case k < limit && form[k] == '-':
		return "", "SEPARATOR", k
	case k < limit:
		return "", "DIGIT", k
	case len(text) != len(form):
		return "", "LENGTH", limit
	}
	return strings.ReplaceAll(strings.ToLower(text), "-", ""), "", 0
}

// A field read from the digits of the text, in the layout of RFC 9562 sections 5.1, 5.6 and 5.7.
type fields struct {
	variant    string
	version    int
	hasVersion bool
	timestamp  *big.Int // In the unit of the field, and nil where there is none.
	instant    *big.Int // In nanoseconds since 1970, and nil where there is none.
	millis     *big.Int
}

func readFields(digits string) fields {
	hexInt := func(s string) *big.Int {
		n, ok := new(big.Int).SetString(s, 16)
		if !ok {
			panic("no hexadecimal: " + s)
		}
		return n
	}
	var f fields
	// Table 1: the first digit of the fourth group, which is the 17th digit.
	switch d := digits[16]; {
	case strings.IndexByte("01234567", d) >= 0:
		f.variant = "NCS_COMPATIBLE"
	case strings.IndexByte("89ab", d) >= 0:
		f.variant = "IETF"
	case strings.IndexByte("cd", d) >= 0:
		f.variant = "MICROSOFT_COMPATIBLE"
	default:
		f.variant = "RESERVED_FUTURE"
	}
	if f.variant != "IETF" {
		return f
	}
	v, _ := strconv.ParseInt(digits[12:13], 16, 32)
	f.version, f.hasVersion = int(v), true
	// The nanoseconds from 1582-10-15T00:00:00Z to 1970-01-01T00:00:00Z, past an int64.
	gregorian := new(big.Int).Mul(big.NewInt(12219292800), big.NewInt(1e9))
	nanos := func(ticks *big.Int, unit int64, epoch *big.Int) *big.Int {
		n := new(big.Int).Mul(ticks, big.NewInt(unit))
		return n.Sub(n, epoch)
	}
	switch f.version {
	case 1: // time_high and its 12 bits, then time_mid, then time_low.
		f.timestamp = hexInt(digits[13:16] + digits[8:12] + digits[0:8])
		f.instant = nanos(f.timestamp, 100, gregorian)
	case 6: // time_high, time_mid, then the 12 bits of time_low.
		f.timestamp = hexInt(digits[0:8] + digits[8:12] + digits[13:16])
		f.instant = nanos(f.timestamp, 100, gregorian)
	case 7: // 48 bits of milliseconds.
		f.timestamp = hexInt(digits[0:12])
		f.instant = nanos(f.timestamp, 1e6, new(big.Int))
	default:
		return f
	}
	// Euclidean division with a positive divisor rounds toward the past.
	f.millis = new(big.Int).Div(f.instant, big.NewInt(1e6))
	return f
}

func instantOf(t time.Time) *big.Int {
	n := new(big.Int).Mul(big.NewInt(t.Unix()), big.NewInt(1e9))
	return n.Add(n, big.NewInt(int64(t.Nanosecond())))
}

// checkText holds the library to the second reading of one text.
func checkText(t *testing.T, text string) {
	t.Helper()
	digits, reason, index := another(text)
	id, err := uuids.Standard.Parse(text)
	if reason != "" {
		refusal, ok := err.(*uuids.SyntaxError)
		if !ok || string(refusal.Reason) != reason || refusal.Index != index || id != (uuid.UUID{}) {
			t.Fatalf("%q: got %v, %v, want %s at %d", text, id, err, reason, index)
		}
		if uuids.Standard.Valid(text) {
			t.Fatalf("%q: Valid", text)
		}
		checkForms(t, uuids.Standard, text, id, err)
		return
	}
	if err != nil || !uuids.Standard.Valid(text) {
		t.Fatalf("%q: refused: %v", text, err)
	}
	if got := hex.EncodeToString(id[:]); got != digits {
		t.Fatalf("%q: octets %s, want %s", text, got, digits)
	}
	if id.String() != strings.ToLower(text) {
		t.Fatalf("%q: written %s", text, id)
	}
	checkForms(t, uuids.Standard, text, id, err)
	checkFields(t, text, id, readFields(digits))
}

func checkFields(t *testing.T, text string, id uuid.UUID, want fields) {
	t.Helper()
	if got := string(uuids.VariantOf(id)); got != want.variant {
		t.Fatalf("%q: variant %s, want %s", text, got, want.variant)
	}
	if version, ok := uuids.VersionOf(id); ok != want.hasVersion || version != want.version {
		t.Fatalf("%q: version %d, %v, want %d, %v", text, version, ok, want.version, want.hasVersion)
	}
	field, hasField := uuids.TimestampField(id)
	when, hasTime := uuids.TimeOf(id)
	if hasField != (want.timestamp != nil) || hasTime != hasField {
		t.Fatalf("%q: a time, %v and %v, want %v", text, hasField, hasTime, want.timestamp != nil)
	}
	if want.timestamp == nil {
		return
	}
	if want.timestamp.Cmp(big.NewInt(field)) != 0 {
		t.Fatalf("%q: timestamp %d, want %v", text, field, want.timestamp)
	}
	if got := instantOf(when); got.Cmp(want.instant) != 0 {
		t.Fatalf("%q: instant %v, want %v", text, got, want.instant)
	}
	if want.millis.Cmp(big.NewInt(when.UnixMilli())) != 0 {
		t.Fatalf("%q: milliseconds %d, want %v", text, when.UnixMilli(), want.millis)
	}
}

// pieces are what a random text is made of: what the form takes, and what it does not.
var pieces = slices.Concat(
	strings.Fields("0 1 2 3 4 5 6 7 8 9 a b c d e f A B C D E F - - - g G { } _ + x :"),
	[]string{" ", "\x00", "\xff", "\u00e9", "\u0660", "\uff11", "\U0001F600", "\xed\xa0\x80", "\u2010"},
)

func randomUUID(r *rand.Rand) uuid.UUID {
	var id uuid.UUID
	for i := range id {
		id[i] = byte(r.Uint32())
	}
	switch r.IntN(4) { // Most of the draws have a version and the IETF variant, which carry the fields.
	case 0:
	default:
		id[8] = id[8]&0x3f | 0x80
	}
	return id
}

func randomText(r *rand.Rand) string {
	if r.IntN(10) == 0 {
		var b strings.Builder
		for range r.IntN(41) {
			b.WriteString(pieces[r.IntN(len(pieces))])
		}
		return b.String()
	}
	text := randomUUID(r).String()
	if r.IntN(2) == 0 {
		text = strings.ToUpper(text)
	}
	switch r.IntN(6) {
	case 0:
		return text
	case 1: // Some characters changed.
		b := []byte(text)
		for range 1 + r.IntN(3) {
			b[r.IntN(len(b))] = pieces[r.IntN(len(pieces))][0]
		}
		return string(b)
	case 2: // One removed.
		i := r.IntN(len(text))
		return text[:i] + text[i+1:]
	case 3: // Some added.
		i := r.IntN(len(text) + 1)
		return text[:i] + pieces[r.IntN(len(pieces))] + text[i:]
	case 4: // A prefix.
		return text[:r.IntN(len(text)+1)]
	}
	return text + pieces[r.IntN(len(pieces))]
}

func TestRandomTextsAgainstASecondReading(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 9562))
	accepted := 0
	for range 200000 {
		text := randomText(r)
		checkText(t, text)
		if uuids.Standard.Valid(text) {
			accepted++
		}
	}
	// Texts that are all refused would hold the library to nothing about the fields.
	if accepted < 30000 {
		t.Errorf("%d of the texts are a UUID's", accepted)
	}
}

// The second reading and the library agree where the field is a boundary of the RFC's layout.
func TestFieldsAtTheEdgesAgainstASecondReading(t *testing.T) {
	for _, version := range "1678" {
		for _, edge := range []string{
			"00000000-0000-%c000-8000-000000000000", "ffffffff-ffff-%cfff-bfff-ffffffffffff",
			"00000001-0000-%c000-8000-000000000000", "00000000-0001-%c000-8000-000000000000",
			"00000000-0000-%c001-8000-000000000000", "80000000-8000-%c800-8000-000000000000",
			"7fffffff-7fff-%c7ff-8000-000000000000", "00000000-0000-%c000-8000-0000ffffffff",
		} {
			checkText(t, fmt.Sprintf(edge, version))
		}
	}
}

// The options admit what the second reading's variant and version say, with the variants judged
// first.
func TestRandomOptionsAgainstASecondReading(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 9562))
	names := []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF,
		uuids.VariantMicrosoftCompatible, uuids.VariantReservedFuture}
	built, refused := 0, 0
	for range 20000 {
		var options uuids.Options
		var variants map[string]bool
		var versions map[int]bool
		if r.IntN(3) > 0 {
			options.Variants, variants = []uuids.Variant{}, map[string]bool{}
			for range r.IntN(5) {
				v := names[r.IntN(len(names))]
				options.Variants, variants[string(v)] = append(options.Variants, v), true
			}
		}
		if r.IntN(3) > 0 {
			options.Versions, versions = []int{}, map[int]bool{}
			for range r.IntN(6) {
				v := r.IntN(16)
				options.Versions, versions[v] = append(options.Versions, v), true
			}
		}
		format, err := uuids.NewFormat(options)
		makes := (variants == nil || len(variants) > 0) && (versions == nil || len(versions) > 0) &&
			(variants == nil || versions == nil || variants["IETF"])
		if (err == nil) != makes || (format == nil) == makes {
			t.Fatalf("%+v: %v, want a format: %v", options, err, makes)
		}
		if err != nil {
			refused++
			continue
		}
		built++
		for range 5 {
			id := randomUUID(r)
			text := id.String()
			if r.IntN(2) == 0 {
				text = strings.ToUpper(text)
			}
			want := wantConstraint(id, variants, versions)
			got, err := format.Parse(text)
			if refusal, ok := err.(*uuids.ConstraintError); ok { // The type itself, not a wrapped one.
				if string(refusal.Constraint) != want {
					t.Fatalf("%+v, %s: refused by %q, want %q", options, text, refusal.Constraint, want)
				}
			} else if err != nil || want != "" || got != id {
				t.Fatalf("%+v, %s: %v, %v, want a refusal by %q", options, text, got, err, want)
			}
			checkForms(t, format, text, got, err)
			checkWrite(t, format, id, want)
		}
	}
	if built < 2000 || refused < 2000 {
		t.Errorf("%d formats made, %d refused", built, refused)
	}
}

// wantConstraint is the option that refuses id by the second reading, the variants first, and ""
// where none does. A nil set is an option not set.
func wantConstraint(id uuid.UUID, variants map[string]bool, versions map[int]bool) string {
	f := readFields(hex.EncodeToString(id[:]))
	switch {
	case variants != nil && !variants[f.variant]:
		return "Variants"
	case versions != nil && (!f.hasVersion || !versions[f.version]):
		return "Versions"
	}
	return ""
}

// checkWrite holds every write of a UUID by a format to the option that want names, or to its
// text in lower case where it names none: after what dst held, and with dst as it was where it is
// refused.
func checkWrite(t *testing.T, f *uuids.Format, id uuid.UUID, want string) {
	t.Helper()
	most, least := halvesOf(id)
	for name, write := range map[string]func([]byte) ([]byte, error){
		"Append":       func(dst []byte) ([]byte, error) { return f.Append(dst, id) },
		"AppendHalves": func(dst []byte) ([]byte, error) { return f.AppendHalves(dst, most, least) },
	} {
		dst := append(make([]byte, 0, 40), "x"...)
		written, err := write(dst)
		if want != "" {
			refusal, ok := err.(*uuids.ConstraintError)
			if !ok || string(refusal.Constraint) != want || len(written) != 1 || &written[0] != &dst[0] {
				t.Fatalf("%s of %v: %q, %v, want a refusal by %s", name, id, written, err, want)
			}
			continue
		}
		if err != nil || string(written) != "x"+id.String() {
			t.Fatalf("%s of %v: %q, %v", name, id, written, err)
		}
		if back, err := f.Parse(string(written[1:])); err != nil || back != id {
			t.Fatalf("%s of %v reads back as %v, %v", name, id, back, err)
		}
	}
	if f.Writable(id) != (want == "") || f.WritableHalves(most, least) != (want == "") {
		t.Fatalf("%v: Writable %v, WritableHalves %v, want %v", id, f.Writable(id),
			f.WritableHalves(most, least), want == "")
	}
}

// The writes under options, as the hub's family writing-options states them and past it: every set
// of variants, and sets of versions of one, two with a gap, the ends, all sixteen and one named
// twice, against a UUID of each first digit of the fourth group and each version digit, the Nil
// and the Max among them, each held to the second reading. The options are those the read takes,
// and the write refuses what the read of its text refuses.
func TestWritesUnderOptionsAgainstASecondReading(t *testing.T) {
	names := []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF,
		uuids.VariantMicrosoftCompatible, uuids.VariantReservedFuture}
	versionSets := [][]int{nil, {0}, {15}, {4}, {7}, {1, 3}, {4, 4}, {6, 7, 8}, {0, 15},
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}
	var ids []uuid.UUID
	for variantDigit := range 16 {
		for versionDigit := range 16 {
			id := uuid.MustParse(sample)
			id[8] = byte(variantDigit<<4) | id[8]&0x0f
			id[6] = byte(versionDigit<<4) | id[6]&0x0f
			ids = append(ids, id)
		}
	}
	ids = append(ids, uuid.Nil(), uuid.Max())
	written, refused := 0, 0
	for variantBits := range 17 { // 16 is the option unset.
		for _, versionList := range versionSets {
			var options uuids.Options
			var variants map[string]bool
			if variantBits < 16 {
				options.Variants, variants = []uuids.Variant{}, map[string]bool{}
				for i, name := range names {
					if variantBits>>i&1 == 1 {
						options.Variants, variants[string(name)] = append(options.Variants, name), true
					}
				}
				if variantBits == 3 { // A set out of Table 1's order, and one that names a variant twice.
					options.Variants = []uuids.Variant{names[1], names[0], names[1]}
				}
			}
			var versions map[int]bool
			if versionList != nil {
				options.Versions, versions = versionList, map[int]bool{}
				for _, v := range versionList {
					versions[v] = true
				}
			}
			format, err := uuids.NewFormat(options)
			if variantBits == 0 || versions != nil && variants != nil && !variants["IETF"] {
				if err == nil {
					t.Fatalf("%+v makes a format", options)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%+v: %v", options, err)
			}
			for _, id := range ids {
				want := wantConstraint(id, variants, versions)
				checkWrite(t, format, id, want)
				if want == "" {
					written++
				} else {
					refused++
				}
			}
		}
	}
	if written < 3000 || refused < 10000 {
		t.Errorf("%d written and %d refused", written, refused)
	}
}
