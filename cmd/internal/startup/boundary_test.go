package startup

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestInternalStartupBoundaries(t *testing.T) {
	t.Parallel()

	files := token.NewFileSet()

	err := filepath.WalkDir("../../../internal", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}

		for _, violation := range startupViolations(file) {
			t.Errorf("%s uses %s outside cmd", path, violation)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func startupViolations(file *ast.File) []string {
	var violations []string

	packages := make(map[string]string)

	for _, imp := range file.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)

		name := filepath.Base(path)
		if imp.Name != nil {
			name = imp.Name.Name
		}

		switch path {
		case "flag", "github.com/alecthomas/kong", "os/signal":
			violations = append(violations, path)
		case "os", "log":
			if name == "." {
				violations = append(violations, "dot import "+path)
			}

			packages[name] = path
		default:
			if strings.HasPrefix(path, "wingmans/chopstick/cmd/") {
				violations = append(violations, path)
			}
		}
	}

	for selector := range ast.Preorder(file) {
		expr, ok := selector.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		ident, ok := expr.X.(*ast.Ident)
		if !ok {
			continue
		}

		symbol := packages[ident.Name] + "." + expr.Sel.Name
		switch symbol {
		case "os.Args", "os.Exit", "os.Getenv", "os.LookupEnv", "os.Setenv", "os.Unsetenv", "os.Clearenv", "os.Environ", "os.ExpandEnv",
			"log.Fatal", "log.Fatalf", "log.Fatalln":
			violations = append(violations, symbol)
		}
	}

	return violations
}

func TestStartupGuardRecognizesAliases(t *testing.T) {
	t.Parallel()

	file, err := parser.ParseFile(token.NewFileSet(), "fixture.go", `package fixture
 import (
  system "os"
  "log"
  "os/signal"
  "github.com/alecthomas/kong"
  "wingmans/chopstick/cmd/internal/startup"
 )
 func run(){system.Getenv("X");system.Exit(1);log.Fatal(system.Args)}
 `, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	got := startupViolations(file)
	for _, want := range []string{
		"os.Getenv", "os.Exit", "os.Args", "log.Fatal", "os/signal",
		"github.com/alecthomas/kong", "wingmans/chopstick/cmd/internal/startup",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("missed %s", want)
		}
	}
}
