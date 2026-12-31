package hubsuite_test

// The adapter of ltr8-uuid: the one file of the reader that names the library, stating it as the
// shared files ask it (adapter.md of the reader's notes lists what an adapter states).

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"time"
	"uuid"

	uuids "ltr8.io/uuid"
)

// The commit of the hub the figures are of, which scripts/fetch-references.sh fetches.
const uuidHubPin = "b053b6bc44cfb864ca74edacff0602cee35a10b2"

func uuidIsInt(v any) bool  { _, ok := v.(int64); return ok }
func uuidIsText(v any) bool { _, ok := v.(string); return ok }

// uuidList is an option's list: each member of the shape given.
func uuidList(member Shape) Shape {
	return func(v any) bool {
		list, ok := v.([]any)
		if !ok {
			return false
		}
		for _, m := range list {
			if !member(m) {
				return false
			}
		}
		return true
	}
}

// uuidValueShape is a UUID as a case states one: its octets alone, of a value to write, or with
// its variant and, as they apply, its version and its time, of one read.
func uuidValueShape(v any) bool {
	m, ok := v.(map[string]any)
	if !ok || !uuidIsText(m["octets"]) {
		return false
	}
	shapes := map[string]Shape{"octets": uuidIsText, "variant": uuidIsText, "version": uuidIsInt,
		"timestamp": uuidIsText, "unix_millis": uuidIsInt, "instant": uuidIsText}
	for k, x := range m {
		if shape, known := shapes[k]; !known || !shape(x) {
			return false
		}
	}
	return true
}

// uuidListing is a format's listing: every place of FormCompact holds a digit, so no case of
// uuid-compact is refused for SEPARATOR.
func uuidListing(form uuids.Form) Listing {
	reasons := map[string]bool{"DIGIT": true, "SEPARATOR": true, "LENGTH": true}
	if form == uuids.FormCompact {
		delete(reasons, "SEPARATOR")
	}
	return Listing{
		Options:     map[string]Shape{"variants": uuidList(uuidIsText), "versions": uuidList(uuidIsInt)},
		Reasons:     reasons,
		Constraints: []string{"variants", "versions"},
		Value:       uuidValueShape,
		Writes:      true,
		WritesValue: true,
	}
}

// ── the values ──────────────────────────────────────────────────────────────────────────────

// uuidOf is the UUID of a case's octets, as 32 hexadecimal digits.
func uuidOf(octets string) (uuid.UUID, error) {
	b, err := hex.DecodeString(octets)
	if err != nil || len(b) != 16 {
		return uuid.UUID{}, fmt.Errorf("the octets %q are no 16", octets)
	}
	return uuid.UUID(b), nil
}

func uuidValue(fields any) (any, error) {
	m, _ := fields.(map[string]any)
	text, _ := m["octets"].(string)
	return uuidOf(text)
}

// uuidCall calls a function of the library through the Asker, which counts it, or, of a value a
// value function was handed, where no Asker asks it, directly.
func uuidCall(ask *Asker, fn any, args ...any) ([]any, error) {
	if ask != nil {
		return ask.Call(fn, args...)
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	var out []any
	for _, v := range reflect.ValueOf(fn).Call(in) {
		out = append(out, v.Interface())
	}
	return out, nil
}

// uuidFields is a UUID's members as a case states them, each read by the library's function of it
// through the Asker: its octets are the host's.
func uuidFields(v any, ask *Asker) (any, error) {
	id, ok := v.(uuid.UUID)
	if !ok {
		return nil, fmt.Errorf("a %T, and not a uuid.UUID", v)
	}
	out := map[string]any{"octets": hex.EncodeToString(id[:])}
	if got, err := uuidCall(ask, uuids.VariantOf, id); err == nil {
		out["variant"] = string(got[0].(uuids.Variant))
	}
	if got, err := uuidCall(ask, uuids.VersionOf, id); err == nil && got[1].(bool) {
		out["version"] = int64(got[0].(int))
	}
	if got, err := uuidCall(ask, uuids.TimestampField, id); err == nil && got[1].(bool) {
		out["timestamp"] = strconv.FormatInt(got[0].(int64), 10)
	}
	if got, err := uuidCall(ask, uuids.TimeOf, id); err == nil && got[1].(bool) {
		t := got[0].(time.Time)
		instant := new(big.Int).Mul(big.NewInt(t.Unix()), big.NewInt(1e9))
		instant.Add(instant, big.NewInt(int64(t.Nanosecond())))
		out["unix_millis"] = t.UnixMilli()
		out["instant"] = instant.String()
	}
	return out, nil
}

// uuidSpelling is the text the write of a value would write in the form: its digits in lower case,
// the four hyphens in place, of the host's own text; of FormCompact the 32 digits alone; and of
// FormBraced that text inside braces.
func uuidSpelling(form uuids.Form) func(*Case, any) (string, bool) {
	return func(_ *Case, fields any) (string, bool) {
		id, err := uuidValue(fields)
		if err != nil {
			return "", false
		}
		text := id.(uuid.UUID).String()
		switch form {
		case uuids.FormCompact:
			text = strings.ReplaceAll(text, "-", "")
		case uuids.FormBraced:
			text = "{" + text + "}"
		}
		return text, true
	}
}

// ── the reads ───────────────────────────────────────────────────────────────────────────────

// uuidAnswered marks a value function's answer, which a read through it answers.
type uuidAnswered struct{}

func uuidValueFunction(calls *Calls) []any {
	return []any{func(most, least uint64) any {
		calls.Of = append(calls.Of, []any{most, least})
		return uuidAnswered{}
	}}
}

// uuidThroughHalves is a case's members of the halves a value function was handed.
func uuidThroughHalves(v any, calls *Calls) (any, error) {
	if _, ok := v.(uuidAnswered); !ok || len(calls.Of) != 1 {
		return nil, fmt.Errorf("the value function was called %d times", len(calls.Of))
	}
	most, _ := calls.Of[0][0].(uint64)
	least, _ := calls.Of[0][1].(uint64)
	var id uuid.UUID
	binary.BigEndian.PutUint64(id[:8], most)
	binary.BigEndian.PutUint64(id[8:], least)
	return uuidFields(id, nil)
}

func uuidThroughString(v any, _ *Calls) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("ParseString answered a %T", v)
}

