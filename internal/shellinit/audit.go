package shellinit

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// AuditEntry records a single PATH or colon-list variable entry discovered in a startup file.
type AuditEntry struct {
	File        string
	Line        int
	Scope       string // "system" or "user"
	Kind        string // "etc-paths", "assignment", "pathmunge", "varmunge"
	VarName     string
	Action      string // "prepend", "append", "set"
	Raw         string
	Formatted   string
	Resolved    string
	Expandable  bool
	Conditional bool
	Exists      bool
}

// DuplicateFinding records an entry initialized more than once across startup files.
type DuplicateFinding struct {
	Path                   string
	First                  AuditEntry
	Duplicate              AuditEntry
	SystemDuplicatedByUser bool
}

// VarOpportunity records a colon-separated path-list variable export suitable for varmunge.
type VarOpportunity struct {
	File        string
	Line        int
	VarName     string
	RawLine     string
	Conditional bool
	Entries     []AuditEntry
}

// AuditReport summarizes all discovered PATH origins, duplicates, dead paths, and varmunge candidates.
type AuditReport struct {
	SystemFiles      []string
	UserFiles        []string
	Entries          []AuditEntry
	Duplicates       []DuplicateFinding
	DeadEntries      []AuditEntry
	VarOpportunities []VarOpportunity
}

// AuditOptions configures read-only shell initialization auditing.
type AuditOptions struct {
	SystemFiles []string
	UserFiles   []string
	Environment map[string]string
	Exists      func(string) bool
}

var (
	genericAssignPattern = regexp.MustCompile(`^([[:space:]]*)(export[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*)[[:space:]]*=[[:space:]]*(.*)$`)
	varmungeCallPattern  = regexp.MustCompile(`^([[:space:]]*)varmunge[[:space:]]+([A-Za-z_][A-Za-z0-9_]*)[[:space:]]+(append|prepend)[[:space:]]+(.+)$`)
)

var knownPathListVars = map[string]bool{
	"MANPATH":                    true,
	"INFOPATH":                   true,
	"XDG_DATA_DIRS":              true,
	"XDG_CONFIG_DIRS":            true,
	"PKG_CONFIG_PATH":            true,
	"LD_LIBRARY_PATH":            true,
	"DYLD_LIBRARY_PATH":          true,
	"DYLD_FALLBACK_LIBRARY_PATH": true,
	"FPATH":                      true,
	"PYTHONPATH":                 true,
	"CDPATH":                     true,
	"NODE_PATH":                  true,
	"CPATH":                      true,
	"LIBRARY_PATH":               true,
	"C_INCLUDE_PATH":             true,
	"CPLUS_INCLUDE_PATH":         true,
}

// SystemInitFiles returns existing system-level PATH initialization files for the current OS.
func SystemInitFiles(goos string) []string {
	if goos == "" {
		goos = runtime.GOOS
	}
	candidates := make([]string, 0, 12)
	addIfFile := func(p string) {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			candidates = append(candidates, p)
		}
	}
	addDirFiles := func(dir, suffix string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if suffix != "" && !strings.HasSuffix(entry.Name(), suffix) {
				continue
			}
			names = append(names, entry.Name())
		}
		sort.Strings(names)
		for _, name := range names {
			addIfFile(filepath.Join(dir, name))
		}
	}

	if goos == "darwin" {
		addIfFile("/etc/paths")
		addDirFiles("/etc/paths.d", "")
		addIfFile("/etc/zprofile")
		addIfFile("/etc/zshrc")
		addIfFile("/etc/profile")
		addIfFile("/etc/bashrc")
	} else {
		addIfFile("/etc/environment")
		addIfFile("/etc/profile")
		addDirFiles("/etc/profile.d", ".sh")
		addIfFile("/etc/bash.bashrc")
		addIfFile("/etc/zprofile")
		addIfFile("/etc/zshrc")
	}
	return candidates
}

// UserInitFiles returns existing Bash or Zsh startup files for home in load order.
func UserInitFiles(home, shell string) []string {
	base := filepath.Base(shell)
	var names []string
	switch base {
	case "zsh":
		names = []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"}
	case "bash":
		names = []string{".bash_profile", ".bash_login", ".profile", ".bashrc"}
	default:
		return nil
	}
	files := make([]string, 0, len(names))
	for _, name := range names {
		full := filepath.Join(home, name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			files = append(files, full)
		}
	}
	return files
}

