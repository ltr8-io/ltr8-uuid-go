package uuids_test

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

var formats = map[string]suiteFormat{
	"uuid": {
		options:     []string{"variants", "versions"},
		reasons:     []string{"LENGTH", "SEPARATOR", "DIGIT"},
		constraints: []string{"variants", "versions"},
	},
}

// The cases of the suite at the commit that scripts/fetch-references.sh pins, by family, as the
// hub's README counts them. A moved pin changes them, and shows here what it brings.
var wantCases = map[string]int{
	"beyond-ascii": 141, "choice-rfc-contradictions": 12, "choice-times": 12, "choice-versions": 38,
	"digit-case": 115, "first-fault": 31, "grammar": 452, "lengths": 47, "module-tables": 24,
	"octets": 165, "options": 114, "rfc-examples": 16, "sampled": 400, "times": 91, "variants": 75,
	"versions": 48, "writes": 32,
}

const (
	wantCasesTotal = 1813
	// wantLoneSurrogates is the cases of the one capability this port declares that it lacks: a Go
	// string is bytes, and a lone surrogate has none. The two cases hold the texts that would be
	// one, and TestBytesThatLookLikeALoneSurrogate asks for those.
	wantLoneSurrogates = 2
	// wantOctets is the cases of the capability this port has: it reads the octets of a text with
	// the one read that serves a text.
	wantOctets = 165
)

// The cases whose versions an int of this platform cannot hold: the two of 2^53 - 1 of either sign
// where an int has 32 bits. Its type refuses them, as the contract says, and the case is run, not
// skipped.
var wantUnholdable = map[int]int{64: 0, 32: 2}[strconv.IntSize]

type result struct {
	files, cases, run, skipped, passed, unholdable int
	perFamily                                      map[string]int
	failures                                       []string
	faults                                         []string
}

// judgeHub asks the library every case of the suite of the hub checked out at hub but those of a
// lone surrogate.
func judgeHub(hub string) (*result, error) {
	cases, err := readSuite(hub, formats)
	res := &result{cases: len(cases), perFamily: map[string]int{}}
	if err != nil {
		res.faults = strings.Split(err.Error(), "\n")
	}
	entries, dirErr := os.ReadDir(filepath.Join(hub, "conformance", "cases"))
	if dirErr != nil {
		return nil, dirErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			res.files++
		}
	}
	for _, c := range cases {
		family, _, _ := strings.Cut(c.id, ".")
		res.perFamily[family]++
		if c.loneSurrogate {
			res.skipped++
			continue
		}
		res.run++
		unholdable, err := ask(c)
		if unholdable {
			res.unholdable++
		}
		if err != nil {
			res.failures = append(res.failures, fmt.Sprintf("%s: %v", c.id, err))
			continue
		}
		res.passed++
	}
	return res, nil
}

func TestHub(t *testing.T) {
	hub := hubDirectory(t, "ltr8-uuid", "LTR8_HUB_UUID")
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range res.faults {
		t.Errorf("the suite is at fault: %s", fault)
	}
	for _, failure := range res.failures {
		t.Error(failure)
	}
	for _, problem := range countsFault(res) {
		t.Error(problem)
	}
	readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	checkAgainstReadme(t, string(readme), res)
	t.Logf("%d files, %d cases: %d ran, %d passed, and %d were skipped for lone_surrogates",
		res.files, res.cases, res.run, res.passed, res.skipped)
}

// countsFault says where the suite is not the one these counts are of: a moved pin, or a suite of
// which a file is gone.
func countsFault(res *result) (problems []string) {
	if !maps.Equal(res.perFamily, wantCases) {
		problems = append(problems, fmt.Sprintf("the cases by family:\n got %v\nwant %v", res.perFamily, wantCases))
	}
	if res.files != len(wantCases) {
		problems = append(problems, fmt.Sprintf("%d files, want %d", res.files, len(wantCases)))
	}
	if res.cases != wantCasesTotal {
		problems = append(problems, fmt.Sprintf("%d cases, want %d", res.cases, wantCasesTotal))
	}
	if res.skipped != wantLoneSurrogates {
		problems = append(problems, fmt.Sprintf("%d cases skipped, want %d", res.skipped, wantLoneSurrogates))
	}
	if res.run != wantCasesTotal-wantLoneSurrogates {
		problems = append(problems, fmt.Sprintf("%d cases ran, want %d", res.run, wantCasesTotal-wantLoneSurrogates))
	}
	if res.unholdable != wantUnholdable {
		problems = append(problems, fmt.Sprintf("%d cases of a version no int holds, want %d", res.unholdable, wantUnholdable))
	}
	return problems
}