func uuidAsGiven(_ any, text string) any { return text }

var uuidReads = []Read{
	{Name: "Parse", Kind: Raising},
	{Name: "TryParse", Kind: Quiet},
	{Name: "Valid", Kind: Whether},
	{Name: "ParseString", Kind: Raising, Answer: uuidThroughString, Expected: uuidAsGiven},
	{Name: "TryParseString", Kind: Quiet, Answer: uuidThroughString, Expected: uuidAsGiven},
	{Name: "ParseValue", Func: [3]any{uuids.ParseValue[any], uuids.ParseValueRange[any], uuids.ParseValueBytes[any]},
		Kind: Raising, Extra: uuidValueFunction, Answer: uuidThroughHalves},
	{Name: "TryParseValue", Func: [3]any{uuids.TryParseValue[any], uuids.TryParseValueRange[any], uuids.TryParseValueBytes[any]},
		Kind: Quiet, Extra: uuidValueFunction, Answer: uuidThroughHalves},
}

// ── the writes ──────────────────────────────────────────────────────────────────────────────

var uuidWrites = []Write{
	{Name: "Append", Args: func(_, v any) ([]any, bool) { return []any{v}, v != nil }, Check: "Writable"},
	{Name: "AppendHalves", Args: func(_, v any) ([]any, bool) {
		id, ok := v.(uuid.UUID)
		if !ok {
			return nil, false
		}
		return []any{binary.BigEndian.Uint64(id[:8]), binary.BigEndian.Uint64(id[8:])}, true
	}, Check: "WritableHalves"},
}

// ── the options ─────────────────────────────────────────────────────────────────────────────

// uuidOptions are the options of a case of the format of the form: a case of uuid is asked of the
// format of no Form, the zero Form, FormHyphenated.
func uuidOptions(form uuids.Form) func(map[string]any, *Callers) (any, error) {
	return func(options map[string]any, callers *Callers) (any, error) {
		o, err := uuidOptionsOf(options, callers)
		o.Form = form
		return o, err
	}
}

func uuidOptionsOf(options map[string]any, callers *Callers) (uuids.Options, error) {
	var o uuids.Options
	if callers != nil {
		if r, ok := callers.Read.(uuids.ReadRefusal); ok {
			o.ReadRefusal = r
		}
		if w, ok := callers.Write.(uuids.WriteRefusal); ok {
			o.WriteRefusal = w
		}
	}
	if list, ok := options["variants"].([]any); ok {
		o.Variants = []uuids.Variant{}
		for _, v := range list {
			o.Variants = append(o.Variants, uuids.Variant(v.(string)))
		}
	}
	if list, ok := options["versions"].([]any); ok {
		o.Versions = []int{}
		for _, v := range list {
			o.Versions = append(o.Versions, uuidVersionOf(v.(int64)))
		}
	}
	return o, nil
}

