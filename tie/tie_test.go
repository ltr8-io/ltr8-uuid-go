// Package tie_test is a caller that binds a field's type to one read and one write of a format by
// their signatures alone, as a schema-backed serializer does, with no table of names. It uses the
// public surface and nothing else.
package tie_test

import (
	"reflect"
	"testing"
	"uuid"

	uuids "ltr8.io/uuid"
)

// facets are what a schema says of a field of a UUID, shaped as a serializer's are.
type facets struct {
	variants []uuids.Variant
	versions []int
}

func formatOf(t *testing.T, f facets) *uuids.Format {
	t.Helper()
	format, err := uuids.NewFormat(uuids.Options{Variants: f.variants, Versions: f.versions})
	if err != nil {
		t.Fatal(err)
	}
	return format
}

var (
	errorType = reflect.TypeFor[error]()
	bytesType = reflect.TypeFor[[]byte]()
)

// binding is the read of a whole text, the read of a range and the write of one type.
type binding struct {
	read, readRange, write reflect.Value
}

// bind finds, among the format's methods, the one of each shape for the type: (string) (T, error),
// (string, int, int) (T, error) and ([]byte, T) ([]byte, error). Two of one shape are a fault.
func bind(t *testing.T, format *uuids.Format, typ reflect.Type) binding {
	t.Helper()
	value := reflect.ValueOf(format)
	shapes := map[string]reflect.Type{
		"read": reflect.FuncOf([]reflect.Type{reflect.TypeFor[string]()},
			[]reflect.Type{typ, errorType}, false),
		"range": reflect.FuncOf([]reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[int](),
			reflect.TypeFor[int]()}, []reflect.Type{typ, errorType}, false),
		"write": reflect.FuncOf([]reflect.Type{bytesType, typ}, []reflect.Type{bytesType, errorType}, false),
	}
	found := map[string][]reflect.Value{}
	for i := range value.NumMethod() {
		method := value.Method(i)
		for shape, want := range shapes {
			if method.Type() == want {
				found[shape] = append(found[shape], method)
			}
		}
	}
	for shape := range shapes {
		if len(found[shape]) != 1 {
			t.Fatalf("%v has %d methods of the shape %s", typ, len(found[shape]), shape)
		}
	}
	return binding{found["read"][0], found["range"][0], found["write"][0]}
}

func call(f reflect.Value, args ...any) (any, error) {
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := f.Call(in)
	err, _ := out[1].Interface().(error)
	return out[0].Interface(), err
}

// A field of a UUID and a field of its text bind by shape, read and write, under facets.
func TestAFieldBindsByShape(t *testing.T) {
	const text = "017F22E2-79B0-7CC3-98C4-DC0C0C07398F"
	want := uuid.MustParse(text)
	for _, f := range []facets{{}, {variants: []uuids.Variant{uuids.VariantIETF}}, {versions: []int{7}}} {
		format := formatOf(t, f)
		uuidsOf := bind(t, format, reflect.TypeFor[uuid.UUID]())
		got, err := call(uuidsOf.read, text)
		if err != nil || got != want {
			t.Fatalf("%+v: read %v, %v", f, got, err)
		}
		ranged, err := call(uuidsOf.readRange, "id="+text+";", 3, 39)
		if err != nil || ranged != got {
			t.Fatalf("%+v: read of a range %v, %v", f, ranged, err)
		}
		written, err := call(uuidsOf.write, []byte(nil), got)
		if err != nil || string(written.([]byte)) != want.String() {
			t.Fatalf("%+v: written %q, %v", f, written, err)
		}
		texts := bind(t, format, reflect.TypeFor[string]())
		same, err := call(texts.read, text)
		if err != nil || same != text {
			t.Fatalf("%+v: the text read %q, %v", f, same, err)
		}
		if _, err := call(texts.read, "{"+text+"}"); err == nil {
			t.Fatalf("%+v: the text read takes what the format refuses", f)
		}
		if out, err := call(texts.write, []byte(nil), text); err != nil || string(out.([]byte)) != text {
			t.Fatalf("%+v: the text written %q, %v", f, out, err)
		}
	}
	// A facet that refuses the value refuses it both ways.
	format := formatOf(t, facets{versions: []int{4}})
	uuidsOf := bind(t, format, reflect.TypeFor[uuid.UUID]())
	if _, err := call(uuidsOf.read, text); err == nil {
		t.Fatal("a version 7 is read under versions 4")
	}
	if _, err := call(uuidsOf.write, []byte(nil), want); err == nil {
		t.Fatal("a version 7 is written under versions 4")
	}
}

// key is a caller's own type, of the two halves.
type key struct{ high, low uint64 }

// A caller's own type binds through the value function, closed over when the binding is made, and
// the write by parts.
func TestACallersTypeBindsThroughTheValueFunction(t *testing.T) {
	format := formatOf(t, facets{variants: []uuids.Variant{uuids.VariantIETF}})
	read := func(text string) (key, error) {
		return uuids.ParseValue(format, text, func(most, least uint64) key { return key{most, least} })
	}
	write := func(dst []byte, k key) ([]byte, error) { return format.AppendHalves(dst, k.high, k.low) }
	got, err := read("017F22E2-79B0-7CC3-98C4-DC0C0C07398F")
	if err != nil || got != (key{0x017f22e279b07cc3, 0x98c4dc0c0c07398f}) {
		t.Fatalf("%#v, %v", got, err)
	}
	out, err := write(nil, got)
	if err != nil || string(out) != "017f22e2-79b0-7cc3-98c4-dc0c0c07398f" {
		t.Fatalf("%q, %v", out, err)
	}
	if _, err := write(nil, key{}); err == nil {
		t.Fatal("the Nil UUID, of another variant, is written")
	}
}
