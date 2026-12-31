//go:build darwin || linux

package uuids_test

import (
	"runtime/debug"
	"syscall"
	"testing"
	"unsafe"
	"uuid"

	uuids "ltr8.io/uuid"
)

// sinkByte keeps a read that the compiler would otherwise take out.
var sinkByte byte

// fenced answers a text of prefix followed by n bytes that cannot be read: prefix ends a page that
// can be read, and the pages after it fault on any read. It is the same memory as a string and as
// octets.
func fenced(t *testing.T, prefix string, n int) (string, []byte) {
	t.Helper()
	page := syscall.Getpagesize()
	size := page + (n+page-1)/page*page
	mem, err := syscall.Mmap(-1, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		// A skip is not seen in the log, and nothing else holds the rule.
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	copy(mem[page-len(prefix):], prefix)
	if err := syscall.Mprotect(mem[page:], syscall.PROT_NONE); err != nil {
		t.Fatalf("the fence is not made: %v", err)
	}
	octets := mem[page-len(prefix) : page+n]
	return unsafe.String(&octets[0], len(octets)), octets
}

// At most 36 bytes of a text of RFC 9562's form are read to judge it, and its length: a check, a
// quiet read and a read whose caller's refusal answers an error it holds read nothing past them,
// so a text of any length costs no more than one of 37 bytes. Every byte past the 36th here faults
// where it is read, so a read past them is a failed test and no crash. Only the library's own error
// of a text refused for its length counts the text whole, for its message, and that read is the
// guard's proof.
func TestNoReadLooksPast36Bytes(t *testing.T) { noReadLooksPast(t, uuids.FormHyphenated) }

// A read of the compact form reads no more than 32 bytes, and one of the braced no more than 38,
// as a read of RFC 9562's text reads no more than 36.
func TestNoReadOfAFormLooksPastItsLength(t *testing.T) {
	noReadLooksPast(t, uuids.FormCompact)
	noReadLooksPast(t, uuids.FormBraced)
}

func noReadLooksPast(t *testing.T, form uuids.Form) {
	t.Helper()
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	held, err := uuids.NewFormat(uuids.Options{Form: form, ReadRefusal: heldRead{}, WriteRefusal: heldWrite{}})
	if err != nil {
		t.Fatal(err)
	}
	options, err := uuids.NewFormat(uuids.Options{Form: form, Versions: []int{1}})
	if err != nil {
		t.Fatal(err)
	}
	standard := formats[form]
	whole := spelling(form, uuid.MustParse(sample))
	for _, prefix := range []string{whole, whole[:20] + "x" + whole[21:]} {
		text, octets := fenced(t, prefix, 1<<20)
		n := len(prefix)
		for name, call := range map[string]func() bool{
			"Valid":               func() bool { return standard.Valid(text) },
			"ValidRange":          func() bool { return standard.ValidRange(text, 0, len(text)) },
			"ValidBytes":          func() bool { return standard.ValidBytes(octets, 0, len(octets)) },
			"TryParse":            func() bool { _, ok := standard.TryParse(text); return ok },
			"TryParseBytes":       func() bool { _, ok := standard.TryParseBytes(octets, 0, len(octets)); return ok },
			"TryParseString":      func() bool { _, ok := standard.TryParseString(text); return ok },
			"TryParseValue":       func() bool { _, ok := uuids.TryParseValue(standard, text, ofHalves); return ok },
			"WritableString":      func() bool { return options.WritableString(text) },
			"a held read refusal": func() bool { _, err := held.Parse(text); return err != errRecorded },
			"a held refusal of ParseRange": func() bool {
				_, err := held.ParseRange(text, 0, len(text))
				return err != errRecorded
			},
			"a held write refusal": func() bool { _, err := held.AppendString(nil, text); return err != errRecorded },
		} {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s of %q and more: a byte past the %dth was read: %v", name, prefix, n, r)
					}
				}()
				if call() {
					t.Errorf("%s of %q and more: the text is read", name, prefix)
				}
			}()
		}
		// A refusal of a character is made where it is found, and reads no further.
		if prefix != whole {
			if _, err := standard.Parse(text); err == nil {
				t.Error("a text with a fault is read")
			}
		}
	}
	// The guard holds: the library's error for the length counts the text, and faults.
	text, _ := fenced(t, whole, 1<<20)
	if recovered(func() { _, _ = standard.Parse(text) }) == nil {
		t.Errorf("the library's error of a long text read none of what follows the %dth byte", len(whole))
	}
	if recovered(func() { sinkByte = text[len(whole)] }) == nil {
		t.Errorf("the byte after the %dth was readable", len(whole))
	}
}

