package bulma

import (
	_ "embed"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

//go:embed testdata/bulma-1.0.4-classes.txt
var bulmaClasses string

// nonClassTypes are named string types whose constants are HTML attribute
// values rather than class names.
var nonClassTypes = map[string]bool{
	"InputType": true,
	"ItemKind":  true,
	"Kind":      true,
	"Rel":       true,
	"Target":    true,
}

// allowedMissing are classes from Bulma's documented markup that have no
// CSS rule of their own.
var allowedMissing = map[string]bool{
	// .dropdown-trigger is a JavaScript hook used by Bulma's examples. It
	// carries no styles; .dropdown and .dropdown-menu do the layout.
	"dropdown-trigger": true,
}

// knownUnemitted are Bulma classes the library intentionally does not emit.
// TestEveryBulmaClassIsCovered allows exactly these; anything else that
// Bulma defines and the library cannot produce fails the test.
var knownUnemitted = map[string]string{
	// .fa is a shim for Font Awesome inside Bulma's file input. Users bring
	// their own icon markup.
	"fa": "Font Awesome shim, user supplies icon markup",

	// .marginless and .paddingless are legacy aliases of .m-0 and .p-0,
	// which helpers.Spacing already exposes.
	"marginless":  "legacy alias of m-0",
	"paddingless": "legacy alias of p-0",
}

var classPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// TestEmittedClassesExistInBulma scans every class this library can render
// and asserts it is defined by Bulma 1.0.4.
//
// Classes are collected from class string literals, from constants of
// class-valued string types, and from the dynamic size, gap and grid class
// builders. Classes passed by callers through Class fields cannot be
// checked here.
func TestEmittedClassesExistInBulma(t *testing.T) {
	defined := parseFixture(t)
	emitted := scanRepo(t)

	var missing []string
	for class := range emitted {
		if _, ok := defined[class]; !ok && !allowedMissing[class] && !isExternalIconClass(class) {
			missing = append(missing, class)
		}
	}
	sort.Strings(missing)

	t.Logf("checked %d emitted classes against %d Bulma classes", len(emitted), len(defined))

	if len(missing) > 0 {
		t.Errorf("%d classes are not defined by Bulma 1.0.4:\n%s",
			len(missing), strings.Join(missing, "\n"))
	}
}

// isExternalIconClass reports whether class belongs to a third-party icon
// font used by the examples rather than Bulma.
func isExternalIconClass(class string) bool {
	return class == "bx" || strings.HasPrefix(class, "bx-")
}

func parseFixture(t *testing.T) map[string]struct{} {
	t.Helper()
	defined := make(map[string]struct{})
	for line := range strings.SplitSeq(bulmaClasses, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		defined[line] = struct{}{}
	}
	if len(defined) == 0 {
		t.Fatal("class fixture is empty")
	}
	return defined
}

type scan struct {
	classes map[string]struct{}

	// Inputs to columns.formatSizeClass.
	columnSizes  map[string]struct{}
	sizePrefixes map[string]struct{}
	sizeSuffixes map[string]struct{}
	gapSuffixes  map[string]struct{}

	// Inputs to grid.formatCellClass.
	cellPrefixes map[string]struct{}
	cellSuffixes map[string]struct{}

	// Values of columns.Gap.
	gapValues map[string]struct{}
}

func newScan() *scan {
	return &scan{
		classes:      make(map[string]struct{}),
		columnSizes:  make(map[string]struct{}),
		sizePrefixes: make(map[string]struct{}),
		sizeSuffixes: make(map[string]struct{}),
		gapSuffixes:  make(map[string]struct{}),
		cellPrefixes: make(map[string]struct{}),
		cellSuffixes: make(map[string]struct{}),
		gapValues:    make(map[string]struct{}),
	}
}

// scanRepo parses every non-test Go file in the module, including the
// templ-generated ones, and collects the classes those files can emit.
func scanRepo(t *testing.T) map[string]struct{} {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := filepath.Dir(filepath.Dir(wd)) // internal/bulma -> module root

	s := newScan()
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		s.collectFile(t, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	s.expandDynamicClasses()
	if len(s.classes) == 0 {
		t.Fatal("no classes found; scanner is not seeing the module")
	}
	return s.classes
}

func (s *scan) collectFile(t *testing.T, path string) {
	t.Helper()

	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	isColumns := filepath.Base(filepath.Dir(path)) == "columns"

	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GenDecl:
			if n.Tok != token.CONST {
				return true
			}
			for _, spec := range n.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				typeName, ok := vs.Type.(*ast.Ident)
				if !ok || nonClassTypes[typeName.Name] {
					continue
				}
				for _, value := range vs.Values {
					lit, ok := value.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					value, err := strconv.Unquote(lit.Value)
					if err != nil {
						continue
					}
					if isColumns && typeName.Name == "Size" {
						// Column sizes are suffixes; expandDynamicClasses
						// adds the is-/is-offset- prefixes.
						s.columnSizes[value] = struct{}{}
						continue
					}
					if isColumns && typeName.Name == "Gap" {
						// Gap values are suffixes for formatGapClass.
						s.gapValues[value] = struct{}{}
						continue
					}
					s.addClass(value)
				}
			}

		case *ast.CallExpr:
			// Class helpers are package-local functions, so they appear as
			// plain identifiers (formatSizeClass(...)) rather than selector
			// calls. Handle both shapes so a method-style helper cannot slip
			// past the scan.
			var name string
			switch fn := n.Fun.(type) {
			case *ast.Ident:
				name = fn.Name
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			default:
				return true
			}
			switch name {
			case "New":
				for _, arg := range n.Args {
					s.addStringLiteral(arg)
				}
			case "Add":
				if len(n.Args) > 0 {
					s.addStringLiteral(n.Args[0])
				}
			case "formatSizeClass":
				// formatSizeClass(prefix, size, suffix)
				if len(n.Args) == 3 {
					s.addLiteralTo(s.sizePrefixes, n.Args[0])
					s.addLiteralTo(s.sizeSuffixes, n.Args[2])
				}
			case "formatGapClass":
				// formatGapClass(gap, suffix)
				if len(n.Args) == 2 {
					s.addLiteralTo(s.gapSuffixes, n.Args[1])
				}
			case "formatCellClass":
				// formatCellClass(prefix, value, suffix)
				if len(n.Args) == 3 {
					s.addLiteralTo(s.cellPrefixes, n.Args[0])
					s.addLiteralTo(s.cellSuffixes, n.Args[2])
				}
			}

		case *ast.BasicLit:
			// Static class attributes end up as string literals in the
			// generated code, e.g. ` class="navbar-brand"`.
			if n.Kind == token.STRING {
				value, err := strconv.Unquote(n.Value)
				if err == nil {
					s.addStaticClasses(value)
				}
			}
		}
		return true
	})
}

