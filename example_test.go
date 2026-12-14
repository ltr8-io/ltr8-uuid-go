package uuids_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"uuid"

	uuids "github.com/ltr8-io/ltr8-uuid-go"
)

func Example() {
	id, err := uuids.Parse("017F22E2-79B0-7CC3-98C4-DC0C0C07398F")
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

func ExampleParse() {
	_, err := uuids.Parse("urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	if refusal, ok := errors.AsType[*uuids.ParseError](err); ok {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	_, err = uuids.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf")
	fmt.Println(err)
	// Output:
	// DIGIT 0
	// uuids: text ends at index 35, before its 36th character
}

func ExampleNewParser() {
	parser, err := uuids.NewParser(uuids.ParserOptions{
		Variants: []uuids.Variant{uuids.VariantIETF},
		Versions: []int{4, 7},
	})
	if err != nil {
		panic(err)
	}
	_, err = parser.Parse("919108f7-52d1-4320-9bac-f847db4148a8")
	fmt.Println(err)
	_, err = parser.Parse("c232ab00-9414-11ec-b3c8-9f6bdeced846") // A version 1.
	if refusal, ok := errors.AsType[*uuids.ConstraintError](err); ok {
		fmt.Println(refusal.Constraint, refusal.UUID)
	}
	// Output:
	// <nil>
	// Versions c232ab00-9414-11ec-b3c8-9f6bdeced846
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

func ExampleParse_range() {
	line := "id=f81d4fae-7dec-11d0-a765-00a0c91e6bf6;"
	id, err := uuids.Parse(line[3:39])
	fmt.Println(id, err)
	_, err = uuids.Parse(line[3:40]) // An index counts from the slice's start.
	if refusal, ok := errors.AsType[*uuids.ParseError](err); ok {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	// Output:
	// f81d4fae-7dec-11d0-a765-00a0c91e6bf6 <nil>
	// LENGTH 36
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
	if len(blocks) < 4 {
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