// sameText is a refusal that keeps where the text it is handed lies.
type sameText struct{ data *byte }

func (s *sameText) Syntax(text string, _, _ int, _ *uuids.Format, _ uuids.Reason, _ int) error {
	s.data = unsafe.StringData(text)
	return errRecorded
}

func (s *sameText) Constraint(text string, _, _ int, _ *uuids.Format, _ uuids.Constraint, _ uuids.Variant, _ int) error {
	s.data = unsafe.StringData(text)
	return errRecorded
}

type sameWrite struct{ data *byte }

func (s *sameWrite) Syntax(text string, _ *uuids.Format, _ uuids.Reason, _ int) error {
	s.data = unsafe.StringData(text)
	return errRecorded
}

func (s *sameWrite) Constraint(text string, _ *uuids.Format, _ uuids.Constraint, _ uuids.Variant, _ int) error {
	s.data = unsafe.StringData(text)
	return errRecorded
}

// A read's refusal is handed the very string the read was given, the same bytes in memory and no
// copy, by each read of a string, whole or a range, for a syntax and for an option; a read of a
// []byte hands a string of its own, none of the array's memory. A write of a text hands the
// caller's own string, and a write of a UUID a string made for the call.
func TestARefusalIsHandedTheVeryText(t *testing.T) {
	read, write := &sameText{}, &sameWrite{}
	f, err := uuids.NewFormat(uuids.Options{Versions: []int{4}, ReadRefusal: read, WriteRefusal: write})
	if err != nil {
		t.Fatal(err)
	}
	broken := "xx" + sample[:20] + "x" + sample[21:] + "yy"
	refused := "xx" + sample + "yy"
	for name, call := range map[string]func() (string, error){
		"Parse":                func() (string, error) { _, err := f.Parse(broken); return broken, err },
		"ParseRange":           func() (string, error) { _, err := f.ParseRange(broken, 2, 38); return broken, err },
		"ParseRange of a UUID": func() (string, error) { _, err := f.ParseRange(refused, 2, 38); return refused, err },
		"ParseStringRange":     func() (string, error) { _, err := f.ParseStringRange(refused, 2, 38); return refused, err },
		"ParseValueRange": func() (string, error) {
			_, err := uuids.ParseValueRange(f, broken, 2, 38, ofHalves)
			return broken, err
		},
	} {
		read.data = nil
		text, err := call()
		if err != errRecorded || read.data != unsafe.StringData(text) {
			t.Errorf("%s: %v, handed another string", name, err)
		}
	}
	octets := []byte(refused)
	read.data = nil
	if _, err := f.ParseBytes(octets, 2, 38); err != errRecorded || read.data == nil || read.data == &octets[0] {
		t.Error("ParseBytes hands the array's own memory, or nothing")
	}
	for _, text := range []string{sample, sample[1:]} {
		write.data = nil
		if _, err := f.AppendString(nil, text); err != errRecorded || write.data != unsafe.StringData(text) {
			t.Errorf("AppendString of %q hands another string", text)
		}
	}
	write.data = nil
	id := uuid.MustParse(sample)
	if _, err := f.Append(nil, id); err != errRecorded || write.data == nil || write.data == &id[0] {
		t.Error("Append hands the UUID's own memory, or nothing")
	}
}