// The README of the hub counts what these constants count, so a moved pin that changes one and not
// the other is found.
func checkAgainstReadme(t *testing.T, readme string, res *result) {
	t.Helper()
	assertNoLimits(t, readme)
	families := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| ([0-9,]+) \\|").
		FindAllStringSubmatch(readme, -1) {
		n, _ := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		families[m[1]] = n
	}
	if !maps.Equal(families, wantCases) {
		t.Errorf("the README's families:\n got %v\nwant %v", families, wantCases)
	}
	capabilities := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\| ([0-9]+) \\|").FindAllStringSubmatch(readme, -1) {
		capabilities[m[1]], _ = strconv.Atoi(m[2])
	}
	if want := map[string]int{"octets": wantOctets, "lone_surrogates": wantLoneSurrogates}; !maps.Equal(capabilities, want) {
		t.Errorf("the README's capabilities:\n got %v\nwant %v", capabilities, want)
	}
	if res.perFamily["octets"] != wantOctets {
		t.Errorf("%d cases of octets, want %d", res.perFamily["octets"], wantOctets)
	}
}

// The suite is the commit that the script pins, unless a directory is named to try a change to the
// suite before it is pinned.
func TestTheSuiteIsAtItsPin(t *testing.T) {
	if os.Getenv("LTR8_HUB_UUID") != "" {
		t.Skip("another checkout of the hub is named")
	}
	script, err := os.ReadFile(filepath.Join("scripts", "fetch-references.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^HUB_PIN="([0-9a-f]{40})"$`).FindSubmatch(script)
	if pin == nil {
		t.Fatal("the script pins no commit by its full SHA")
	}
	dir := hubDirectory(t, "ltr8-uuid", "LTR8_HUB_UUID")
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("the suite is no checkout of the hub: %v", err)
	}
	if got := strings.TrimSpace(string(head)); got != string(pin[1]) {
		t.Errorf("the suite is at %s, and the script pins %s", got, pin[1])
	}
}

// A suite that is not there is a failure and not a pass.
func TestAMissingSuiteFails(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "conformance", "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := judgeHub(empty); err == nil && len(res.faults) == 0 {
		t.Error("a suite with no README passed")
	}
	readme := "The cases are written to version 2 of the case format.\n"
	if err := os.WriteFile(filepath.Join(empty, "conformance", "cases", "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := judgeHub(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.faults) == 0 || len(countsFault(res)) == 0 {
		t.Error("a suite of no case passed")
	}
	// A directory with no checkout is an error, which hubDirectory fails the test with and never
	// skips it for.
	t.Setenv("LTR8_HUB_UUID", "")
	t.Chdir(t.TempDir())
	if dir, err := findHub("ltr8-uuid", "LTR8_HUB_UUID"); err == nil || dir != "" ||
		!strings.Contains(err.Error(), "fetch-references.sh fetches it") {
		t.Errorf("a suite that is not fetched is %q, %v", dir, err)
	}
	var failed []any
	if got := hubDirectory(recorder{&failed}, "ltr8-uuid", "LTR8_HUB_UUID"); got != "" || len(failed) != 1 {
		t.Errorf("hubDirectory gives %q and fails %d times, want none and once", got, len(failed))
	}
	t.Setenv("LTR8_HUB_UUID", empty)
	if dir, err := findHub("ltr8-uuid", "LTR8_HUB_UUID"); err != nil || dir != empty {
		t.Errorf("a named checkout is %q, %v", dir, err)
	}
}

// ask asks the library one case through every read and write it has. It says whether the case
// lists a version that an int of this platform cannot hold, which the type refuses.
func ask(c suiteCase) (unholdable bool, err error) {
	if c.value != nil {
		return false, askWrite(c)
	}
	options, unholdable, err := optionsOf(c)
	if err != nil {
		return false, err
	}
	if c.refusesOption {
		if unholdable {
			return true, nil
		}
		if f, err := uuids.NewFormat(options); err == nil || f != nil {
			return false, errors.New("the options make a format, and the case refuses them")
		}
		return false, nil
	}
	format, err := uuids.NewFormat(options)
	if err != nil {
		return false, fmt.Errorf("the options are refused: %w", err)
	}
	formats := map[string]*uuids.Format{"the format of the options": format}
	if len(c.options) == 0 {
		formats["Standard"] = uuids.Standard
	}
	for by, f := range formats {
		for _, r := range readsOf(by, f) {
			id, err := r.parse(c.text)
			if err := judge(c, r, id, err); err != nil {
				return false, fmt.Errorf("%s: %w", r.by, err)
			}
			if valid := r.valid(c.text); valid != (c.accepted != nil) {
				return false, fmt.Errorf("%s: the check answers %v", r.by, valid)
			}
		}
		if err := askStrings(c, by, f); err != nil {
			return false, err
		}
		if err := askWrites(c, by, f); err != nil {
			return false, err
		}
	}
	return false, nil
}

// A reader is one read of a format, of the text as the case states it or placed in a larger text,
// whose index then counts from the larger text's start: shift is where the case's text begins, and
// -1 for a quiet read, which answers no refusal.
type reader struct {
	by    string
	shift int
	parse func(string) (uuid.UUID, error)
	valid func(string) bool
}

// pad is put before and after a case's text for the reads of a range: a character beyond the
// Basic Multilingual Plane, one of two bytes, an octet that is no UTF-8 and a digit, so that an
// index counted from the range and not from the whole text, or a read past the range's end, is
// caught.
const pad = "\U0001F600\u00e9\xff0"

// errQuiet stands for the refusal of a quiet read, which answers no error of its own.
var errQuiet = errors.New("a quiet read answers false")

// ofHalves makes a UUID of its two halves, as a caller's value function does, apart from the
// library.
func ofHalves(most, least uint64) (id uuid.UUID) {
	binary.BigEndian.PutUint64(id[:8], most)
	binary.BigEndian.PutUint64(id[8:], least)
	return id
}

// halvesOf answers the two halves of a UUID, apart from the library.
func halvesOf(id uuid.UUID) (most, least uint64) {
	return binary.BigEndian.Uint64(id[:8]), binary.BigEndian.Uint64(id[8:])
}

// readsOf are the reads of a format that answer a UUID, each of the case's text: of the whole text,
// of a range of a larger text, and of a range of octets, each by its read, its quiet read and the
// read by a value function, and each beside its check.
func readsOf(by string, f *uuids.Format) []reader {
	shift := len(pad)
	ranged := func(text string) (string, int, int) { return pad + text + pad, shift, shift + len(text) }
	quiet := func(id uuid.UUID, ok bool) (uuid.UUID, error) {
		if !ok {
			return id, errQuiet
		}
		return id, nil
	}
	validRange := func(text string) bool { return f.ValidRange(ranged(text)) }
	validBytes := func(text string) bool {
		whole, from, to := ranged(text)
		return f.ValidBytes([]byte(whole), from, to)
	}
	return []reader{
		{by + " Parse", 0, f.Parse, f.Valid},
		{by + " ParseRange", shift, func(text string) (uuid.UUID, error) {
			return f.ParseRange(ranged(text))
		}, validRange},
		{by + " ParseBytes", shift, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return f.ParseBytes([]byte(whole), from, to)
		}, validBytes},
		{by + " TryParse", -1, func(text string) (uuid.UUID, error) {
			return quiet(f.TryParse(text))
		}, f.Valid},
		{by + " TryParseRange", -1, func(text string) (uuid.UUID, error) {
			return quiet(f.TryParseRange(ranged(text)))
		}, validRange},
		{by + " TryParseBytes", -1, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return quiet(f.TryParseBytes([]byte(whole), from, to))
		}, validBytes},
		{by + " ParseValue", 0, func(text string) (uuid.UUID, error) {
			return uuids.ParseValue(f, text, ofHalves)
		}, f.Valid},
		{by + " ParseValueRange", shift, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return uuids.ParseValueRange(f, whole, from, to, ofHalves)
		}, validRange},
		{by + " ParseValueBytes", shift, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return uuids.ParseValueBytes(f, []byte(whole), from, to, ofHalves)
		}, validBytes},
		{by + " TryParseValue", -1, func(text string) (uuid.UUID, error) {
			return quiet(uuids.TryParseValue(f, text, ofHalves))
		}, f.Valid},
		{by + " TryParseValueRange", -1, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return quiet(uuids.TryParseValueRange(f, whole, from, to, ofHalves))
		}, validRange},
		{by + " TryParseValueBytes", -1, func(text string) (uuid.UUID, error) {
			whole, from, to := ranged(text)
			return quiet(uuids.TryParseValueBytes(f, []byte(whole), from, to, ofHalves))
		}, validBytes},
	}
}

