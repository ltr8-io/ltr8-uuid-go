package uuids

import (
	"strings"
	"testing"
)

// The scan is given a whole text and reads its first 36 bytes and its length alone: what follows
// the 36th changes no answer, whatever it is. No clock is read, since a text cut after the 37th
// byte answers as the whole does.
func TestTheScanReadsNoMoreThan36Bytes(t *testing.T) {
	const text = "f81d4fae-7dec-11d0-a765-00a0c91e6bf6"
	for _, head := range []string{
		text + "0", text + "\xff", text + "-", text[:8] + "x" + text[9:] + "0",
		text[:8] + "0" + text[9:] + "0", "x" + text[1:] + "0", strings.Repeat("-", 37),
	} {
		if len(head) != textLength+1 {
			t.Fatalf("%q is no 37 bytes", head)
		}
		id, reason, index := scan(head, &layouts[FormHyphenated])
		for _, tail := range []string{"0", "-", "\xff", "x", strings.Repeat("-", 1<<16), strings.Repeat("0", 1<<16)} {
			wholeID, wholeReason, wholeIndex := scan(head+tail, &layouts[FormHyphenated])
			if wholeID != id || wholeReason != reason || wholeIndex != index {
				t.Errorf("%q and %d bytes more: %s at %d, then %s at %d",
					head, len(tail), reason, index, wholeReason, wholeIndex)
			}
		}
	}
}

// The scan of each other form reads its first 32 or 38 bytes and its length alone, as the scan of
// the 36 characters reads its first 36.
func TestTheScanOfEachFormReadsNoMoreThanItsLength(t *testing.T) {
	for form, text := range map[Form]string{
		FormCompact: "f81d4fae7dec11d0a76500a0c91e6bf6",
		FormBraced:  "{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}",
	} {
		l := &layouts[form]
		if len(text) != l.size {
			t.Fatalf("%q is no %d bytes", text, l.size)
		}
		for _, head := range []string{
			text + "0", text + "\xff", text + "}", "x" + text[1:] + "0", text[:9] + "x" + text[10:] + "0",
			strings.Repeat("-", l.size+1), strings.Repeat("{", l.size+1),
		} {
			id, reason, index := scan(head, l)
			for _, tail := range []string{"0", "}", "\xff", strings.Repeat("0", 1<<16)} {
				wholeID, wholeReason, wholeIndex := scan(head+tail, l)
				if wholeID != id || wholeReason != reason || wholeIndex != index {
					t.Errorf("form %d, %q and %d bytes more: %s at %d, then %s at %d",
						form, head, len(tail), reason, index, wholeReason, wholeIndex)
				}
			}
		}
	}
}

// The layouts are the forms' texts: the places that hold no digit, and each form's length.
func TestTheLayoutsAreTheForms(t *testing.T) {
	for form, want := range map[Form]string{
		FormHyphenated: "........-....-....-....-............",
		FormCompact:    "................................",
		FormBraced:     "{........-....-....-....-............}",
	} {
		l := &layouts[form]
		var got []byte
		for i := range l.size {
			c := l.places[i]
			if c == 0 {
				c = '.'
			}
			got = append(got, c)
		}
		if string(got) != want || l.form != form || l.size != len(want) {
			t.Errorf("form %d: %q, of form %d and %d places", form, got, l.form, l.size)
		}
	}
}
