package cli

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"
)

const (
	// modulePath is the import path prefix the copied sources use.
	modulePath = "github.com/mingslife/shadcn-mygo"
	// mainArchiveURL downloads the main branch tree as a tarball in one request.
	mainArchiveURL = "https://codeload.github.com/mingslife/shadcn-mygo/tar.gz/refs/heads/main"
)

// Tree holds the shadcn-mygo sources from the main branch, keyed by
// slash-separated path relative to the repository root. Only non-test Go files
// under components/, theme/ and viewport/ are kept.
type Tree map[string][]byte

type sourceFile struct {
	name string
	src  []byte
}

// fetchMain downloads the main branch tarball.
func fetchMain(ctx context.Context) (Tree, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mainArchiveURL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", mainArchiveURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", mainArchiveURL, resp.Status)
	}
	tree, err := parseArchive(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", mainArchiveURL, err)
	}
	return tree, nil
}

// parseArchive reads a GitHub tarball whose entries sit under one top-level
// directory.
func parseArchive(r io.Reader) (Tree, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tree := Tree{}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := path.Clean(hdr.Name)
		if i := strings.IndexByte(name, '/'); i >= 0 {
			name = name[i+1:]
		} else {
			continue
		}
		if !isSourceFile(name) {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		tree[name] = data
	}
	if len(tree) == 0 {
		return nil, fmt.Errorf("no Go sources found in archive")
	}
	return tree, nil
}

func isSourceFile(name string) bool {
	if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
		return false
	}
	return strings.HasPrefix(name, "components/") ||
		strings.HasPrefix(name, "theme/") ||
		strings.HasPrefix(name, "viewport/")
}

// filesIn returns the package's files sorted by name; dir is a slash-separated
// path such as "components/button".
func (t Tree) filesIn(dir string) []sourceFile {
	prefix := dir + "/"
	var files []sourceFile
	for name, src := range t {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		base := name[len(prefix):]
		if strings.Contains(base, "/") || strings.HasSuffix(base, "_test.go") {
			continue
		}
		files = append(files, sourceFile{name: base, src: src})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files
}

// components returns the component names available under components/.
func (t Tree) components() []string {
	seen := map[string]bool{}
	for name := range t {
		rest, ok := strings.CutPrefix(name, "components/")
		if !ok {
			continue
		}
		dir, base, ok := strings.Cut(rest, "/")
		if !ok || dir == "internal" || strings.Contains(base, "/") {
			continue
		}
		seen[dir] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
