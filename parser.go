package uuids

import (
	"errors"
	"fmt"
	"uuid"
)

// ParserOptions are the options of a [Parser]. A list is the set that it holds, so a variant or a
// version named twice admits what it would named once.
type ParserOptions struct {
	// Variants admits the UUIDs of the variants listed, and refuses any other. A nil list is an
	// option not set, which admits every variant. A list that is empty and not nil admits nothing,
	// and [NewParser] refuses it.
	Variants []Variant
	// Versions admits the UUIDs of [VariantIETF] whose version is listed, 0 to 15, and refuses any
	// other, those of another variant among them, since only that variant has a version. A nil list
	// is an option not set. A list that is empty and not nil admits nothing, and [NewParser]
	// refuses it, as it does a version outside 0 to 15, and a list of versions beside a list of
	// variants that lacks [VariantIETF], which would admit nothing.
	Versions []int
}

// A Parser reads the text of a UUID as [Parse] does, and refuses a UUID that its options do not
// admit. The zero Parser has no option, and admits every UUID. Two Parsers cannot be compared with
// ==, which does not compile, since parsers made from different options may admit the same UUIDs.
type Parser struct {
	// Parsers made from different options may admit the same UUIDs, and == would tell them apart.
	_ [0]func()

	variantsSet bool
	variants    uint8 // A bit for each of variants, by its index.
	versionsSet bool
	versions    uint16 // A bit for each version.
}

// NewParser makes a parser that admits what options lists. It refuses options that admit no UUID,
// or that name what is no variant or no version, with an error that is neither of the errors of a
// text. The parser holds none of the caller's slices.
//
// The Parser beside an error is the zero one, which admits every UUID. A caller who ignores the
// error, as in "p, _ := NewParser(...)", has no option at all, so the error is never to be ignored.
func NewParser(options ParserOptions) (Parser, error) {
	var p Parser
	if options.Variants != nil {
		if len(options.Variants) == 0 {
			return Parser{}, errors.New("uuids: Variants is empty, and admits nothing")
		}
		p.variantsSet = true
		for _, v := range options.Variants {
			i := variantIndexOf(v)
			if i < 0 {
				return Parser{}, fmt.Errorf("uuids: Variants holds %q, which is no variant", string(v))
			}
			p.variants |= 1 << i
		}
	}
	if options.Versions != nil {
		if len(options.Versions) == 0 {
			return Parser{}, errors.New("uuids: Versions is empty, and admits nothing")
		}
		p.versionsSet = true
		for _, v := range options.Versions {
			if v < 0 || v > 15 {
				return Parser{}, fmt.Errorf("uuids: Versions holds %d, which is no version, 0 to 15", v)
			}
			p.versions |= 1 << v
		}
		if p.variantsSet && p.variants&(1<<variantIndexOf(VariantIETF)) == 0 {
			return Parser{}, errors.New(
				"uuids: Versions is set, and Variants lacks IETF, the one variant with a version")
		}
	}
	return p, nil
}

func variantIndexOf(v Variant) int {
	for i, known := range variants {
		if v == known {
			return i
		}
	}
	return -1
}

// judge answers the option that id breaks, or "" where it breaks none. The variants are judged
// first.
func (p Parser) judge(id uuid.UUID) Constraint {
	if p.variantsSet && p.variants&(1<<variantIndex(id)) == 0 {
		return ConstraintVariants
	}
	if p.versionsSet {
		if version, ok := VersionOf(id); !ok || p.versions&(1<<version) == 0 {
			return ConstraintVersions
		}
	}
	return ""
}

// Parse reads text as [Parse] does. A text that is no UUID's is refused first, with a
// [*SyntaxError]. A UUID that the options do not admit is refused with a [*ConstraintError] that
// names the option. The UUID beside either is the zero value.
func (p Parser) Parse(text string) (uuid.UUID, error) {
	id, err := Parse(text)
	if err != nil {
		return uuid.UUID{}, err
	}
	if constraint := p.judge(id); constraint != "" {
		return uuid.UUID{}, &ConstraintError{Constraint: constraint}
	}
	return id, nil
}

// Valid reports whether text is a UUID's that the options admit, as [Parser.Parse] does.
func (p Parser) Valid(text string) bool {
	id, reason, _ := scan(text)
	return reason == "" && p.judge(id) == ""
}
