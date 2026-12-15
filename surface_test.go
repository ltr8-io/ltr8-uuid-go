package uuids_test

import (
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

// The surface is what the standard library's UUID lacks and nothing more: what is public after
// 1.0.0 cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"ConstraintError", "ConstraintError.Constraint", "ConstraintError.Error",
	"Constraint", "ConstraintVariants", "ConstraintVersions",
	"FromBytes",
	"ParseError", "ParseError.Error", "ParseError.Index", "ParseError.Reason",
	"Parse", "Parser", "Parser.Parse", "Parser.Valid", "ParserOptions", "ParserOptions.Variants",
	"ParserOptions.Versions", "NewParser",
	"Reason", "ReasonDigit", "ReasonLength", "ReasonSeparator",
	"TimeOf", "TimestampField",
	"Valid", "Variant", "VariantIETF", "VariantMicrosoftCompatible", "VariantNCSCompatible",
	"VariantOf", "VariantReservedFuture", "VersionOf",
}

// What the signatures are, which compile or do not.
var (
	_ func(string) (uuid.UUID, error)                 = uuids.Parse
	_ func(string) bool                               = uuids.Valid
	_ func([]byte) (uuid.UUID, error)                 = uuids.FromBytes
	_ func(uuid.UUID) uuids.Variant                   = uuids.VariantOf
	_ func(uuid.UUID) (int, bool)                     = uuids.VersionOf
	_ func(uuid.UUID) (int64, bool)                   = uuids.TimestampField
	_ func(uuid.UUID) (time.Time, bool)               = uuids.TimeOf
	_ func(uuids.ParserOptions) (uuids.Parser, error) = uuids.NewParser
	_ func(uuids.Parser, string) (uuid.UUID, error)   = uuids.Parser.Parse
	_ func(uuids.Parser, string) bool                 = uuids.Parser.Valid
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
			if path == "unsafe" || path == "reflect" && !strings.HasSuffix(name, "_test.go") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(mod), "ltr8.io/unicode-units v1.0.0") != 1 ||
		strings.Count(string(mod), "require") != 1 || strings.Contains(string(mod), "replace") ||
		strings.Contains(string(mod), "// indirect") {
		t.Errorf("go.mod holds a dependency but ltr8-unicode-units 1.0.0:\n%s", mod)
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
	names := []string{reflect.TypeFor[uuids.Reason]().Name(), reflect.TypeFor[uuids.Variant]().Name(),
		reflect.TypeFor[uuids.Constraint]().Name()}
	if !slices.Equal(names, []string{"Reason", "Variant", "Constraint"}) {
		t.Errorf("the names are %v", names)
	}
	errorType := reflect.TypeFor[error]()
	for _, value := range []any{uuids.ParseError{}, uuids.ConstraintError{}, uuids.Parser{}, uuids.ParserOptions{}} {
		if reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T as a value is an error: only its pointer is", value)
		}
	}
	for _, value := range []any{&uuids.ParseError{}, &uuids.ConstraintError{}} {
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
		{reflect.TypeFor[uuids.ParseError](), []field{
			{"Reason", reflect.TypeFor[uuids.Reason]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[uuids.ConstraintError](), []field{
			{"Constraint", reflect.TypeFor[uuids.Constraint]()}}},
		{reflect.TypeFor[uuids.ParserOptions](), []field{
			{"Variants", reflect.TypeFor[[]uuids.Variant]()}, {"Versions", reflect.TypeFor[[]int]()}}},
	} {
		// A ParseError holds one more, unexported: the length its message states, which
		// TestErrorsHoldNoText holds.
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
	// A Parser shows no field but the guard against ==, and its other fields are unexported.
	parser := reflect.TypeFor[uuids.Parser]()
	if guard := parser.Field(0); guard.Name != "_" || guard.Type != reflect.TypeFor[[0]func()]() {
		t.Errorf("the first field of a Parser is %s %v", guard.Name, guard.Type)
	}
	for i := range parser.NumField() {
		if parser.Field(i).IsExported() || parser.Field(i).Anonymous {
			t.Errorf("a Parser's field %s is exported or embedded", parser.Field(i).Name)
		}
	}
	// Parse and Valid are methods of a Parser value, and Error of a pointer.
	if m, ok := reflect.TypeFor[uuids.Parser]().MethodByName("Parse"); !ok || m.Type.NumIn() != 2 {
		t.Error("Parser has no Parse of a value")
	}
	if _, ok := reflect.TypeFor[*uuids.ParseError]().MethodByName("Error"); !ok {
		t.Error("no Error")
	}
	if got := reflect.TypeFor[uuids.ParseError]().NumMethod() + reflect.TypeFor[uuids.ConstraintError]().NumMethod(); got != 0 {
		t.Errorf("a value of an error type has %d methods", got)
	}
}