// Audit inspects system and user startup files read-only to trace PATH origins,
// duplicates (including system-vs-user overlaps), dead entries, and varmunge opportunities.
func Audit(options AuditOptions) (AuditReport, error) {
	environment := options.Environment
	if environment == nil {
		environment = EnvironmentMap(os.Environ())
	}
	exists := options.Exists
	if exists == nil {
		exists = isExistingDir
	}

	report := AuditReport{
		SystemFiles: append([]string(nil), options.SystemFiles...),
		UserFiles:   append([]string(nil), options.UserFiles...),
	}

	for _, file := range options.SystemFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		entries, _ := scanFile(file, string(data), "system", environment, exists)
		report.Entries = append(report.Entries, entries...)
	}

	for _, file := range options.UserFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		entries, varOpps := scanFile(file, string(data), "user", environment, exists)
		report.Entries = append(report.Entries, entries...)
		report.VarOpportunities = append(report.VarOpportunities, varOpps...)
	}

	firstSeen := make(map[string]AuditEntry)
	for _, entry := range report.Entries {
		if entry.VarName != "PATH" {
			continue
		}
		key := entry.Resolved
		if !entry.Expandable {
			key = entry.Raw
		}
		if key == "" {
			continue
		}
		if first, seen := firstSeen[key]; seen {
			report.Duplicates = append(report.Duplicates, DuplicateFinding{
				Path:                   key,
				First:                  first,
				Duplicate:              entry,
				SystemDuplicatedByUser: first.Scope == "system" && entry.Scope == "user",
			})
		} else {
			firstSeen[key] = entry
		}
		if entry.Expandable && !entry.Exists {
			report.DeadEntries = append(report.DeadEntries, entry)
		}
	}

	return report, nil
}

func scanFile(filename, content, scope string, environment map[string]string, exists func(string) bool) ([]AuditEntry, []VarOpportunity) {
	if isEtcPathsFile(filename) {
		return scanEtcPaths(filename, content, scope, exists), nil
	}
	lines := splitLines(content)
	entries := make([]AuditEntry, 0)
	varOpps := make([]VarOpportunity, 0)
	depth := 0
	inHelperBlock := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line.text)
		if trimmed == beginMarker {
			inHelperBlock = true
			continue
		}
		if trimmed == endMarker {
			inHelperBlock = false
			continue
		}
		if inHelperBlock || trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Adjust depth for block closers appearing at start of line.
		depth = adjustDepthBefore(depth, trimmed)
		conditional := depth > 0

		if assignmentPattern.FindStringSubmatch(line.text) == nil {
			if inline, ok := findInlineAssignment(line.text); ok {
				if parsed, err := parseAssignmentValue(inline.value); err == nil {
					entries = append(entries, entriesFromParsed(filename, line.lineNum, scope, "assignment", "PATH", parsed, true, environment, exists)...)
				}
				depth = adjustDepthAfter(depth, trimmed)
				continue
			}
		}

		if call, ok := parsePathmunge(line.text); ok {
			key, resolved, expandable, err := resolveForCheck(call.value, call.singleQuoted, environment)
			if err == nil && key != "" {
				formatted, _ := formatSegment(call.value, call.singleQuoted)
				entries = append(entries, AuditEntry{
					File:        filename,
					Line:        line.lineNum,
					Scope:       scope,
					Kind:        "pathmunge",
					VarName:     "PATH",
					Action:      call.kind,
					Raw:         call.value,
					Formatted:   formatted.arg,
					Resolved:    resolved,
					Expandable:  expandable,
					Conditional: conditional,
					Exists:      !expandable || exists(resolved),
				})
			}
			depth = adjustDepthAfter(depth, trimmed)
			continue
		}

		if vm := varmungeCallPattern.FindStringSubmatch(line.text); vm != nil {
			if val, singleQuoted, ok := parseShellWord(vm[4]); ok {
				key, resolved, expandable, err := resolveForCheck(val, singleQuoted, environment)
				if err == nil && key != "" {
					formatted, _ := formatSegment(val, singleQuoted)
					entries = append(entries, AuditEntry{
						File:        filename,
						Line:        line.lineNum,
						Scope:       scope,
						Kind:        "varmunge",
						VarName:     vm[2],
						Action:      vm[3],
						Raw:         val,
						Formatted:   formatted.arg,
						Resolved:    resolved,
						Expandable:  expandable,
						Conditional: conditional,
						Exists:      !expandable || exists(resolved),
					})
				}
			}
			depth = adjustDepthAfter(depth, trimmed)
			continue
		}

		if match := genericAssignPattern.FindStringSubmatch(line.text); match != nil {
			varName := match[3]
			rawVal := match[4]
			if varName == "PATH" {
				if parsed, err := parseAssignmentValue(rawVal); err == nil {
					entries = append(entries, entriesFromParsed(filename, line.lineNum, scope, "assignment", "PATH", parsed, conditional, environment, exists)...)
				}
			} else if scope == "user" {
				if parsed, err := parseAssignmentValue(rawVal); err == nil && isVarMungeCandidate(varName, parsed) {
					varEntries := entriesFromParsed(filename, line.lineNum, scope, "assignment", varName, parsed, conditional, environment, exists)
					if len(varEntries) > 0 {
						varOpps = append(varOpps, VarOpportunity{
							File:        filename,
							Line:        line.lineNum,
							VarName:     varName,
							RawLine:     line.text,
							Conditional: conditional,
							Entries:     varEntries,
						})
					}
				}
			}
		}

		depth = adjustDepthAfter(depth, trimmed)
	}
	return entries, varOpps
}