// askStrings asks the reads of a format that answer the text as given, and its write of a text,
// which agree with its read of a UUID: the same text read, the same refusal.
func askStrings(c suiteCase, by string, f *uuids.Format) error {
	whole, from, to := pad+c.text+pad, len(pad), len(pad)+len(c.text)
	_, wantErr := f.Parse(c.text)
	type answer struct {
		by    string
		shift int
		text  string
		err   error
	}
	text, err := f.ParseString(c.text)
	answers := []answer{{"ParseString", 0, text, err}}
	text, err = f.ParseStringRange(whole, from, to)
	answers = append(answers, answer{"ParseStringRange", from, text, err})
	text, err = f.ParseStringBytes([]byte(whole), from, to)
	answers = append(answers, answer{"ParseStringBytes", from, text, err})
	written, err := f.AppendString([]byte("x"), c.text)
	if err == nil && !strings.HasPrefix(string(written), "x") {
		return fmt.Errorf("%s AppendString wrote over what was before", by)
	}
	if err == nil {
		written = written[1:]
	} else if string(written) != "x" {
		return fmt.Errorf("%s AppendString refused, and wrote %q", by, written)
	} else {
		written = nil
	}
	answers = append(answers, answer{"AppendString", 0, string(written), err})
	for _, a := range answers {
		if (a.err == nil) != (wantErr == nil) {
			return fmt.Errorf("%s %s: %v, and Parse %v", by, a.by, a.err, wantErr)
		}
		if a.err == nil {
			if a.text != c.text {
				return fmt.Errorf("%s %s answers %q, not the text", by, a.by, a.text)
			}
			continue
		}
		if a.text != "" {
			return fmt.Errorf("%s %s answers %q beside a refusal", by, a.by, a.text)
		}
		got, ok := a.err.(*uuids.SyntaxError)
		if refusal, isSyntax := wantErr.(*uuids.SyntaxError); isSyntax {
			if !ok || got.Reason != refusal.Reason || got.Index != refusal.Index+a.shift {
				return fmt.Errorf("%s %s: %v, and Parse %v", by, a.by, a.err, wantErr)
			}
		} else if !reflect.DeepEqual(a.err, wantErr) {
			return fmt.Errorf("%s %s: %v, and Parse %v", by, a.by, a.err, wantErr)
		}
	}
	for name, quiet := range map[string]func() (string, bool){
		"TryParseString":      func() (string, bool) { return f.TryParseString(c.text) },
		"TryParseStringRange": func() (string, bool) { return f.TryParseStringRange(whole, from, to) },
		"TryParseStringBytes": func() (string, bool) { return f.TryParseStringBytes([]byte(whole), from, to) },
	} {
		if text, ok := quiet(); ok != (wantErr == nil) || ok && text != c.text {
			return fmt.Errorf("%s %s answers %q, %v", by, name, text, ok)
		}
	}
	if f.WritableString(c.text) != (wantErr == nil) {
		return fmt.Errorf("%s WritableString answers %v", by, wantErr == nil)
	}
	return nil
}

