package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeTree() Tree {
	return Tree{
		"components/buttongroup/buttongroup.go": []byte(`package buttongroup

import (
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Group() { _ = direction.RTL(); _ = theme.TokensOf() }
`),
		"components/buttongroup/buttongroup_test.go": []byte("package buttongroup\n"),
		"components/button/button.go": []byte(`package button

import (
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Button() { _ = spinner.Spinner; _ = theme.TokensOf() }
`),
		"components/button/button_test.go": []byte("package button\n"),
		"components/spinner/spinner.go":    []byte("package spinner\n\nfunc Spinner() {}\n"),
		"components/direction/direction.go": []byte(`package direction

func RTL() bool { return false }
`),
		"components/components.go": []byte("package components\n"),
		"theme/tokens.go":          []byte("package theme\n\nfunc TokensOf() int { return 0 }\n"),
		"theme/tokens_test.go":     []byte("package theme\n"),
		"viewport/width_js.go":     []byte("package viewport\n\nfunc Width() float32 { return 0 }\n"),
	}
}

func testModule(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	return root
}

func runCLI(t *testing.T, args []string, stdin string, tree Tree) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(stdin), &stdout, &stderr, func(context.Context) (Tree, error) {
		return tree, nil
	})
	return code, stdout.String(), stderr.String()
}

func TestAddCopiesDependenciesAndRewritesImports(t *testing.T) {
	root := testModule(t)
	code, stdout, stderr := runCLI(t, []string{"add", "buttongroup"}, "", fakeTree())
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}

	want := []string{
		"pkg/components/buttongroup/buttongroup.go",
		"pkg/components/button/button.go",
		"pkg/components/direction/direction.go",
		"pkg/components/spinner/spinner.go",
		"pkg/theme/tokens.go",
		"pkg/viewport/width_js.go",
	}
	for _, rel := range want {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
		if bytes.Contains(data, []byte("github.com/mingslife/shadcn-mygo")) {
			t.Errorf("%s still imports shadcn-mygo: %s", rel, data)
		}
	}

	got, _ := os.ReadFile(filepath.Join(root, "pkg", "components", "buttongroup", "buttongroup.go"))
	for _, imp := range []string{
		`"example.com/app/pkg/components/direction"`,
		`"example.com/app/pkg/theme"`,
	} {
		if !bytes.Contains(got, []byte(imp)) {
			t.Errorf("buttongroup.go missing rewritten import %s:\n%s", imp, got)
		}
	}

	for _, rel := range []string{
		"pkg/components/buttongroup/buttongroup_test.go",
		"pkg/components/button/button_test.go",
		"pkg/theme/tokens_test.go",
		"pkg/components/components.go",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s should not be copied", rel)
		}
	}
	if !strings.Contains(stdout, "6 file(s) added, 0 skipped") {
		t.Errorf("unexpected summary: %q", stdout)
	}
}

func TestOverwritePromptDefaultsToNo(t *testing.T) {
	root := testModule(t)
	existing := filepath.Join(root, "pkg", "theme", "tokens.go")
	if err := os.MkdirAll(filepath.Dir(existing), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existing, []byte("// custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, []string{"add", "button"}, "\n", fakeTree())
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "pkg/theme/tokens.go already exists. Overwrite? [y/N]") {
		t.Errorf("missing prompt: %q", stdout)
	}
	if !strings.Contains(stdout, "skipped pkg/theme/tokens.go") {
		t.Errorf("missing skip notice: %q", stdout)
	}
	data, _ := os.ReadFile(existing)
	if string(data) != "// custom\n" {
		t.Errorf("default answer overwrote the file: %q", data)
	}

	code, stdout, stderr = runCLI(t, []string{"add", "button"}, strings.Repeat("y\n", 10), fakeTree())
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "overwrote pkg/theme/tokens.go") {
		t.Errorf("missing overwrite notice: %q", stdout)
	}
	data, _ = os.ReadFile(existing)
	if !bytes.Contains(data, []byte("package theme")) {
		t.Errorf("yes did not overwrite the file: %q", data)
	}
}

func TestAddUnknownComponent(t *testing.T) {
	root := testModule(t)
	code, stdout, stderr := runCLI(t, []string{"add", "notacomponent"}, "", fakeTree())
	if code == 0 {
		t.Fatalf("expected failure, stdout %q", stdout)
	}
	if !strings.Contains(stderr, `unknown component "notacomponent"`) {
		t.Errorf("unexpected stderr: %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "pkg")); err == nil {
		t.Error("pkg should not be created for an unknown component")
	}
}

func TestAddSuggestsDashedName(t *testing.T) {
	root := testModule(t)
	code, stdout, stderr := runCLI(t, []string{"add", "button-group"}, "", fakeTree())
	if code == 0 {
		t.Fatalf("expected failure, stdout %q", stdout)
	}
	if !strings.Contains(stderr, `unknown component "button-group"; did you mean "buttongroup"?`) {
		t.Errorf("unexpected stderr: %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "pkg")); err == nil {
		t.Error("pkg should not be created for an unknown component")
	}
}

func TestAddSuggestsTypo(t *testing.T) {
	root := testModule(t)
	code, _, stderr := runCLI(t, []string{"add", "buttongorup"}, "", fakeTree())
	if code == 0 {
		t.Fatalf("expected failure")
	}
	if !strings.Contains(stderr, `did you mean "buttongroup"?`) {
		t.Errorf("unexpected stderr: %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "pkg")); err == nil {
		t.Error("pkg should not be created for an unknown component")
	}
}

func TestParseArchiveFiltersSources(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	files := map[string]string{
		"shadcn-mygo-main/components/button/button.go":      "package button\n",
		"shadcn-mygo-main/components/button/button_test.go": "package button\n",
		"shadcn-mygo-main/theme/tokens.go":                  "package theme\n",
		"shadcn-mygo-main/viewport/width_native.go":         "package viewport\n",
		"shadcn-mygo-main/catalog/main.go":                  "package main\n",
		"shadcn-mygo-main/README.md":                        "# readme\n",
	}
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	tree, err := parseArchive(&buf)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"components/button/button.go": true,
		"theme/tokens.go":             true,
		"viewport/width_native.go":    true,
	}
	if len(tree) != len(want) {
		t.Fatalf("got %d files: %v", len(tree), tree)
	}
	for name := range want {
		if _, ok := tree[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
}
