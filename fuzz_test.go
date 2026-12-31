package uuids_test

import (
	"reflect"
	"strings"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

// optionsOfBits makes options of 24 bits: four for the variants, sixteen for the versions, one each
// for whether either list is set, and two for the form, of which 3 is none.
func optionsOfBits(bits uint32) (options uuids.Options, makes bool) {
	options.Form = uuids.Form(bits >> 22 & 3)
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
	makes = options.Form < 3 && (!variantsSet || len(options.Variants) > 0) && (!versionsSet || len(options.Versions) > 0) &&
		(!variantsSet || !versionsSet || bits>>1&1 == 1)
	return options, makes
}

// FuzzParse asks every read and write of any bytes, under any options, and holds the answers to
// the second reading of the form and to each other.
func FuzzParse(f *testing.F) {
	for _, text := range []string{
		"", "-", sample, strings.ToUpper(sample), "{" + sample + "}", "urn:uuid:" + sample,
		strings.ReplaceAll(sample, "-", ""), sample + "0", sample[:35], "1-2-3-4-5", "\x00", "\xed\xa0\x80",
		"017f22e2-79b0-7cc3-98c4-dc0c0c07398f", "c232ab00-9414-11ec-b3c8-9f6bdeced846",
		"1ec9414c-232a-6b00-b3c8-9f6bdeced846", "00000000-0000-0000-0000-000000000000",
		"ffffffff-ffff-ffff-ffff-ffffffffffff", sample[:8] + "\u2010" + sample[9:],
		"{" + strings.ReplaceAll(sample, "-", "") + "}", "{" + sample, sample + "}", "{}",
	} {
		f.Add(text, uint32(0))
		f.Add(text, uint32(0x3fffff))
		f.Add(text, uint32(1<<20|1<<1|1<<21|1<<(4+1)))
		f.Add(text, uint32(1<<22))
		f.Add(text, uint32(2<<22|0x3fffff))
		f.Add(text, uint32(3<<22))
	}
	f.Fuzz(func(t *testing.T, text string, bits uint32) {
		checkText(t, text)
		options, makes := optionsOfBits(bits)
		format, optionsErr := uuids.NewFormat(options)
		if (optionsErr == nil) != makes || (format == nil) == makes {
			t.Fatalf("%+v: %v, want a format: %v", options, optionsErr, makes)
		}
		if optionsErr != nil {
			return
		}
		id, err := formats[options.Form].Parse(text)
		fid, ferr := format.Parse(text)
		switch {
		case err != nil:
			if ferr == nil || ferr.Error() != err.Error() {
				t.Fatalf("%q: %v and %v", text, err, ferr)
			}
		case ferr == nil:
			if fid != id {
				t.Fatalf("%q: %v and %v", text, id, fid)
			}
		default:
			constraint, ok := ferr.(*uuids.ConstraintError)
			if !ok || constraint.Constraint == "" || fid != (uuid.UUID{}) {
				t.Fatalf("%q: %v", text, ferr)
			}
			// The UUID the options refuse is refused when it is written, for the same option.
			if _, werr := format.Append(nil, id); !reflect.DeepEqual(werr, ferr) || format.Writable(id) {
				t.Fatalf("%q: the write of the UUID refused: %v", text, werr)
			}
		}
		checkForms(t, format, text, fid, ferr)
	})
}
