package uuids_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

func Example() {
	id, err := uuids.Standard.Parse("017F22E2-79B0-7CC3-98C4-DC0C0C07398F")
	if err != nil {
		panic(err)
	}
	version, _ := uuids.VersionOf(id)
	when, _ := uuids.TimeOf(id)
	fmt.Println(id, uuids.VariantOf(id), version, when)
	fmt.Println(when.UnixMilli())
	// Output:
	// 017f22e2-79b0-7cc3-98c4-dc0c0c07398f IETF 7 2022-02-22 19:22:22 +0000 UTC
	// 1645557742000
}

func ExampleFormat_Parse() {
	_, err := uuids.Standard.Parse("urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	_, err = uuids.Standard.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf")
	fmt.Println(err)
	// Output:
	// DIGIT 0
	// uuids: text of 35 code points ends at index 35, before its 36th character
}

func ExampleForm() {
	id := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	for _, f := range []*uuids.Format{uuids.Standard, uuids.StandardCompact, uuids.StandardBraced} {
		text, _ := f.Append(nil, id)
		back, err := f.Parse(strings.ToUpper(string(text)))
		fmt.Printf("%s %v %v\n", text, back == id, err)
	}
	_, err := uuids.StandardBraced.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	fmt.Println(err)
	_, err = uuids.StandardCompact.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	fmt.Println(err)
	_, err = uuids.StandardBraced.Parse("{f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	fmt.Println(err)
	_, err = uuids.NewFormat(uuids.Options{Form: 3})
	fmt.Println(err)
	// Output:
	// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 true <nil>
	// f81d4fae7dec11d0a76500a0c91e6bf6 true <nil>
	// {f81d4fae-7dec-11d0-a765-00a0c91e6bf6} true <nil>
	// uuids: no opening brace at index 0
	// uuids: no hexadecimal digit at index 8
	// uuids: text of 37 code points ends at index 37, before its 38th character
	// uuids: Form is 3, which is no form
}

func ExampleFormat_ParseRange() {
	line := "id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6;"
	id, err := uuids.Standard.ParseRange(line, 3, 39)
	fmt.Println(id, err)
	_, err = uuids.Standard.ParseRange(line, 3, 40) // An index counts from the start of line.
	if refusal, ok := errors.AsType[*uuids.SyntaxError](err); ok {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	octets := []byte(line)
	id, err = uuids.Standard.ParseBytes(octets, 3, 39)
	fmt.Println(id, err)
	// Output:
	// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
	// LENGTH 39
	// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
}

func ExampleNewFormat() {
	format, err := uuids.NewFormat(uuids.Options{
		Variants: []uuids.Variant{uuids.VariantIETF},
		Versions: []int{4, 7},
	})
	if err != nil {
		panic(err)
	}
	_, err = format.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
	fmt.Println(err)
	_, err = format.Parse("c232ab00-9414-11ec-b3c8-9f6bdeced846") // A version 1.
	if refusal, ok := errors.AsType[*uuids.ConstraintError](err); ok {
		fmt.Println(refusal.Constraint)
	}
	dst, err := format.Append([]byte("id="), uuid.Nil())
	fmt.Printf("%s %v\n", dst, err)
	// Output:
	// <nil>
	// Versions
	// id= uuids: the UUID is refused by Variants
}

func ExampleFormat_Append() {
	id := uuid.MustParse("F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6")
	dst, err := uuids.Standard.Append([]byte("id="), id)
	fmt.Printf("%s %v\n", dst, err)
	dst, err = uuids.Standard.AppendString(nil, "F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6")
	fmt.Printf("%s %v\n", dst, err)
	_, err = uuids.Standard.AppendString(nil, "{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}")
	fmt.Println(err)
	// Output:
	// id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
	// F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6 <nil>
	// uuids: no hexadecimal digit at index 0
}

// A key of the caller's own, made of the two halves and written from them.
type key struct{ high, low uint64 }

func ExampleParseValue() {
	k, err := uuids.ParseValue(uuids.Standard, "017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
		func(most, least uint64) key { return key{most, least} })
	fmt.Printf("%#x %#x %v\n", k.high, k.low, err)
	dst, err := uuids.Standard.AppendHalves(nil, k.high, k.low)
	fmt.Printf("%s %v\n", dst, err)
	// Output:
	// 0x17f22e279b07cc3 0x98c4dc0c0c07398f <nil>
	// 017f22e2-79b0-7cc3-98c4-dc0c0c07398f <nil>
}

// errField is a caller's own error, which names the field the text was read for.
type errField struct{ field string }

func (e errField) Error() string { return "the field " + e.field + " is no UUID" }

// fieldRefusal is a caller's own refusal of a read.
type fieldRefusal struct{ field string }

func (r fieldRefusal) Syntax(text string, from, to int, f *uuids.Format, reason uuids.Reason,
	index int) error {
	return errField{r.field}
}

func (r fieldRefusal) Constraint(text string, from, to int, f *uuids.Format,
	constraint uuids.Constraint, variant uuids.Variant, version int) error {
	return fmt.Errorf("the field %s is a UUID of %s, version bits %d, and %s refuses it",
		r.field, variant, version, constraint)
}

func ExampleReadRefusal() {
	format, err := uuids.NewFormat(uuids.Options{
		Versions:    []int{7},
		ReadRefusal: fieldRefusal{"order"},
	})
	if err != nil {
		panic(err)
	}
	_, err = format.Parse("not a UUID")
	fmt.Println(err, errors.As(err, new(errField)))
	_, err = format.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
	fmt.Println(err)
	// Output:
	// the field order is no UUID true
	// the field order is a UUID of IETF, version bits 4, and Versions refuses it
}

func ExampleFromBytes() {
	id := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	back, err := uuids.FromBytes(id[:])
	fmt.Println(back == id, err)
	_, err = uuids.FromBytes(id[:15])
	fmt.Println(err)
	// Output:
	// true <nil>
	// uuids: 15 octets, and a UUID has 16
}

// The README's examples are these, which run: a block of the README that no example holds fails.
func TestReadmeExamplesAreRun(t *testing.T) {
	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(readme), -1)
	if len(blocks) < 7 {
		t.Errorf("the README has %d examples", len(blocks))
	}
	unindented := regexp.MustCompile(`(?m)^[\t ]+`)
	run := unindented.ReplaceAllString(string(source), "")
	for _, block := range blocks {
		if !strings.Contains(run, unindented.ReplaceAllString(block[1], "")) {
			t.Errorf("no example test has this of the README:\n%s", block[1])
		}
	}
}
