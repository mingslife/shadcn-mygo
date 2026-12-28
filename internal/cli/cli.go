// Package cli implements the shadcn-mygo command line tool, which copies
// components from the shadcn-mygo repository into a project's pkg/ directory
// with imports rewritten to the project's module path.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Run executes the command line with args, reading answers from stdin and
// writing output to stdout and errors to stderr. It returns the process exit
// code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return run(args, stdin, stdout, stderr, fetchMain)
}

type fetchFunc func(context.Context) (Tree, error)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, fetch fetchFunc) int {
	if len(args) == 0 {
		usage(stderr)
		return 1
	}
	switch args[0] {
	case "add":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "shadcn-mygo: missing component name")
			usage(stderr)
			return 1
		}
		if err := add(context.Background(), args[1:], stdin, stdout, fetch); err != nil {
			fmt.Fprintln(stderr, "shadcn-mygo:", err)
			return 1
		}
		return 0
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "shadcn-mygo: unknown command %q\n\n", args[0])
		usage(stderr)
		return 1
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `Add shadcn-mygo components directly to your project under pkg/.

Usage:
  shadcn-mygo add <component>...

Examples:
  shadcn-mygo add buttongroup
  shadcn-mygo add button badge

Components and their dependencies are copied from the main branch of
github.com/mingslife/shadcn-mygo, with imports rewritten to your module path.
The theme and viewport packages are always included.
`)
}

// declaredDeps mirrors the registry dependencies of shadcn/ui components that
// are not apparent from imports, such as button-group's reliance on button.
var declaredDeps = map[string][]string{
	"buttongroup": {"button"},
}

func add(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, fetch fetchFunc) error {
	tree, err := fetch(ctx)
	if err != nil {
		return err
	}

	var requested []string
	seen := map[string]bool{}
	for _, arg := range args {
		name := strings.ToLower(strings.TrimSpace(arg))
		if seen[name] {
			continue
		}
		seen[name] = true
		requested = append(requested, name)
	}

	available := tree.components()
	known := make(map[string]bool, len(available))
	for _, name := range available {
		known[name] = true
	}
	for _, name := range requested {
		if known[name] {
			continue
		}
		if suggest := suggestComponent(name, available); suggest != "" {
			return fmt.Errorf("unknown component %q; did you mean %q?", name, suggest)
		}
		return fmt.Errorf("unknown component %q; available components: %s", name, strings.Join(available, ", "))
	}

	roots := []string{"theme", "viewport"}
	for _, name := range requested {
		roots = append(roots, "components/"+name)
		for _, dep := range declaredDeps[name] {
			roots = append(roots, "components/"+dep)
		}
	}
	pkgs, err := resolvePackages(tree, roots)
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, module, err := findModule(cwd)
	if err != nil {
		return err
	}

	reader := bufio.NewReader(stdin)
	added, skipped := 0, 0
	for _, pkg := range pkgs {
		for _, file := range tree.filesIn(pkg) {
			relOut := path.Join("pkg", pkg, file.name)
			dest := filepath.Join(root, filepath.FromSlash(relOut))
			data := rewriteImports(file.src, module)

			overwrite := false
			if _, statErr := os.Stat(dest); statErr == nil {
				ok, err := confirmOverwrite(reader, stdout, relOut)
				if err != nil {
					return err
				}
				if !ok {
					skipped++
					fmt.Fprintf(stdout, "skipped %s\n", relOut)
					continue
				}
				overwrite = true
			} else if !errors.Is(statErr, os.ErrNotExist) {
				return statErr
			}

			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(dest, data, 0o644); err != nil {
				return err
			}
			added++
			if overwrite {
				fmt.Fprintf(stdout, "overwrote %s\n", relOut)
			} else {
				fmt.Fprintf(stdout, "added %s\n", relOut)
			}
		}
	}
	fmt.Fprintf(stdout, "%d file(s) added, %d skipped\n", added, skipped)
	return nil
}

