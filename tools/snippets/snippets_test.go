package snippets

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// codeBlock matches fenced Go code in the documentation sources.
var codeBlock = regexp.MustCompile("(?s)```go[ \t]*\r?\n(.*?)```")

// TestDocumentationSnippets checks every Go snippet in content.
//
// Complete programs (blocks that begin with a package clause) are written to a
// temporary module and type-checked with go vet against the core checkout in
// ZEROHTTP_CORE. Fragments are parsed in a synthetic file, as declarations and
// as statements, so syntax drift and unbalanced blocks fail the build. A
// fragment that is a value expression is also parsed with a var declaration.
func TestDocumentationSnippets(t *testing.T) {
	content := filepath.Join("..", "..", "content")
	programDir := t.TempDir()

	var programs int
	var fragments int

	err := filepath.WalkDir(content, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)

		for i, match := range codeBlock.FindAllStringSubmatchIndex(text, -1) {
			src := strings.TrimSpace(text[match[2]:match[3]])
			if src == "" {
				continue
			}
			line := 1 + strings.Count(text[:match[0]], "\n")

			if strings.HasPrefix(src, "package ") {
				programs++
				name := "snippet_" + strings.NewReplacer("/", "_", ".", "_", " ", "_").Replace(path) + "_" + strconv.Itoa(i)
				dir := filepath.Join(programDir, name)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src+"\n"), 0o644); err != nil {
					return err
				}
				continue
			}

			fragments++
			if err := parseFragment(src); err != nil {
				t.Errorf("%s:%d: Go snippet does not parse: %v", path, line, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}
	if fragments == 0 && programs == 0 {
		t.Fatal("no Go snippets found under content")
	}

	if programs == 0 {
		return
	}

	core := os.Getenv("ZEROHTTP_CORE")
	if core == "" {
		t.Fatalf("ZEROHTTP_CORE must point at the zerohttp checkout to type-check %d program snippets", programs)
	}
	core, err = filepath.Abs(core)
	if err != nil {
		t.Fatalf("resolve ZEROHTTP_CORE: %v", err)
	}

	mod := "module docsnippets\n\ngo 1.27.0\n\n" +
		"require go.zerohttp.dev/zerohttp/v2 v2.0.0\n\n" +
		"replace go.zerohttp.dev/zerohttp/v2 => " + core + "\n"
	if err := os.WriteFile(filepath.Join(programDir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatalf("write snippet module: %v", err)
	}

	for _, args := range [][]string{{"mod", "tidy"}, {"vet", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = programDir
		cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %s for %d program snippets: %v\n%s", strings.Join(args, " "), programs, err, out)
		}
	}
}

// parseFragment accepts a snippet that is valid Go either as a sequence of
// declarations, as statements in a function body, or as a value expression.
func parseFragment(src string) error {
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "snippet.go", "package snippet\n\n"+src+"\n", 0); err == nil {
		return nil
	}

	imports, body := splitLeadingImports(src)
	wrapped := "package snippet\n\n" + imports + "\n\nfunc snippet() {\n" + body + "\n}\n"
	if _, err := parser.ParseFile(fset, "snippet.go", wrapped, 0); err == nil {
		return nil
	}

	if _, err := parser.ParseFile(fset, "snippet.go", "package snippet\n\nvar _ = "+src+"\n", 0); err == nil {
		return nil
	}

	_, err := parser.ParseFile(fset, "snippet.go", wrapped, 0)
	return err
}

// splitLeadingImports separates import declarations from the rest of a
// fragment so statements can be wrapped in a function body.
func splitLeadingImports(src string) (imports, body string) {
	lines := strings.Split(src, "\n")
	var imp []string
	i := 0
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "//") {
			i++
			continue
		}
		if line == "import (" {
			imp = append(imp, lines[i])
			i++
			for i < len(lines) {
				imp = append(imp, lines[i])
				if strings.TrimSpace(lines[i]) == ")" {
					i++
					break
				}
				i++
			}
			continue
		}
		if strings.HasPrefix(line, "import ") {
			imp = append(imp, lines[i])
			i++
			continue
		}
		break
	}
	return strings.Join(imp, "\n"), strings.Join(lines[i:], "\n")
}
