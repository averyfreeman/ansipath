package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/averyfreeman/ansipath/internal/shellinit"
)

func runPathMungeSubcommand(action string, args []string, out, errOut io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, _ = fmt.Fprintf(out, "Usage: ansipath %s <directory_path>\n", action)
		return 0
	}
	if len(args) != 1 {
		_, _ = fmt.Fprintf(errOut, "Usage: ansipath %s <directory_path>\n", action)
		return 1
	}
	return runVarMunge("PATH", action, args[0], out, errOut)
}

func runVarMungeSubcommand(args []string, out, errOut io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, _ = io.WriteString(out, "Usage: ansipath varmunge <VAR_NAME> <prepend|append|remove> <directory_path>\n")
		return 0
	}
	if len(args) != 3 {
		_, _ = io.WriteString(errOut, "Usage: ansipath varmunge <VAR_NAME> <prepend|append|remove> <directory_path>\n")
		return 1
	}
	return runVarMunge(args[0], args[1], args[2], out, errOut)
}

// runVarMunge computes a colon-separated environment variable mutation matching
// shell_helpers/varmunge.sh semantics and exit codes (0/1/2/3/4/5) and emits
// a shell-safe export line to out when a mutation occurs.
func runVarMunge(varName, action, target string, out, errOut io.Writer) int {
	if !isValidShellIdentifier(varName) {
		_, _ = fmt.Fprintf(errOut, "varmunge error: Invalid variable name %q.\n", varName)
		return 1
	}
	switch action {
	case "prepend", "append", "remove":
	default:
		_, _ = fmt.Fprintf(errOut, "varmunge error: Invalid keyword %q.\nMust be one of: prepend, append, remove\n", action)
		return 1
	}

	normalized := stripTrailingSlashes(target)
	if action != "remove" {
		if info, err := os.Stat(normalized); err == nil && info.IsDir() {
			if !filepath.IsAbs(normalized) {
				if abs, absErr := filepath.Abs(normalized); absErr == nil {
					normalized = stripTrailingSlashes(abs)
				}
			} else {
				normalized = stripTrailingSlashes(filepath.Clean(normalized))
			}
		}
	}

	current := os.Getenv(varName)
	if action == "remove" {
		updated, found := removeOneEntry(current, normalized)
		if !found {
			if phys, err := filepath.EvalSymlinks(target); err == nil {
				phys = stripTrailingSlashes(phys)
				if phys != normalized {
					updated, found = removeOneEntry(current, phys)
				}
			}
		}
		if !found {
			return 5
		}
		_, _ = fmt.Fprintf(out, "export %s=%s\n", varName, shellinit.ShellQuote(updated))
		return 4
	}

	if info, err := os.Stat(normalized); err != nil || !info.IsDir() {
		_, _ = fmt.Fprintf(errOut, "varmunge warning: Directory '%s' does not exist. Skipping.\n", normalized)
		return 2
	}
	if containsColonEntry(current, normalized) {
		return 3
	}

	updated := normalized
	if current != "" {
		if action == "append" {
			updated = current + ":" + normalized
		} else {
			updated = normalized + ":" + current
		}
	}
	_, _ = fmt.Fprintf(out, "export %s=%s\n", varName, shellinit.ShellQuote(updated))
	return 0
}

func isValidShellIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit {
			return false
		}
	}
	return true
}

func stripTrailingSlashes(value string) string {
	for len(value) > 1 && strings.HasSuffix(value, "/") {
		value = value[:len(value)-1]
	}
	return value
}

func containsColonEntry(list, target string) bool {
	for _, entry := range strings.Split(list, ":") {
		if entry != "" && entry == target {
			return true
		}
	}
	return false
}

func removeOneEntry(list, target string) (string, bool) {
	parts := strings.Split(list, ":")
	out := make([]string, 0, len(parts))
	removed := false
	for _, entry := range parts {
		if entry == "" {
			continue
		}
		if !removed && entry == target {
			removed = true
			continue
		}
		out = append(out, entry)
	}
	return strings.Join(out, ":"), removed
}