// uuidVersionOf is a version as an int holds it. A version past an int, which only an int of 32
// bits meets, of the two cases that list 2^53 - 1 of either sign, is given as the int's bound of
// its sign: a caller cannot give more, and NewFormat refuses it as outside 0 to 15, as it refuses
// the version the case lists.
func uuidVersionOf(n int64) int {
	switch {
	case n > math.MaxInt:
		return math.MaxInt
	case n < math.MinInt:
		return math.MinInt
	}
	return int(n)
}

// ── the refusals ────────────────────────────────────────────────────────────────────────────

func uuidHanded(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	switch method {
	case "Syntax":
		n, _ := h["index"].(int)
		p.Kind, p.Name, p.Index = KindSyntax, fmt.Sprint(h["reason"]), n
	case "Constraint":
		p.Kind, p.Name = KindConstraint, fmt.Sprint(h["constraint"])
		if fault := uuidFoundFault(h); fault != "" {
			p.Kind = Kind(fault)
		}
	default:
		p.Kind, p.Name = "no refusal of the library", method
	}
	return p
}

func uuidRefusal(err error) (PortRefusal, bool) {
	switch e := err.(type) {
	case *uuids.SyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *uuids.ConstraintError:
		return PortRefusal{Kind: KindConstraint, Name: string(e.Constraint), Index: -1, Count: -1}, true
	}
	return PortRefusal{}, false
}

// uuidVariantOfDigit is the variant of the first digit of the fourth group, by RFC 9562's Table 1,
// as the hub's README states it.
func uuidVariantOfDigit(d byte) uuids.Variant {
	switch {
	case d <= '7':
		return uuids.VariantNCSCompatible
	case d <= 'b':
		return uuids.VariantIETF
	case d <= 'd':
		return uuids.VariantMicrosoftCompatible
	}
	return uuids.VariantReservedFuture
}

// uuidFoundFault is what is wrong with the variant and the version bits a caller's refusal of a
// constraint was handed, which the case format has no key for: they are held to the UUID's own,
// as the hub's README, The options, states them, by the first digit of its fourth group and of
// its third. Of a read they are of the range of the text handed, the case's input; of a write, of
// the text handed, which the reader holds to the spelling of the case's value.
func uuidFoundFault(h map[string]any) string {
	text, _ := h["text"].(string)
	if from, ok := h["from"].(int); ok {
		to, _ := h["to"].(int)
		if from < 0 || to < from || to > len(text) {
			return "a caller's refusal of a constraint handed a range out of its text"
		}
		text = text[from:to]
	}
	digits := strings.ToLower(strings.ReplaceAll(strings.Trim(text, "{}"), "-", ""))
	n, err := strconv.ParseUint(digits[min(12, len(digits)):min(13, len(digits))], 16, 8)
	if len(digits) != 32 || err != nil {
		return "a caller's refusal of a constraint handed a text that is no UUID's"
	}
	variant, _ := h["variant"].(uuids.Variant)
	version, _ := h["version"].(int)
	if want := uuidVariantOfDigit(digits[16]); variant != want || version != int(n) {
		return fmt.Sprintf("a caller's refusal of a constraint handed the variant %s and the version bits %d, "+
			"and the UUID's are %s and %d", variant, version, want, n)
	}
	return ""
}

type uuidCallerRead struct{ c *Caller }

func (r uuidCallerRead) Syntax(text string, from, to int, f *uuids.Format, reason uuids.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r uuidCallerRead) Constraint(text string, from, to int, f *uuids.Format, constraint uuids.Constraint,
	variant uuids.Variant, version int) error {
	return r.c.Call("Constraint", text, from, to, f, constraint, variant, version)
}

type uuidCallerWrite struct{ c *Caller }

func (r uuidCallerWrite) Syntax(text string, f *uuids.Format, reason uuids.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r uuidCallerWrite) Constraint(text string, f *uuids.Format, constraint uuids.Constraint,
	variant uuids.Variant, version int) error {
	return r.c.Call("Constraint", text, f, constraint, variant, version)
}

// ── the conversion of octets ────────────────────────────────────────────────────────────────

// uuidMore asks what the reads ask of no function: the conversion of an accepted UUID's octets back
// to the UUID, which The value of the hub's README asks a reader to hold both ways.
func uuidMore(c *Case, ask *Asker) []string {
	m, ok := c.Accepted.(map[string]any)
	if !ok || !c.HasAccepted {
		return nil
	}
	text, _ := m["octets"].(string)
	octets, _ := hex.DecodeString(text)
	got, err := ask.Call(uuids.FromBytes, octets)
	if err != nil {
		return []string{"FromBytes: " + err.Error()}
	}
	if got[1] != nil {
		return []string{fmt.Sprintf("FromBytes refuses the octets %s", text)}
	}
	if id := got[0].(uuid.UUID); hex.EncodeToString(id[:]) != text {
		return []string{fmt.Sprintf("FromBytes of %s is %v", text, id)}
	}
	return nil
}

