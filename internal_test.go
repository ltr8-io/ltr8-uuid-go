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
		id, reason, index := scan(head)
		for _, tail := range []string{"0", "-", "\xff", "x", strings.Repeat("-", 1<<16), strings.Repeat("0", 1<<16)} {
			wholeID, wholeReason, wholeIndex := scan(head + tail)
			if wholeID != id || wholeReason != reason || wholeIndex != index {
				t.Errorf("%q and %d bytes more: %s at %d, then %s at %d",
					head, len(tail), reason, index, wholeReason, wholeIndex)
			}
		}
	}
}