// askWrites asks the writes of a UUID and of its halves of a case read. The value read is written
// as the case's written, after what dst held, and read back by the same format as the same UUID.
// The value of a text refused for an option is read again with no option, since both options judge
// the value, and its write is refused for the same option, with dst as it was.
func askWrites(c suiteCase, by string, f *uuids.Format) error {
	var id uuid.UUID
	switch {
	case c.accepted != nil:
		id, _ = f.Parse(c.text)
	case c.constraint != "":
		var err error
		if id, err = uuids.Standard.Parse(c.text); err != nil {
			return fmt.Errorf("%s: the text read again is refused: %w", by, err)
		}
	default:
		return nil
	}
	most, least := halvesOf(id)
	for name, write := range map[string]func([]byte) ([]byte, error){
		"Append":       func(dst []byte) ([]byte, error) { return f.Append(dst, id) },
		"AppendHalves": func(dst []byte) ([]byte, error) { return f.AppendHalves(dst, most, least) },
	} {
		dst := append(make([]byte, 0, 64), "x"...)
		written, err := write(dst)
		if c.constraint != "" {
			refusal, ok := err.(*uuids.ConstraintError)
			if !ok || !sameConstraint(refusal.Constraint, c.constraint) || string(written) != "x" ||
				&written[0] != &dst[0] {
				return fmt.Errorf("%s %s of the value read again: %q, %v, want a refusal by %s", by, name,
					written, err, c.constraint)
			}
			continue
		}
		if err != nil || c.written == nil || string(written) != "x"+*c.written {
			return fmt.Errorf("%s %s: %q, %v, want %v", by, name, written, err, c.written)
		}
		if back, err := f.Parse(string(written[1:])); err != nil || back != id {
			return fmt.Errorf("%s %s: %q is read back as %v, %v", by, name, written[1:], back, err)
		}
	}
	if f.Writable(id) != (c.constraint == "") || f.WritableHalves(most, least) != (c.constraint == "") {
		return fmt.Errorf("%s: Writable answers %v, WritableHalves %v", by, f.Writable(id),
			f.WritableHalves(most, least))
	}
	return nil
}

