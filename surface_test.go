package uuids_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	uuids "ltr8.io/uuid"
)

// The surface is what the standard library's UUID lacks and nothing more: what is public after a
// release cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"ConstraintError", "ConstraintError.Constraint", "ConstraintError.Error",
	"Constraint", "ConstraintVariants", "ConstraintVersions",
	"Form", "FormBraced", "FormCompact", "FormHyphenated",
	"Format", "Format.Append", "Format.AppendHalves", "Format.AppendString", "Format.Form",
	"Format.Parse", "Format.ParseBytes", "Format.ParseRange",
	"Format.ParseString", "Format.ParseStringBytes", "Format.ParseStringRange",
	"Format.TryParse", "Format.TryParseBytes", "Format.TryParseRange",
	"Format.TryParseString", "Format.TryParseStringBytes", "Format.TryParseStringRange",
	"Format.Valid", "Format.ValidBytes", "Format.ValidRange", "Format.Variants", "Format.Versions",
	"Format.Writable", "Format.WritableHalves", "Format.WritableString",
	"FromBytes", "NewFormat", "Options", "Options.Form", "Options.ReadRefusal", "Options.Variants",
	"Options.Versions", "Options.WriteRefusal",
	"ParseValue", "ParseValueBytes", "ParseValueRange", "ParserError",
	"ReadRefusal", "ReadRefusal.Constraint", "ReadRefusal.Syntax",
	"Reason", "ReasonDigit", "ReasonLength", "ReasonSeparator", "Standard", "StandardBraced",
	"StandardCompact",
	"SyntaxError", "SyntaxError.Error", "SyntaxError.Index", "SyntaxError.Reason",
	"TimeOf", "TimestampField", "TryParseValue", "TryParseValueBytes", "TryParseValueRange",
	"Variant", "VariantIETF", "VariantMicrosoftCompatible", "VariantNCSCompatible",
	"VariantOf", "VariantReservedFuture", "VersionOf",
	"WriteRefusal", "WriteRefusal.Constraint", "WriteRefusal.Syntax",
}