func isEtcPathsFile(filename string) bool {
	clean := filepath.Clean(filename)
	return clean == "/etc/paths" || strings.HasPrefix(clean, "/etc/paths.d/")
}

func scanEtcPaths(filename, content, scope string, exists func(string) bool) []AuditEntry {
	lines := splitLines(content)
	entries := make([]AuditEntry, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line.text)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		entries = append(entries, AuditEntry{
			File:       filename,
			Line:       line.lineNum,
			Scope:      scope,
			Kind:       "etc-paths",
			VarName:    "PATH",
			Action:     "append",
			Raw:        trimmed,
			Formatted:  ShellQuote(trimmed),
			Resolved:   trimmed,
			Expandable: true,
			Exists:     exists(trimmed),
		})
	}
	return entries
}

func isVarAnchor(segment, varName string) bool {
	if varName == "PATH" {
		return isPATHAnchor(segment)
	}
	return segment == "$"+varName || segment == "${"+varName+"}" || strings.HasPrefix(segment, "${"+varName+":+") || strings.HasPrefix(segment, "${"+varName+"-}")
}

func isVarMungeCandidate(varName string, parsed parsedValue) bool {
	hasAnchor := false
	for _, seg := range parsed.segments {
		if isVarAnchor(strings.TrimSpace(seg), varName) {
			hasAnchor = true
			break
		}
	}
	if hasAnchor {
		return true
	}
	if !knownPathListVars[varName] {
		return false
	}
	if len(parsed.segments) > 1 {
		return true
	}
	if len(parsed.segments) == 1 {
		seg := strings.TrimSpace(parsed.segments[0])
		return strings.HasPrefix(seg, "/") || strings.HasPrefix(seg, "~/") || strings.HasPrefix(seg, "$HOME/") || strings.HasPrefix(seg, "${HOME}/")
	}
	return false
}

func entriesFromParsed(filename string, lineNum int, scope, kind, varName string, parsed parsedValue, conditional bool, environment map[string]string, exists func(string) bool) []AuditEntry {
	anchorIndex := -1
	for i, raw := range parsed.segments {
		if isVarAnchor(strings.TrimSpace(raw), varName) {
			anchorIndex = i
			break
		}
	}
	result := make([]AuditEntry, 0, len(parsed.segments))
	for i, raw := range parsed.segments {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || isVarAnchor(trimmed, varName) {
			continue
		}
		key, resolved, expandable, err := resolveForCheck(trimmed, parsed.singleQuoted, environment)
		if err != nil || key == "" {
			continue
		}
		formatted, err := formatSegment(trimmed, parsed.singleQuoted)
		if err != nil {
			continue
		}
		action := "append"
		if anchorIndex >= 0 && i < anchorIndex {
			action = "prepend"
		}
		result = append(result, AuditEntry{
			File:        filename,
			Line:        lineNum,
			Scope:       scope,
			Kind:        kind,
			VarName:     varName,
			Action:      action,
			Raw:         trimmed,
			Formatted:   formatted.arg,
			Resolved:    resolved,
			Expandable:  expandable,
			Conditional: conditional,
			Exists:      !expandable || exists(resolved),
		})
	}
	return result
}

func adjustDepthBefore(depth int, trimmed string) int {
	for _, kw := range []string{"fi", "done", "esac", "}"} {
		if trimmed == kw || strings.HasPrefix(trimmed, kw+" ") || strings.HasPrefix(trimmed, kw+";") {
			if depth > 0 {
				depth--
			}
			return depth
		}
	}
	return depth
}

func adjustDepthAfter(depth int, trimmed string) int {
	// Single-line closed compounds (e.g., `if ...; then ...; fi`) net to 0.
	opens := 0
	closes := 0
	fields := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ' ' || r == '\t' || r == ';'
	})
	for _, token := range fields {
		switch token {
		case "if", "for", "while", "until", "case", "{":
			opens++
		case "fi", "done", "esac", "}":
			closes++
		}
	}
	// Avoid double-counting leading closer already decremented in adjustDepthBefore.
	for _, kw := range []string{"fi", "done", "esac", "}"} {
		if trimmed == kw || strings.HasPrefix(trimmed, kw+" ") || strings.HasPrefix(trimmed, kw+";") {
			if closes > 0 {
				closes--
			}
			break
		}
	}
	depth += opens - closes
	if depth < 0 {
		depth = 0
	}
	return depth
}