// sameConstraint says whether a constraint is the option that the suite names: the field's name,
// in Go's case.
func sameConstraint(got uuids.Constraint, want string) bool {
	return want != "" && string(got) == strings.ToUpper(want[:1])+want[1:]
}

func optionsOf(c suiteCase) (options uuids.Options, unholdable bool, err error) {
	if raw, ok := c.options["variants"]; ok {
		var names []string
		if err := json.Unmarshal(raw, &names); err != nil {
			return options, false, err
		}
		options.Variants = []uuids.Variant{}
		for _, name := range names {
			options.Variants = append(options.Variants, uuids.Variant(name))
		}
	}
	if raw, ok := c.options["versions"]; ok {
		var numbers []int64
		if err := json.Unmarshal(raw, &numbers); err != nil {
			return options, false, err
		}
		options.Versions = []int{}
		for _, n := range numbers {
			if int64(int(n)) != n {
				unholdable = true
				continue
			}
			options.Versions = append(options.Versions, int(n))
		}
	}
	return options, unholdable, nil
}

// judge holds one read of a text to the case.
func judge(c suiteCase, r reader, id uuid.UUID, err error) error {
	var syntax *uuids.SyntaxError
	var constraint *uuids.ConstraintError
	isSyntax, isConstraint := errors.As(err, &syntax), errors.As(err, &constraint)
	switch {
	case r.shift < 0 && c.accepted == nil:
		if err != errQuiet {
			return fmt.Errorf("a quiet read of a text refused answers %v", err)
		}
	case c.reason != "":
		if !isSyntax || isConstraint {
			return fmt.Errorf("got %v, want a refusal for %s", err, c.reason)
		}
		if string(syntax.Reason) != c.reason || syntax.Index != c.index+r.shift {
			return fmt.Errorf("refused for %s at %d, want %s at %d", syntax.Reason, syntax.Index, c.reason,
				c.index+r.shift)
		}
	case c.constraint != "":
		if !isConstraint || isSyntax {
			return fmt.Errorf("got %v, want a refusal by %s", err, c.constraint)
		}
		if !sameConstraint(constraint.Constraint, c.constraint) {
			return fmt.Errorf("refused by %s, want %s", constraint.Constraint, c.constraint)
		}
	default:
		if err != nil {
			return fmt.Errorf("refused: %w", err)
		}
		return judgeValue(c, id)
	}
	if id != (uuid.UUID{}) {
		return errors.New("a UUID beside a refusal")
	}
	return nil
}