// normalizeComponent drops separators so a dashed spelling, such as
// "button-group", compares equal to a package name like "buttongroup".
func normalizeComponent(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.NewReplacer("-", "", "_", "", " ", "").Replace(name)
}

// suggestComponent returns the component name input most likely meant, or ""
// when none is close enough. It only suggests: the user retypes the name.
func suggestComponent(input string, available []string) string {
	want := normalizeComponent(input)
	if want == "" {
		return ""
	}
	// A different spelling of a real name, such as button-group for buttongroup.
	for _, name := range available {
		if normalizeComponent(name) == want {
			return name
		}
	}
	const maxDistance = 2
	best, bestDist := "", maxDistance+1
	for _, name := range available {
		d := editDistance(want, normalizeComponent(name))
		if d < bestDist || d == bestDist && name < best {
			best, bestDist = name, d
		}
	}
	if bestDist <= maxDistance {
		return best
	}
	return ""
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// resolvePackages walks the imports of the root packages and returns every
// package they need, sorted. Roots include theme and viewport, so they are
// always copied.
func resolvePackages(tree Tree, roots []string) ([]string, error) {
	added := map[string]bool{}
	var queue []string
	add := func(pkg string) error {
		if added[pkg] {
			return nil
		}
		if len(tree.filesIn(pkg)) == 0 {
			return fmt.Errorf("package %s not found in shadcn-mygo main branch", pkg)
		}
		added[pkg] = true
		queue = append(queue, pkg)
		return nil
	}
	for _, pkg := range roots {
		if err := add(pkg); err != nil {
			return nil, err
		}
	}
	for i := 0; i < len(queue); i++ {
		pkg := queue[i]
		for _, file := range tree.filesIn(pkg) {
			imports, err := parseImports(file.src)
			if err != nil {
				return nil, fmt.Errorf("parse %s/%s: %w", pkg, file.name, err)
			}
			for _, imp := range imports {
				rel, ok := strings.CutPrefix(imp, modulePath+"/")
				if !ok {
					continue
				}
				if err := add(rel); err != nil {
					return nil, fmt.Errorf("%s/%s imports %s: %w", pkg, file.name, imp, err)
				}
			}
		}
	}
	sort.Strings(queue)
	return queue, nil
}

func parseImports(src []byte) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "", src, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	imports := make([]string, 0, len(f.Imports))
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		imports = append(imports, p)
	}
	return imports, nil
}

var importPathRe = regexp.MustCompile(`"` + regexp.QuoteMeta(modulePath) + `/[^"]+"`)

// rewriteImports points the library's own imports at the project's pkg/
// directory.
func rewriteImports(src []byte, module string) []byte {
	prefix := `"` + modulePath + `/`
	return importPathRe.ReplaceAllFunc(src, func(m []byte) []byte {
		rest := strings.TrimSuffix(strings.TrimPrefix(string(m), prefix), `"`)
		return []byte(`"` + module + `/pkg/` + rest + `"`)
	})
}

// findModule locates the nearest go.mod above dir and returns its directory and
// module path.
func findModule(dir string) (root, module string, err error) {
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			mod, err := parseModulePath(data)
			if err != nil {
				return "", "", fmt.Errorf("%s: %w", filepath.Join(dir, "go.mod"), err)
			}
			return dir, mod, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", "", errors.New("go.mod not found; run shadcn-mygo inside a Go module")
}

func parseModulePath(data []byte) (string, error) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`), nil
		}
	}
	return "", errors.New("no module directive")
}

// confirmOverwrite asks whether to replace an existing file. The default is
// no: only y or yes overwrites.
func confirmOverwrite(r *bufio.Reader, w io.Writer, name string) (bool, error) {
	fmt.Fprintf(w, "%s already exists. Overwrite? [y/N] ", name)
	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	if errors.Is(err, io.EOF) {
		fmt.Fprintln(w)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