// What the signatures are, which compile or do not.
var (
	_ func([]byte) (uuid.UUID, error)                             = uuids.FromBytes
	_ func(uuid.UUID) uuids.Variant                               = uuids.VariantOf
	_ func(uuid.UUID) (int, bool)                                 = uuids.VersionOf
	_ func(uuid.UUID) (int64, bool)                               = uuids.TimestampField
	_ func(uuid.UUID) (time.Time, bool)                           = uuids.TimeOf
	_ func(uuids.Options) (*uuids.Format, error)                  = uuids.NewFormat
	_ *uuids.Format                                               = uuids.Standard
	_ *uuids.Format                                               = uuids.StandardCompact
	_ *uuids.Format                                               = uuids.StandardBraced
	_ func(*uuids.Format) uuids.Form                              = (*uuids.Format).Form
	_ func(*uuids.Format) ([]uuids.Variant, bool)                 = (*uuids.Format).Variants
	_ func(*uuids.Format) ([]int, bool)                           = (*uuids.Format).Versions
	_ func(*uuids.Format, string) (uuid.UUID, error)              = (*uuids.Format).Parse
	_ func(*uuids.Format, string, int, int) (uuid.UUID, error)    = (*uuids.Format).ParseRange
	_ func(*uuids.Format, []byte, int, int) (uuid.UUID, error)    = (*uuids.Format).ParseBytes
	_ func(*uuids.Format, string) (uuid.UUID, bool)               = (*uuids.Format).TryParse
	_ func(*uuids.Format, string, int, int) (uuid.UUID, bool)     = (*uuids.Format).TryParseRange
	_ func(*uuids.Format, []byte, int, int) (uuid.UUID, bool)     = (*uuids.Format).TryParseBytes
	_ func(*uuids.Format, string) (string, error)                 = (*uuids.Format).ParseString
	_ func(*uuids.Format, string, int, int) (string, error)       = (*uuids.Format).ParseStringRange
	_ func(*uuids.Format, []byte, int, int) (string, error)       = (*uuids.Format).ParseStringBytes
	_ func(*uuids.Format, string) (string, bool)                  = (*uuids.Format).TryParseString
	_ func(*uuids.Format, string, int, int) (string, bool)        = (*uuids.Format).TryParseStringRange
	_ func(*uuids.Format, []byte, int, int) (string, bool)        = (*uuids.Format).TryParseStringBytes
	_ func(*uuids.Format, string) bool                            = (*uuids.Format).Valid
	_ func(*uuids.Format, string, int, int) bool                  = (*uuids.Format).ValidRange
	_ func(*uuids.Format, []byte, int, int) bool                  = (*uuids.Format).ValidBytes
	_ func(*uuids.Format, []byte, uuid.UUID) ([]byte, error)      = (*uuids.Format).Append
	_ func(*uuids.Format, []byte, uint64, uint64) ([]byte, error) = (*uuids.Format).AppendHalves
	_ func(*uuids.Format, []byte, string) ([]byte, error)         = (*uuids.Format).AppendString
	_ func(*uuids.Format, uuid.UUID) bool                         = (*uuids.Format).Writable
	_ func(*uuids.Format, uint64, uint64) bool                    = (*uuids.Format).WritableHalves
	_ func(*uuids.Format, string) bool                            = (*uuids.Format).WritableString

	_ func(*uuids.Format, string, func(uint64, uint64) int) (int, error)           = uuids.ParseValue[int]
	_ func(*uuids.Format, string, int, int, func(uint64, uint64) int) (int, error) = uuids.ParseValueRange[int]
	_ func(*uuids.Format, []byte, int, int, func(uint64, uint64) int) (int, error) = uuids.ParseValueBytes[int]
	_ func(*uuids.Format, string, func(uint64, uint64) int) (int, bool)            = uuids.TryParseValue[int]
	_ func(*uuids.Format, string, int, int, func(uint64, uint64) int) (int, bool)  = uuids.TryParseValueRange[int]
	_ func(*uuids.Format, []byte, int, int, func(uint64, uint64) int) (int, bool)  = uuids.TryParseValueBytes[int]

	_ func(uuids.ReadRefusal, string, int, int, *uuids.Format, uuids.Reason, int) error                    = uuids.ReadRefusal.Syntax
	_ func(uuids.ReadRefusal, string, int, int, *uuids.Format, uuids.Constraint, uuids.Variant, int) error = uuids.ReadRefusal.Constraint
	_ func(uuids.WriteRefusal, string, *uuids.Format, uuids.Reason, int) error                             = uuids.WriteRefusal.Syntax
	_ func(uuids.WriteRefusal, string, *uuids.Format, uuids.Constraint, uuids.Variant, int) error          = uuids.WriteRefusal.Constraint
)

func sources(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return fset, files
}