func judgeValue(c suiteCase, id uuid.UUID) error {
	members, err := object(c.accepted, []string{"octets", "variant"},
		[]string{"version", "timestamp", "unix_millis", "instant"})
	if err != nil {
		return fmt.Errorf("accepted: %w", err)
	}
	str := func(key string) (s string) {
		_ = json.Unmarshal(members[key], &s)
		return s
	}
	if got := hex.EncodeToString(id[:]); got != str("octets") {
		return fmt.Errorf("octets %s, want %s", got, str("octets"))
	}
	if round, err := uuids.FromBytes(id[:]); err != nil || round != id {
		return fmt.Errorf("the octets of %v read back as %v, %v", id, round, err)
	}
	if got := uuids.VariantOf(id); string(got) != str("variant") {
		return fmt.Errorf("variant %s, want %s", got, str("variant"))
	}
	version, hasVersion := uuids.VersionOf(id)
	raw, wantVersion := members["version"]
	if hasVersion != wantVersion || hasVersion && string(raw) != strconv.Itoa(version) {
		return fmt.Errorf("version %d, %v, want %s", version, hasVersion, raw)
	}
	field, hasField := uuids.TimestampField(id)
	instant, hasTime := uuids.TimeOf(id)
	_, wantTime := members["timestamp"]
	if hasField != wantTime || hasTime != wantTime {
		return fmt.Errorf("a time: %v, %v, want %v", hasField, hasTime, wantTime)
	}
	if wantTime {
		if got := strconv.FormatInt(field, 10); got != str("timestamp") {
			return fmt.Errorf("timestamp %s, want %s", got, str("timestamp"))
		}
		if got := string(members["unix_millis"]); got != strconv.FormatInt(instant.UnixMilli(), 10) {
			return fmt.Errorf("unix_millis %d, want %s", instant.UnixMilli(), got)
		}
		// UnixNano holds the years 1678 to 2262 alone.
		nanos := new(big.Int).Mul(big.NewInt(instant.Unix()), big.NewInt(1e9))
		nanos.Add(nanos, big.NewInt(int64(instant.Nanosecond())))
		if got := nanos.String(); got != str("instant") {
			return fmt.Errorf("instant %s, want %s", got, str("instant"))
		}
		if instant.Location() != instant.UTC().Location() {
			return errors.New("a time that is not in UTC")
		}
	}
	if c.written == nil {
		return errors.New("an accepted case that holds no written")
	}
	if got := id.String(); got != *c.written {
		return fmt.Errorf("written %s, want %s", got, *c.written)
	}
	return nil
}

