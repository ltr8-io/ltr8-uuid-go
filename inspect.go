package uuids

import (
	"time"
	"uuid"
)

// A Variant says how the bits of a UUID are laid out (RFC 9562 section 4.1, Table 1). Its text is
// the suite's, and the same in every port.
type Variant string

const (
	// VariantNCSCompatible: the first digit of the fourth group is 0 to 7, the Nil UUID's included.
	VariantNCSCompatible Variant = "NCS_COMPATIBLE"
	// VariantIETF: the variant that RFC 9562 defines, whose first digit is 8, 9, a or b.
	VariantIETF Variant = "IETF"
	// VariantMicrosoftCompatible: the first digit is c or d.
	VariantMicrosoftCompatible Variant = "MICROSOFT_COMPATIBLE"
	// VariantReservedFuture: the first digit is e or f, the Max UUID's included.
	VariantReservedFuture Variant = "RESERVED_FUTURE"
)

// variants is every variant, in the order that a mask of them has its bits.
var variants = [...]Variant{
	VariantNCSCompatible, VariantIETF, VariantMicrosoftCompatible, VariantReservedFuture,
}

// variantIndex answers the index in variants of id's variant, whose leading bits are 0, 10, 110
// and 111.
func variantIndex(id uuid.UUID) int {
	switch top := id[8] >> 5; {
	case top < 4:
		return 0
	case top < 6:
		return 1
	case top == 6:
		return 2
	}
	return 3
}

// VariantOf answers the variant of id, whatever else its bits are.
func VariantOf(id uuid.UUID) Variant {
	return variants[variantIndex(id)]
}

// VersionOf answers the version of id, 0 to 15 as the field holds it, and whether there is one.
// There is one in [VariantIETF] alone: in another variant the same four bits are part of a layout
// that RFC 9562 does not define. The field is answered as it is, also where the RFC gives it no
// meaning: 0, and 9 to 15.
func VersionOf(id uuid.UUID) (version int, ok bool) {
	if VariantOf(id) != VariantIETF {
		return 0, false
	}
	return int(id[6] >> 4), true
}

// TimestampField answers the timestamp of a version 1, 6 or 7 UUID of [VariantIETF] as RFC 9562
// lays it out in its own unit, and whether there is one. A version 1 or 6 counts intervals of 100
// nanoseconds since 1582-10-15T00:00:00Z, in 60 bits, and a version 7 counts milliseconds since
// 1970-01-01T00:00:00Z, in 48. No other version or variant has one.
//
// The bits of a version 1 are in the order of RFC 9562's test vector, the lowest 32 bits first,
// then the middle 16, then the highest 12 after the version.
func TimestampField(id uuid.UUID) (field int64, ok bool) {
	version, ok := VersionOf(id)
	if !ok {
		return 0, false
	}
	be := func(from, to int) (v int64) {
		for _, b := range id[from:to] {
			v = v<<8 | int64(b)
		}
		return v
	}
	high12 := int64(id[6]&0x0f)<<8 | int64(id[7])
	switch version {
	case 1:
		return high12<<48 | be(4, 6)<<32 | be(0, 4), true
	case 6:
		return be(0, 4)<<28 | be(4, 6)<<12 | high12, true
	case 7:
		return be(0, 6), true
	}
	return 0, false
}

// gregorianToUnix is the intervals of 100 nanoseconds from 1582-10-15T00:00:00Z to
// 1970-01-01T00:00:00Z.
const gregorianToUnix = 122192928000000000

// TimeOf answers the time that a version 1, 6 or 7 UUID of [VariantIETF] carries, exactly, in UTC,
// and whether there is one. A version 7 is read to the millisecond: a finer fraction its maker may
// have put in the bits after the version is not read.
//
// [time.Time.UnixMilli] of the answer is the time in whole milliseconds from 1970, rounded toward
// the past, and so a time and its milliseconds fall in the same millisecond.
//
// The time holds every one that a UUID can carry, from 1582 to the year 10889. [time.Time.UnixNano]
// does not: it is right from 1678 to 2262 alone, and wraps outside them without an error. A time
// past the year 9999 is refused by the JSON encoding of a [time.Time].
func TimeOf(id uuid.UUID) (time.Time, bool) {
	field, ok := TimestampField(id)
	if !ok {
		return time.Time{}, false
	}
	if version, _ := VersionOf(id); version == 7 {
		return time.UnixMilli(field).UTC(), true
	}
	ticks := field - gregorianToUnix
	// time.Unix takes nanoseconds of either sign, so a time before 1970 needs no rounding here, and
	// UnixMilli of the answer rounds toward the past.
	return time.Unix(ticks/1e7, ticks%1e7*100).UTC(), true
}
