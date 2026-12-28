// Package safe implements the CLI's local, bounded, non-overwriting file policy.
package safe

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
)

const MaxArtifact = 8 << 20
const MaxReceipt = 1 << 20

func Path(name string) bool {
	if !filepath.IsLocal(name) || name == "." || len(name) > 1024 || strings.ContainsAny(name, ":\x00\r\n") {
		return false
	}
	for _, part := range strings.Split(strings.ReplaceAll(name, "\\", "/"), "/") {
		if part == ".." || part == "" {
			return false
		}
	}
	return true
}
func Read(name string, maximum int) (string, *core.Diagnostic) {
	errRead := core.Error("E3000", "input", core.Span{}, "expected an ordinary readable file under the current directory").Suggest("Use a relative path without parent traversal.")
	if !Path(name) {
		return "", errRead
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return "", errRead
	}
	defer root.Close()
	st, err := root.Stat(name)
	if err != nil || !st.Mode().IsRegular() {
		return "", errRead
	}
	large := core.Error("E3001", "input", core.Span{}, "input exceeds %d bytes", maximum)
	if st.Size() > int64(maximum) {
		return "", large
	}
	f, err := root.Open(name)
	if err != nil {
		return "", errRead
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(st, info) {
		return "", errRead
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(maximum)+1))
	if err != nil {
		return "", errRead
	}
	if len(b) > maximum {
		return "", large
	}
	return string(b), nil
}
func Write(name string, data []byte) *core.Diagnostic {
	fail := core.Error("E3002", "output", core.Span{}, "cannot create output file").Suggest("Choose a new relative path under the current directory. Existing files are protected.")
	if !Path(name) {
		return fail
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return fail
	}
	defer root.Close()
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fail
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err != nil || e != nil {
		return fail
	}
	return nil
}

// Pair reserves both destinations exclusively. On failure only empty or
// partially written outputs created by this invocation are eligible for cleanup.
func Pair(a string, x []byte, b string, y []byte) *core.Diagnostic {
	failed := core.Error("E3002", "output", core.Span{}, "cannot create image and build manifest").Suggest("Choose new relative output names. Existing files are protected.")
	if !Path(a) || !Path(b) {
		return failed
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return failed
	}
	defer root.Close()
	var owned []struct {
		name string
		info os.FileInfo
	}
	ok := false
	defer func() {
		if !ok {
			for _, f := range owned {
				cur, e := root.Lstat(f.name)
				if e == nil && os.SameFile(f.info, cur) {
					root.Remove(f.name)
				}
			}
		}
	}()
	for i, name := range []string{a, b} {
		f, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return failed
		}
		info, e := f.Stat()
		if e != nil {
			f.Close()
			return failed
		}
		owned = append(owned, struct {
			name string
			info os.FileInfo
		}{name, info})
		data := x
		if i == 1 {
			data = y
		}
		_, e = f.Write(data)
		if e == nil {
			e = f.Sync()
		}
		if closeError := f.Close(); e != nil || closeError != nil {
			return failed
		}
	}
	ok = true
	return nil
}