func uuidMoreRequired(c *Case) []string {
	if _, ok := c.Accepted.(map[string]any); ok && c.HasAccepted {
		return []string{"FromBytes"}
	}
	return nil
}

// uuidFirstTwo is the first two code points of a case's input, which a refusal holds nothing of.
func uuidFirstTwo(c *Case) []string { return []string{string(c.Input[:min(2, len(c.Input))])} }

// uuidFormatAdapter is the format of the suite of the form, of the standard format of no option but
// the form.
func uuidFormatAdapter(form uuids.Form, name string, standard *uuids.Format) *FormatAdapter {
	return &FormatAdapter{
		Listing:        uuidListing(form),
		Factory:        uuids.NewFormat,
		Options:        uuidOptions(form),
		StandardName:   name,
		Standard:       standard,
		Reads:          uuidReads,
		Writes:         uuidWrites,
		WriteText:      &WriteText{"AppendString", "WritableString"},
		Refusals:       [2]reflect.Type{reflect.TypeFor[uuids.ReadRefusal](), reflect.TypeFor[uuids.WriteRefusal]()},
		Callers:        func(r, w *Caller) (any, any) { return uuidCallerRead{r}, uuidCallerWrite{w} },
		Handed:         uuidHanded,
		RefusalTypes:   map[Kind]reflect.Type{KindSyntax: reflect.TypeFor[*uuids.SyntaxError](), KindConstraint: reflect.TypeFor[*uuids.ConstraintError]()},
		OptionsRefusal: reflect.TypeOf(errors.New("")),
		Value:          uuidValue,
		FieldsAsk:      uuidFields,
		Around:         [2]string{"\U0001F40D\xff", "\xfe\U0001F980"},
		AroundOctets:   [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
		Continues:      [2]string{"0", "0"},
		Spelling:       uuidSpelling(form),
		HiddenParts:    uuidFirstTwo,
		More:           uuidMore,
		MoreRequired:   uuidMoreRequired,
		Unasked: map[string]string{
			"Form":     "an accessor of an option, which the format of the case's format holds; TestTheAccessors",
			"Variants": "an accessor of an option, which the format the case's options make holds; TestTheAccessors",
			"Versions": "the same; TestTheAccessors",
		},
	}
}

func portAdapter() *Adapter {
	return &Adapter{
		Hub: "ltr8-uuid", Pin: uuidHubPin, Root: "..", Fetched: ".references/hubs/ltr8-uuid",
		Script: "../scripts/fetch-references.sh", Source: "..",
		Formats: map[string]*FormatAdapter{
			"uuid":         uuidFormatAdapter(uuids.FormHyphenated, "Standard", uuids.Standard),
			"uuid-compact": uuidFormatAdapter(uuids.FormCompact, "StandardCompact", uuids.StandardCompact),
			"uuid-braced":  uuidFormatAdapter(uuids.FormBraced, "StandardBraced", uuids.StandardBraced),
		},
		Counts:     uuidCounts,
		FieldsAsks: []string{"VariantOf", "VersionOf", "TimestampField", "TimeOf"},
		Refusal:    uuidRefusal,
		Declared: map[string]string{
			capLone: "a Go string is of bytes, and holds no lone surrogate; the port reads octets, and " +
				"TestBytesThatLookLikeALoneSurrogate holds the octets UTF-8 would give one",
		},
		Sections: map[string]Section{
			"The formats":    {Why: "the rules of each form, asked through every case of its format"},
			"The value":      {Asks: map[string]int{"FromBytes": 1514}},
			"Disputed cases": {Why: "no case is disputed, and the reader reads none"},
			"The tools":      {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

var uuidCounts = Counts{
	Run:     5034,
	Skipped: map[string]int{capLone: 8},
	Asked: map[string]int{
		"Append(into a full slice)":                          7703,
		"Append(into a full slice) again":                    630,
		"Append(into room)":                                  7703,
		"Append(into room) again":                            630,
		"AppendHalves(into a full slice)":                    7703,
		"AppendHalves(into a full slice) again":              630,
		"AppendHalves(into room)":                            7703,
		"AppendHalves(into room) again":                      630,
		"AppendString(into a full slice)":                    15571,
		"AppendString(into room)":                            15571,
		"FromBytes":                                          1514,
		"NewFormat":                                          12,
		"NewFormat with the reader's read refusal alone":     12,
		"NewFormat with the reader's refusals":               12,
		"NewFormat with the reader's write refusal alone":    12,
		"Parse(a string)":                                    17529,
		"ParseBytes(among octets of no UTF-8)":               17529,
		"ParseBytes(among what it reads)":                    17529,
		"ParseBytes(cut at its end)":                         17529,
		"ParseBytes(whole)":                                  17529,
		"ParseBytes(with room past it)":                      17529,
		"ParseRange(among characters past U+FFFF)":           17529,
		"ParseRange(among no UTF-8)":                         17529,
		"ParseRange(among what it reads)":                    17529,
		"ParseString(a string)":                              17529,
		"ParseStringBytes(among octets of no UTF-8)":         17529,
		"ParseStringBytes(among what it reads)":              17529,
		"ParseStringBytes(cut at its end)":                   17529,
		"ParseStringBytes(whole)":                            17529,
		"ParseStringBytes(with room past it)":                17529,
		"ParseStringRange(among characters past U+FFFF)":     17529,
		"ParseStringRange(among no UTF-8)":                   17529,
		"ParseStringRange(among what it reads)":              17529,
		"ParseValue(a string)":                               17529,
		"ParseValueBytes(among octets of no UTF-8)":          17529,
		"ParseValueBytes(among what it reads)":               17529,
		"ParseValueBytes(cut at its end)":                    17529,
		"ParseValueBytes(whole)":                             17529,
		"ParseValueBytes(with room past it)":                 17529,
		"ParseValueRange(among characters past U+FFFF)":      17529,
		"ParseValueRange(among no UTF-8)":                    17529,
		"ParseValueRange(among what it reads)":               17529,
		"TimeOf":                                             169866,
		"TimestampField":                                     169866,
		"TryParse(a string)":                                 17529,
		"TryParseBytes(among octets of no UTF-8)":            17529,
		"TryParseBytes(among what it reads)":                 17529,
		"TryParseBytes(cut at its end)":                      17529,
		"TryParseBytes(whole)":                               17529,
		"TryParseBytes(with room past it)":                   17529,
		"TryParseRange(among characters past U+FFFF)":        17529,
		"TryParseRange(among no UTF-8)":                      17529,
		"TryParseRange(among what it reads)":                 17529,
		"TryParseString(a string)":                           17529,
		"TryParseStringBytes(among octets of no UTF-8)":      17529,
		"TryParseStringBytes(among what it reads)":           17529,
		"TryParseStringBytes(cut at its end)":                17529,
		"TryParseStringBytes(whole)":                         17529,
		"TryParseStringBytes(with room past it)":             17529,
		"TryParseStringRange(among characters past U+FFFF)":  17529,
		"TryParseStringRange(among no UTF-8)":                17529,
		"TryParseStringRange(among what it reads)":           17529,
		"TryParseValue(a string)":                            17529,
		"TryParseValueBytes(among octets of no UTF-8)":       17529,
		"TryParseValueBytes(among what it reads)":            17529,
		"TryParseValueBytes(cut at its end)":                 17529,
		"TryParseValueBytes(whole)":                          17529,
		"TryParseValueBytes(with room past it)":              17529,
		"TryParseValueRange(among characters past U+FFFF)":   17529,
		"TryParseValueRange(among no UTF-8)":                 17529,
		"TryParseValueRange(among what it reads)":            17529,
		"Valid(a string)":                                    17529,
		"ValidBytes(among octets of no UTF-8)":               17529,
		"ValidBytes(among what it reads)":                    17529,
		"ValidBytes(cut at its end)":                         17529,
		"ValidBytes(whole)":                                  17529,
		"ValidBytes(with room past it)":                      17529,
		"ValidRange(among characters past U+FFFF)":           17529,
		"ValidRange(among no UTF-8)":                         17529,
		"ValidRange(among what it reads)":                    17529,
		"VariantOf":                                          169866,
		"VersionOf":                                          169866,
		"Writable":                                           7703,
		"Writable again":                                     630,
		"WritableHalves":                                     7703,
		"WritableHalves again":                               630,
		"WritableString":                                     15571,
		"by NewFormat":                                       307194,
		"by NewFormat with the reader's read refusal alone":  25584,
		"by NewFormat with the reader's refusals":            307194,
		"by NewFormat with the reader's write refusal alone": 281610,
		"by Standard":                                        113127,
		"by StandardBraced":                                  87030,
		"by StandardCompact":                                 79299,
		"read again":                                         210,
		"read back":                                          1514,
	},
}
