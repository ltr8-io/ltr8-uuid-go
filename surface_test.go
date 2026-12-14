package uuids_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	uuids "github.com/ltr8-io/ltr8-uuid-go"
)

// The surface is what the standard library's UUID lacks and nothing more: what is public after
// 1.0.0 cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"ConstraintError", "ConstraintError.Constraint", "ConstraintError.Error", "ConstraintError.UUID",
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

// A library's runtime dependencies are of the ltr8 family alone, and this one has none, so no
// source imports anything but the standard library, and go.mod requires nothing.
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
			if strings.Contains(first, ".") && path != "github.com/ltr8-io/ltr8-uuid-go" {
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
	if strings.Contains(string(mod), "require") || strings.Contains(string(mod), "replace") {
		t.Errorf("go.mod holds a dependency:\n%s", mod)
	}
	if _, err := os.Stat("go.sum"); err == nil {
		t.Error("there is a go.sum")
	}
}
