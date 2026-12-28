package uiapi

import (
	"io"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"

	"github.com/erikwang2013/apidoc-go/parse/protocol"
)

// definitionResolver is the production Resolver for @definition files: it only
// reads regular files inside DefinitionRoot and applies the parser's limits.
type definitionResolver struct {
	root    string
	failure string
}

func newDefinitionResolver(root string) *definitionResolver {
	return &definitionResolver{root: root}
}

func (r *definitionResolver) Failure() string { return r.failure }

func (r *definitionResolver) Read(path string) (string, string, bool) {
	r.failure = ""
	if path == "" || strings.ContainsRune(path, '\x00') || filepath.IsAbs(path) {
		return "", "", false
	}
	slashed := strings.ReplaceAll(path, "\\", "/")
	if len(slashed) >= 2 && slashed[1] == ':' {
		return "", "", false
	}
	for _, segment := range strings.Split(slashed, "/") {
		if segment == ".." {
			return "", "", false
		}
	}
	key := pathpkg.Clean(slashed)
	root := r.root
	if root == "" {
		var err error
		if root, err = os.Getwd(); err != nil {
			r.failure = "definition root unavailable"
			return "", "", false
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		r.failure = "definition root unavailable"
		return "", "", false
	}
	// os.Root resolves symlinks with openat, so a link swapped after checking
	// cannot escape DefinitionRoot between validation and open.
	rootFS, err := os.OpenRoot(root)
	if err != nil {
		r.failure = "definition root unavailable"
		return "", "", false
	}
	defer rootFS.Close()
	file, err := rootFS.Open(filepath.FromSlash(key))
	if err != nil {
		return "", "", false // missing or outside root: parser reports not-found
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		r.failure = "unable to stat file"
		return "", "", false
	}
	if !info.Mode().IsRegular() {
		return "", "", false
	}
	limits := protocol.DefaultLimits()
	if info.Size() > int64(limits.MaxFileBytes) {
		r.failure = "file exceeds max_file_bytes"
		return "", "", false
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limits.MaxFileBytes)+1))
	if err != nil {
		r.failure = "unable to read file"
		return "", "", false
	}
	if len(data) > limits.MaxFileBytes {
		r.failure = "file exceeds max_file_bytes"
		return "", "", false
	}
	lines := strings.Count(string(data), "\n")
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	if lines > limits.MaxLines {
		r.failure = "file exceeds max_lines"
		return "", "", false
	}
	// The key is the requested root-relative path, not the canonical one: the
	// parser resolves nested imports relative to it.
	return key, string(data), true
}
