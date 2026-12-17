package doubridge

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

// rootFS adapts os.Root to the compiler's vfs.FS. All OS reads use the
// opened root; the virtual bundled library filesystem is wrapped separately.
type rootFS struct {
	root          *os.Root
	name          string
	caseSensitive bool
}

var _ vfs.FS = (*rootFS)(nil)

func newRootFS(root *os.Root, name, entry string) *rootFS {
	f := &rootFS{root: root, name: name, caseSensitive: runtime.GOOS != "windows" && runtime.GOOS != "darwin"}
	if rel, ok := f.relative(entry); ok {
		swapped := strings.Map(func(r rune) rune {
			if unicode.IsUpper(r) {
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		}, rel)
		if swapped != rel {
			if original, err := root.Stat(rel); err == nil {
				other, err := root.Stat(swapped)
				f.caseSensitive = err != nil || !os.SameFile(original, other)
			}
		}
	}
	return f
}

func (f *rootFS) relative(name string) (string, bool) {
	name = filepath.FromSlash(name)
	if !filepath.IsAbs(name) {
		return "", false
	}
	rel, err := filepath.Rel(f.name, name)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return rel, true
}

func (f *rootFS) absolute(rel string) string {
	return filepath.ToSlash(filepath.Join(f.name, filepath.FromSlash(rel)))
}

func (f *rootFS) CaseSensitivity() tspath.CaseSensitivity {
	if f.caseSensitive {
		return tspath.CaseSensitive
	}
	return tspath.CaseInsensitive
}

func (f *rootFS) Stat(name tspath.RootedPath) vfs.FileInfo {
	rel, ok := f.relative(name.AsString())
	if !ok {
		return nil
	}
	info, err := f.root.Stat(rel)
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
		return nil
	}
	return info
}

func (f *rootFS) FileExists(name tspath.RootedFilePath) bool {
	info := f.Stat(name.AsPath())
	return info != nil && info.Mode().IsRegular()
}

func (f *rootFS) DirectoryExists(name tspath.RootedDirectoryPath) bool {
	info := f.Stat(tspath.RootedPath(name))
	return info != nil && info.IsDir()
}

func (f *rootFS) ReadFile(name tspath.RootedFilePath) (string, bool) {
	rel, ok := f.relative(name.AsString())
	if !ok || !f.FileExists(name) {
		return "", false
	}
	file, err := f.root.Open(rel)
	if err != nil {
		return "", false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	data, err := io.ReadAll(file)
	return string(data), err == nil
}

func (f *rootFS) GetAccessibleEntries(name tspath.RootedDirectoryPath) (result vfs.Entries) {
	rel, ok := f.relative(name.AsString())
	if !ok || !f.DirectoryExists(name) {
		return result
	}
	entries, err := fs.ReadDir(f.root.FS(), filepath.ToSlash(rel))
	if err != nil {
		return result
	}
	for _, entry := range entries {
		path, ok := tspath.TryRootedPathFromNormalized(f.absolute(filepath.Join(rel, entry.Name())))
		if !ok {
			continue
		}
		info := f.Stat(path)
		if info == nil {
			continue
		}
		if info.IsDir() {
			result.Directories = append(result.Directories, entry.Name())
		} else {
			result.Files = append(result.Files, entry.Name())
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			if result.Symlinks == nil {
				result.Symlinks = make(map[string]struct{})
			}
			result.Symlinks[entry.Name()] = struct{}{}
		}
	}
	return result
}

// Realpath resolves relative symlinks using rooted Lstat/Readlink, never
// filepath.EvalSymlinks on an unrestricted OS path. An escape or unresolved
// name is left unchanged; subsequent rooted reads still reject the escape.
func (f *rootFS) Realpath(name tspath.RootedPath) tspath.RootedPath {
	rel, ok := f.relative(name.AsString())
	if !ok {
		return name
	}
	parts := strings.Split(rel, string(filepath.Separator))
	var resolved []string
	links := 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			if len(resolved) == 0 {
				return name
			}
			resolved = resolved[:len(resolved)-1]
			continue
		}
		p := filepath.Join(filepath.Join(resolved...), part)
		info, err := f.root.Lstat(p)
		if err != nil {
			return name
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			links++
			if links > 8 {
				return name
			}
			target, err := f.root.Readlink(p)
			if err != nil || filepath.IsAbs(target) || filepath.VolumeName(target) != "" {
				return name
			}
			parts = append(strings.Split(filepath.FromSlash(target), string(filepath.Separator)), parts...)
			continue
		}
		resolved = append(resolved, part)
	}
	if path, ok := tspath.TryRootedPathFromNormalized(f.absolute(filepath.Join(resolved...))); ok {
		return path
	}
	return name
}

func (*rootFS) WriteFile(tspath.RootedFilePath, string) error {
	return fs.ErrPermission
}
func (*rootFS) AppendFile(tspath.RootedFilePath, string) error {
	return fs.ErrPermission
}
func (*rootFS) Remove(tspath.RootedPath) error {
	return fs.ErrPermission
}
func (*rootFS) Chtimes(tspath.RootedPath, time.Time, time.Time) error {
	return fs.ErrPermission
}