// exported lists the exported names of the package, with the exported methods and fields of its
// types, and says which of them lack a doc comment.
func exported(t *testing.T) (names, undocumented []string) {
	t.Helper()
	_, files := sources(t)
	add := func(name string, documented bool) {
		names = append(names, name)
		if !documented {
			undocumented = append(undocumented, name)
		}
	}
	for _, file := range files {
		if file.Name.Name != "uuids" {
			t.Errorf("the package is %s", file.Name.Name)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					typ := d.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					recv := typ.(*ast.Ident).Name
					if !ast.IsExported(recv) {
						continue
					}
					name = recv + "." + name
				}
				add(name, d.Doc != nil)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(s.Name.Name, d.Doc != nil || s.Doc != nil)
						if it, ok := s.Type.(*ast.InterfaceType); ok {
							for _, method := range it.Methods.List {
								for _, mn := range method.Names {
									if mn.IsExported() {
										add(s.Name.Name+"."+mn.Name, method.Doc != nil)
									}
								}
							}
						}
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, fn := range field.Names {
									if fn.IsExported() {
										add(s.Name.Name+"."+fn.Name, field.Doc != nil || field.Comment != nil)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name, d.Doc != nil && !d.Lparen.IsValid() || s.Doc != nil)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names, undocumented
}

func TestThePublicSurface(t *testing.T) {
	names, undocumented := exported(t)
	want := slices.Sorted(slices.Values(wantSurface))
	if !slices.Equal(names, want) {
		t.Errorf("the exported names:\n got %v\nwant %v", names, want)
	}
	if len(undocumented) != 0 {
		t.Errorf("no doc comment: %v", undocumented)
	}
}

// A library's runtime dependencies are of the ltr8 family alone, and this one has one:
// ltr8-unicode-units, which a message's count of code points comes from. So no source imports
// anything but the standard library and that, and go.mod requires that alone.
func TestNoDependency(t *testing.T) {
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range matches {
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && path != "ltr8.io/uuid" && path != "ltr8.io/unicode-units" {
				t.Errorf("%s imports %s", name, path)
			}
			// The guard test alone looks at memory: it holds a refusal to the very string, and a
			// read to the bytes it may read.
			guard := name == "guard_test.go"
			if (path == "unsafe" || path == "syscall") && !guard ||
				path == "reflect" && !strings.HasSuffix(name, "_test.go") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(mod), "ltr8.io/unicode-units v1.0.1") != 1 ||
		strings.Count(string(mod), "require") != 1 || strings.Contains(string(mod), "replace") ||
		strings.Contains(string(mod), "// indirect") {
		t.Errorf("go.mod holds a dependency but ltr8-unicode-units 1.0.1:\n%s", mod)
	}
}

// The surface is held by kind as well as by name: a type that is its own and not an alias, an error
// that is a pointer's, and the fields of each struct, none embedded.
func TestTheKindOfEachName(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeFor[uuids.Reason](), reflect.TypeFor[uuids.Variant](), reflect.TypeFor[uuids.Constraint](),
	} {
		if typ.Kind() != reflect.String || typ.PkgPath() != "ltr8.io/uuid" || typ.Name() == "string" {
			t.Errorf("%v is %v, named %q of %q", typ, typ.Kind(), typ.Name(), typ.PkgPath())
		}
	}
	// A Form is a number of its own, as ltr8-jsonpointer's is, whose zero is RFC 9562's text.
	if typ := reflect.TypeFor[uuids.Form](); typ.Kind() != reflect.Uint8 || typ.PkgPath() != "ltr8.io/uuid" ||
		typ.Name() != "Form" {
		t.Errorf("%v is %v, named %q of %q", typ, typ.Kind(), typ.Name(), typ.PkgPath())
	}
	if got := []uuids.Form{uuids.FormHyphenated, uuids.FormCompact, uuids.FormBraced}; !slices.Equal(got,
		[]uuids.Form{0, 1, 2}) {
		t.Errorf("the forms are %v", got)
	}
	names := []string{reflect.TypeFor[uuids.Reason]().Name(), reflect.TypeFor[uuids.Variant]().Name(),
		reflect.TypeFor[uuids.Constraint]().Name()}
	if !slices.Equal(names, []string{"Reason", "Variant", "Constraint"}) {
		t.Errorf("the names are %v", names)
	}
	errorType := reflect.TypeFor[error]()
	for _, value := range []any{uuids.SyntaxError{}, uuids.ConstraintError{}, uuids.Format{}, uuids.Options{}} {
		if reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T as a value is an error: only its pointer is", value)
		}
	}
	for _, value := range []any{&uuids.SyntaxError{}, &uuids.ConstraintError{}} {
		if !reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T is no error", value)
		}
	}
	type field struct {
		name string
		typ  reflect.Type
	}
	for _, tc := range []struct {
		typ    reflect.Type
		fields []field
	}{
		{reflect.TypeFor[uuids.SyntaxError](), []field{
			{"Reason", reflect.TypeFor[uuids.Reason]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[uuids.ConstraintError](), []field{
			{"Constraint", reflect.TypeFor[uuids.Constraint]()}}},
		{reflect.TypeFor[uuids.Options](), []field{
			{"Form", reflect.TypeFor[uuids.Form]()},
			{"Variants", reflect.TypeFor[[]uuids.Variant]()}, {"Versions", reflect.TypeFor[[]int]()},
			{"ReadRefusal", reflect.TypeFor[uuids.ReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[uuids.WriteRefusal]()}}},
	} {
		// A SyntaxError holds more, unexported: the length its message states, whether it was
		// counted, the form and whether a brace is refused, which TestErrorsHoldNoText holds.
		exported := 0
		for i := range tc.typ.NumField() {
			if tc.typ.Field(i).IsExported() {
				exported++
			}
		}
		if exported != len(tc.fields) {
			t.Errorf("%v has %d exported fields, want %d", tc.typ, exported, len(tc.fields))
			continue
		}
		for i, want := range tc.fields {
			got := tc.typ.Field(i)
			if got.Name != want.name || got.Type != want.typ || got.Anonymous || !got.IsExported() {
				t.Errorf("%v field %d is %s %v, embedded %v", tc.typ, i, got.Name, got.Type, got.Anonymous)
			}
		}
	}
	// A Format shows no field but the guard against ==, and its other fields are unexported. Its
	// methods are a pointer's, and a value of it has none.
	format := reflect.TypeFor[uuids.Format]()
	if guard := format.Field(0); guard.Name != "_" || guard.Type != reflect.TypeFor[[0]func()]() {
		t.Errorf("the first field of a Format is %s %v", guard.Name, guard.Type)
	}
	for i := range format.NumField() {
		if format.Field(i).IsExported() || format.Field(i).Anonymous {
			t.Errorf("a Format's field %s is exported or embedded", format.Field(i).Name)
		}
	}
	if n := format.NumMethod(); n != 0 {
		t.Errorf("a Format value has %d methods", n)
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[uuids.ReadRefusal](), reflect.TypeFor[uuids.WriteRefusal]()} {
		if typ.Kind() != reflect.Interface || typ.NumMethod() != 2 {
			t.Errorf("%v is a %v of %d methods", typ, typ.Kind(), typ.NumMethod())
		}
	}
	if _, ok := reflect.TypeFor[*uuids.SyntaxError]().MethodByName("Error"); !ok {
		t.Error("no Error")
	}
	if got := reflect.TypeFor[uuids.SyntaxError]().NumMethod() + reflect.TypeFor[uuids.ConstraintError]().NumMethod(); got != 0 {
		t.Errorf("a value of an error type has %d methods", got)
	}
}

// A ParserError is a *SyntaxError or a *ConstraintError, and errors.As finds either by it, of a
// read and of a write.
func TestParserError(t *testing.T) {
	for _, text := range []string{"x", "00000000-0000-0000-0000-00000000000"} {
		_, err := uuids.Standard.Parse(text)
		if pe, ok := errors.AsType[uuids.ParserError](err); !ok || pe == nil {
			t.Errorf("Parse(%q): %v is no ParserError", text, err)
		}
		_, err = uuids.Standard.AppendString(nil, text)
		if _, ok := errors.AsType[*uuids.SyntaxError](err); !ok {
			t.Errorf("AppendString(%q): %v is no *SyntaxError", text, err)
		}
	}
	format, err := uuids.NewFormat(uuids.Options{Versions: []int{4}})
	if err != nil {
		t.Fatal(err)
	}
	const one = "00000000-0000-1000-8000-000000000000"
	_, readErr := format.Parse(one)
	_, writeErr := format.Append(nil, uuid.MustParse(one))
	for _, err := range []error{readErr, writeErr} {
		var pe uuids.ParserError
		if !errors.As(err, &pe) {
			t.Fatalf("%v is no ParserError", err)
		}
		if _, ok := pe.(*uuids.ConstraintError); !ok {
			t.Errorf("a %T", pe)
		}
	}
}
