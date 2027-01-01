// Command ansipath renders colorized $PATH diagnostics, manages embedded color
// palettes, installs POSIX shell helpers, and cleans shell initialization files.
package main

import (
	"errors"
	"io/fs"
	"os"

	"github.com/averyfreeman/ansipath/internal/app"
)

type multiFS []fs.FS

func (m multiFS) Open(name string) (fs.File, error) {
	var firstErr error
	for _, sub := range m {
		if sub == nil {
			continue
		}
		file, err := sub.Open(name)
		if err == nil {
			return file, nil
		}
		if firstErr == nil || !errors.Is(err, fs.ErrNotExist) {
			firstErr = err
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return nil, fs.ErrNotExist
}

func (m multiFS) ReadDir(name string) ([]fs.DirEntry, error) {
	var combined []fs.DirEntry
	seen := make(map[string]struct{})
	found := false
	for _, sub := range m {
		if sub == nil {
			continue
		}
		entries, err := fs.ReadDir(sub, name)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}
		found = true
		for _, entry := range entries {
			if _, dup := seen[entry.Name()]; dup {
				continue
			}
			seen[entry.Name()] = struct{}{}
			combined = append(combined, entry)
		}
	}
	if !found {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	return combined, nil
}

func main() {
	assets := multiFS{palettesFS, scriptsFS, manFS}
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, assets))
}