// expandDynamicClasses adds classes assembled by the helpers in columns and
// grid, whose values are not visible as literals at the call sites.
func (s *scan) expandDynamicClasses() {
	for size := range s.columnSizes {
		for prefix := range s.sizePrefixes {
			for suffix := range s.sizeSuffixes {
				// Bulma has no offset variant for the full and narrow widths.
				if prefix == "is-offset" && (size == "full" || size == "narrow") {
					continue
				}
				class := prefix + "-" + size
				if suffix != "" {
					class += "-" + suffix
				}
				s.addClass(class)
			}
		}
	}

	// formatGapClass prefixes each gap value with is-.
	for gap := range s.gapValues {
		for suffix := range s.gapSuffixes {
			class := "is-" + gap
			if suffix != "" {
				class += "-" + suffix
			}
			s.addClass(class)
		}
	}

	// formatCellClass accepts 1..12.
	for value := 1; value <= 12; value++ {
		for prefix := range s.cellPrefixes {
			for suffix := range s.cellSuffixes {
				class := prefix + "-" + strconv.Itoa(value)
				if suffix != "" {
					class += "-" + suffix
				}
				s.addClass(class)
			}
		}
	}
}

func (s *scan) addStringLiteral(e ast.Expr) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		return
	}
	s.addClass(value)
}

func (s *scan) addLiteralTo(set map[string]struct{}, e ast.Expr) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return
	}
	value, err := strconv.Unquote(lit.Value)
	if err == nil {
		set[value] = struct{}{}
	}
}

// addClass records every field in value that looks like a class name.
func (s *scan) addClass(value string) {
	for field := range strings.FieldsSeq(value) {
		if classPattern.MatchString(field) {
			s.classes[field] = struct{}{}
		}
	}
}

// addStaticClasses extracts class attribute values from a string literal.
func (s *scan) addStaticClasses(value string) {
	for _, quote := range []byte{'"', '\''} {
		marker := `class=` + string(quote)
		rest := value
		for {
			i := strings.Index(rest, marker)
			if i < 0 {
				break
			}
			rest = rest[i+len(marker):]
			j := strings.IndexByte(rest, quote)
			if j < 0 {
				break
			}
			s.addClass(rest[:j])
			rest = rest[j+1:]
		}
	}
}

// TestEveryBulmaClassIsCovered asserts that every class Bulma 1.0.4 defines
// is either emitted by this library or listed in knownUnemitted.
//
// TestEmittedClassesExistInBulma checks the other direction (nothing we emit
// is undefined). Together they pin full coverage of Bulma's class surface,
// so a missing component cannot hide behind a passing build.
func TestEveryBulmaClassIsCovered(t *testing.T) {
	defined := parseFixture(t)
	emitted := scanRepo(t)

	var uncovered []string
	for class := range defined {
		if _, ok := emitted[class]; ok {
			continue
		}
		if _, ok := knownUnemitted[class]; ok {
			continue
		}
		uncovered = append(uncovered, class)
	}
	sort.Strings(uncovered)

	t.Logf("checked %d Bulma classes against %d emitted", len(defined), len(emitted))
	if len(uncovered) > 0 {
		t.Errorf("%d Bulma classes are neither emitted nor listed in knownUnemitted:\n%s",
			len(uncovered), strings.Join(uncovered, "\n"))
	}
}
