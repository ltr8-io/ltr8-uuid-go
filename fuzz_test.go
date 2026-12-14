package uuids_test

import (
	"strings"
	"testing"
	"uuid"

	uuids "github.com/ltr8-io/ltr8-uuid-go"
)

// optionsOfBits makes options of 22 bits: four for the variants, sixteen for the versions, and one
// each for whether either list is set.
func optionsOfBits(bits uint32) (options uuids.ParserOptions, makes bool) {
	names := []uuids.Variant{uuids.VariantNCSCompatible, uuids.VariantIETF,
		uuids.VariantMicrosoftCompatible, uuids.VariantReservedFuture}
	variantsSet, versionsSet := bits>>20&1 == 1, bits>>21&1 == 1
	if variantsSet {
		options.Variants = []uuids.Variant{}
		for i, name := range names {
			if bits>>i&1 == 1 {
				options.Variants = append(options.Variants, name)
			}
		}
	}
	if versionsSet {
		options.Versions = []int{}
		for v := range 16 {
			if bits>>(4+v)&1 == 1 {
				options.Versions = append(options.Versions, v)
			}
		}
	}
	makes = (!variantsSet || len(options.Variants) > 0) && (!versionsSet || len(options.Versions) > 0) &&
		(!variantsSet || !versionsSet || bits>>1&1 == 1)
	return options, makes
}

// FuzzParse asks every read of any bytes, and holds the answers to the second reading of the form
// and to each other.
func FuzzParse(f *testing.F) {
	for _, text := range []string{
		"", "-", sample, strings.ToUpper(sample), "{" + sample + "}", "urn:uuid:" + sample,
		strings.ReplaceAll(sample, "-", ""), sample + "0", sample[:35], "1-2-3-4-5", "\x00", "\xed\xa0\x80",
		"017f22e2-79b0-7cc3-98c4-dc0c0c07398f", "c232ab00-9414-11ec-b3c8-9f6bdeced846",
		"1ec9414c-232a-6b00-b3c8-9f6bdeced846", "00000000-0000-0000-0000-000000000000",
		"ffffffff-ffff-ffff-ffff-ffffffffffff", sample[:8] + "‐" + sample[9:],
	} {
		f.Add(text, uint32(0))
		f.Add(text, uint32(0x3fffff))
		f.Add(text, uint32(1<<20|1<<1|1<<21|1<<(4+1)))
	}
	f.Fuzz(func(t *testing.T, text string, bits uint32) {
		checkText(t, text)
		id, err := uuids.Parse(text)
		options, makes := optionsOfBits(bits)
		parser, optionsErr := uuids.NewParser(options)
		if (optionsErr == nil) != makes {
			t.Fatalf("%+v: %v, want a parser: %v", options, optionsErr, makes)
		}
		if optionsErr != nil {
			return
		}
		pid, perr := parser.Parse(text)
		switch {
		case err != nil:
			if perr == nil || perr.Error() != err.Error() {
				t.Fatalf("%q: %v and %v", text, err, perr)
			}
		case perr == nil:
			if pid != id || !parser.Valid(text) {
				t.Fatalf("%q: %v and %v", text, id, pid)
			}
		default:
			constraint, ok := perr.(*uuids.ConstraintError)
			if !ok || constraint.UUID != id || pid != (uuid.UUID{}) || parser.Valid(text) {
				t.Fatalf("%q: %v", text, perr)
			}
		}
	})
}