// askWrite asks a case that holds a value: the UUID made of its octets is written as the case
// says, by the host's String and by every write of the standard format, after what dst held, and
// read back as the same UUID.
func askWrite(c suiteCase) error {
	members, err := object(c.value, []string{"octets"}, nil)
	if err != nil {
		return err
	}
	var digits string
	if err := json.Unmarshal(members["octets"], &digits); err != nil {
		return err
	}
	octets, err := hex.DecodeString(digits)
	if err != nil {
		return err
	}
	id, err := uuids.FromBytes(octets)
	if err != nil {
		return err
	}
	if c.written == nil || id.String() != *c.written {
		return fmt.Errorf("written %s, want %v", id, c.written)
	}
	f := uuids.Standard
	most, least := halvesOf(id)
	for name, written := range map[string]func() ([]byte, error){
		"Append":       func() ([]byte, error) { return f.Append([]byte("x"), id) },
		"AppendHalves": func() ([]byte, error) { return f.AppendHalves([]byte("x"), most, least) },
	} {
		if text, err := written(); err != nil || string(text) != "x"+*c.written {
			return fmt.Errorf("%s: %q, %v, want %q", name, text, err, *c.written)
		}
	}
	if !f.Writable(id) || !f.WritableHalves(most, least) {
		return errors.New("Standard's Writable answers false")
	}
	if back, err := f.Parse(*c.written); err != nil || back != id {
		return fmt.Errorf("%q is read back as %v, %v", *c.written, back, err)
	}
	return nil
}

// The cases hold no text that is a lone surrogate, which has no bytes, and a text that looks like
// one is its three octets, each of which is refused as any octet beyond ASCII is.
func TestBytesThatLookLikeALoneSurrogate(t *testing.T) {
	for _, tc := range []struct {
		text   string
		reason uuids.Reason
		index  int
	}{
		{"\xed\xa0\x80" + "81d4fae-7dec-11d0-a765-00a0c91e6bf6", uuids.ReasonDigit, 0},
		{"f81d4fae-7dec-11d0-a765-00a0c91e6bf\xed\xa0\x80", uuids.ReasonDigit, 35},
		{"f81d4fae\xed\xa0\x80" + "7dec-11d0-a765-00a0c91e6bf6", uuids.ReasonSeparator, 8},
	} {
		for name, err := range map[string]error{
			"Parse":      second(uuids.Standard.Parse(tc.text)),
			"ParseBytes": second(uuids.Standard.ParseBytes([]byte(tc.text), 0, len(tc.text))),
		} {
			if refusal, ok := errors.AsType[*uuids.SyntaxError](err); !ok || refusal.Reason != tc.reason ||
				refusal.Index != tc.index {
				t.Errorf("%s of %q: %v", name, tc.text, err)
			}
		}
	}
}

// A path to the checkout of the hub that a planted copy is made of.
func plantedHub(t *testing.T, edit func(dir string)) *result {
	t.Helper()
	src := filepath.Join(hubDirectory(t, "ltr8-uuid", "LTR8_HUB_UUID"), "conformance", "cases")
	hub := t.TempDir()
	dir := filepath.Join(hub, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(dir)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatalf("the planted suite is not read: %v", err)
	}
	return res
}

