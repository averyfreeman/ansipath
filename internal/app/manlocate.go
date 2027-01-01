package app

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/averyfreeman/ansipath/internal/xdg"
)

func runManLocate(args []string, out, errOut io.Writer) int {
	verbose := false
	for _, arg := range args {
		switch arg {
		case "--verbose", "-v":
			verbose = true
		case "--help", "-h":
			_, _ = io.WriteString(out, "Usage: ansipath man-locate [--verbose]\n")
			return 0
		default:
			return fail(errOut, "unknown man-locate option %q", arg)
		}
	}

	candidates := manPageCandidates()
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			_, _ = fmt.Fprintln(out, candidate)
			if verbose {
				manRoot := filepath.Dir(filepath.Dir(candidate))
				_, _ = fmt.Fprintf(out, "manroot: %s\n", manRoot)
				if manPath := os.Getenv("MANPATH"); manPath != "" {
					_, _ = fmt.Fprintf(out, "MANPATH: %s\n", manPath)
				}
				if manBin, err := exec.LookPath("man"); err == nil {
					cmd := exec.Command(manBin, "-w", "ansipath")
					if resolved, err := cmd.Output(); err == nil {
						_, _ = fmt.Fprintf(out, "man -w ansipath: %s\n", strings.TrimSpace(string(resolved)))
					} else {
						_, _ = fmt.Fprintf(out, "hint: run 'man %s' or add %s to MANPATH\n", candidate, manRoot)
					}
				}
			}
			return 0
		}
	}

	return fail(errOut, "manual page ansipath.1 not found; run 'ansipath install' or 'make man'")
}

func manPageCandidates() []string {
	candidates := make([]string, 0, 6)
	seen := make(map[string]struct{}, 6)
	add := func(p string) {
		if p == "" {
			return
		}
		clean := filepath.Clean(p)
		if _, exists := seen[clean]; exists {
			return
		}
		seen[clean] = struct{}{}
		candidates = append(candidates, clean)
	}

	if exe, err := os.Executable(); err == nil {
		prefix := filepath.Dir(filepath.Dir(exe))
		add(filepath.Join(prefix, "share", "man", "man1", "ansipath.1"))
	}
	if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
		add(filepath.Join(xdgData, "man", "man1", "ansipath.1"))
	}
	if home, err := xdg.HomeDir(); err == nil {
		add(filepath.Join(home, ".local", "share", "man", "man1", "ansipath.1"))
	}
	add("/usr/local/share/man/man1/ansipath.1")
	add("/usr/share/man/man1/ansipath.1")
	if cwd, err := os.Getwd(); err == nil {
		add(filepath.Join(cwd, "man", "man1", "ansipath.1"))
	}
	return candidates
}
