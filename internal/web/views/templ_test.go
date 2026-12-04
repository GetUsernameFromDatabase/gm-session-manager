package views

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// templ copies top-level Go into _templ.go, so it lives in <name>_view.go instead.
var goDecl = regexp.MustCompile(`^(type|const|var|func)\b`)

func TestTemplHasNoGoDecls(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.templ")
	if err != nil || len(files) == 0 {
		t.Fatalf("no .templ files: %v", err)
	}
	// The 5e package's templates follow the same rule.
	files5e, err := filepath.Glob("sheet5e/*.templ")
	if err != nil || len(files5e) == 0 {
		t.Fatalf("no sheet5e .templ files: %v", err)
	}
	files = append(files, files5e...)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if goDecl.MatchString(line) {
				t.Errorf(
					"%s:%d: Go declaration belongs in %s_view.go: %s",
					f,
					i+1,
					strings.TrimSuffix(f, ".templ"),
					line,
				)
			}
		}
	}
}