// change replaces the first old of a file with replacement, and fails where it is not there.
func change(t *testing.T, dir, file, old, replacement string) {
	t.Helper()
	path := filepath.Join(dir, file)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s holds no %q to change", file, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A reader that passed a wrong answer would hold the library to nothing. Each test plants one in a
// copy of the cases, and the reader must fail it, where it passes the cases as they are.
func TestAPlantedWrongAnswerFailsTheReader(t *testing.T) {
	control := plantedHub(t, func(string) {})
	if len(control.failures) != 0 || len(control.faults) != 0 || len(countsFault(control)) != 0 {
		t.Fatalf("the copy fails before anything is planted: %v %v %v", control.failures, control.faults, countsFault(control))
	}
	const optionsCase = `{"id": "options.admits.4", "format": "uuid", "options": {"variants": ["IETF"]}`
	for _, tc := range []struct {
		name, file, old, replacement string
	}{
		{"an index", "lengths.json", `"index": 36`, `"index": 35`},
		{"a reason", "lengths.json", `"reason": "LENGTH"`, `"reason": "DIGIT"`},
		{"an octets", "versions.json", `"octets": "`, `"octets": "0`},
		{"a variant", "versions.json", `"variant": "IETF"`, `"variant": "NCS_COMPATIBLE"`},
		{"a version", "versions.json", `"version": 1`, `"version": 2`},
		{"a timestamp", "times.json", `"timestamp": "0"`, `"timestamp": "1"`},
		{"a unix_millis", "times.json", `"unix_millis": 0`, `"unix_millis": 1`},
		{"an instant", "times.json", `"instant": "0"`, `"instant": "1"`},
		{"a written", "digit-case.json", `"written": "`, `"written": "x`},
		{"a written of a value", "writes.json", `"written": "0`, `"written": "1`},
		{"a written under options", "options.json", `"written": "017f22e2`, `"written": "117f22e2`},
		{"a verdict, accepted for refused", "grammar.json", `"refused": {"reason": "DIGIT", "index": 0}`,
			`"accepted": {"octets": "00000000000000000000000000000000", "variant": "NCS_COMPATIBLE"}, "written": "00000000-0000-0000-0000-000000000000"`},
		{"a constraint", "options.json", `"options": {"variants": ["IETF"], "versions": [4]}, "input": "017f22e2-79b0-7cc3-98c4-dc0c0c07398f", "refused": {"constraint": "versions"}`,
			`"options": {"variants": ["IETF"], "versions": [4]}, "input": "017f22e2-79b0-7cc3-98c4-dc0c0c07398f", "refused": {"constraint": "variants"}`},
		{"options that make a format", "options.json", `"options": {"versions": [16]}`, `"options": {"versions": [15]}`},
		{"an empty list that makes a format", "options.json", `"options": {"variants": []}`, `"options": {"variants": ["IETF"]}`},
		{"options that break nothing", "options.json", optionsCase, strings.Replace(optionsCase, `["IETF"]`, `["IETF", "NCS_COMPATIBLE"]`, 1)},
	} {
		t.Run("failure/"+tc.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { change(t, dir, tc.file, tc.old, tc.replacement) })
			if len(res.failures) == 0 {
				t.Errorf("the reader passed a wrong answer; faults %v", res.faults)
			}
		})
	}
	for _, tc := range []struct {
		name, file, old, replacement string
	}{
		{"a byte past ASCII", "lengths.json", `"about": "`, "\"about\": \"\u00e9"},
		{"a family that is not the file's", "lengths.json", `{"family": "lengths"`, `{"family": "length"`},
		{"a key the contract does not name", "lengths.json", `{"id": `, `{"planted": 1, "id": `},
		{"a format the hub does not list", "lengths.json", `"format": "uuid"`, `"format": "guid"`},
		{"a null", "lengths.json", `"about": "`, `"planted": null, "about": "`},
		{"an id of another family", "lengths.json", `{"id": "lengths.`, `{"id": "length.`},
		{"an index outside the text", "lengths.json", `"index": 36`, `"index": 99`},
		{"a reason the hub does not list", "lengths.json", `"reason": "LENGTH"`, `"reason": "END"`},
		{"an option the hub does not list", "options.json", `"options": {"versions": [16]}`, `"options": {"planted": [16]}`},
		{"a constraint no option sets", "options.json", `"refused": {"constraint": "variants"}`, `"refused": {"constraint": "versions"}`},
		{"an array that holds no lone surrogate", "lengths.json", `"input": "`, `"input": [49]}, {"planted": "`},
	} {
		t.Run("fault/"+tc.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { change(t, dir, tc.file, tc.old, tc.replacement) })
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite; failures %v", res.failures)
			}
		})
	}
	t.Run("count/a file gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			if err := os.Remove(filepath.Join(dir, "grammar.json")); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite without a family passed")
		}
	})
	t.Run("count/a case gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, "variants.json"))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			lines = slices.Delete(lines, 2, 3)
			if err := os.WriteFile(filepath.Join(dir, "variants.json"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite with a case less passed")
		}
	})
}

// recorder is a failer that keeps what it is told, so that a test can see that hubDirectory fails.
type recorder struct{ failed *[]any }

func (recorder) Helper()             {}
func (r recorder) Fatal(args ...any) { *r.failed = append(*r.failed, args...) }

// second answers the error of a call that answers a value and an error.
func second[T any](_ T, err error) error { return err }
