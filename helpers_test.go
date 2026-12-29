package uuids_test

import (
	"encoding/binary"
	"errors"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

// pad is put before and after a text for the reads of a range: a character beyond the Basic
// Multilingual Plane, one of two bytes, an octet that is no UTF-8 and a digit, so that an index
// counted from the range and not from the whole text, or a read past the range's end, is caught.
const pad = "\U0001F600\u00e9\xff0"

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

// second answers the error of a call that answers a value and an error.
func second[T any](_ T, err error) error { return err }

// The suite holds no text that is a lone surrogate, which has no bytes, and a text that looks like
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
