// Package shellinit parses, rewrites, and cleans PATH assignments in POSIX/Bash/Zsh init files.
package shellinit

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	beginMarker = "# >>> ansipath shell helpers >>>"
	endMarker   = "# <<< ansipath shell helpers <<<"
)

// Options describes the installed helper paths and environment used while rewriting shell init files.
type Options struct {
	DataDir     string
	BinaryPath  string
	Environment map[string]string
}

// Change records one rewritten PATH assignment in a shell init file.
type Change struct {
	Line  int
	Kind  string
	Paths []string
}

// CleanOptions configures duplicate and dead PATH entry pruning in a shell init file.
type CleanOptions struct {
	Options
	Exists func(string) bool
}

// CleanChange records one duplicate or dead PATH entry removed during cleaning.
type CleanChange struct {
	Line   int
	Reason string
	Path   string
}

type sourceLine struct {
	text    string
	ending  string
	lineNum int
}

type parsedValue struct {
	segments     []string
	singleQuoted bool
	trailing     string
}

type renderedSegment struct {
	display string
	arg     string
}

var (
	assignmentPattern = regexp.MustCompile(`^([[:space:]]*)(export[[:space:]]+)?PATH[[:space:]]*=[[:space:]]*(.*)$`)
	pathmungePattern  = regexp.MustCompile(`^([[:space:]]*)pathmunge[[:space:]]+(append|prepend)[[:space:]]+(.+)$`)
	varRefPattern     = regexp.MustCompile(`\$(?:\{([A-Za-z_][A-Za-z0-9_]*)\}|([A-Za-z_][A-Za-z0-9_]*))`)
)

// Rewrite replaces PATH assignments with idempotent pathmunge calls and inserts
// the managed helper loader block before generated calls.
func Rewrite(content string, options Options) (string, []Change, error) {
	lines := splitLines(content)
	lines, err := removeManagedBlock(lines)
	if err != nil {
		return "", nil, err
	}

	changes := make([]Change, 0)
	rewritten := make([]sourceLine, 0, len(lines))

	for _, line := range lines {
		match := assignmentPattern.FindStringSubmatch(line.text)
		if match == nil || strings.HasPrefix(strings.TrimSpace(line.text), "#") {
			if inline, ok := findInlineAssignment(line.text); ok {
				parsed, err := parseAssignmentValue(inline.value)
				if err != nil {
					return "", nil, fmt.Errorf("parse PATH assignment on line %d: %w", line.lineNum, err)
				}
				replacement, paths, err := rewriteAssignment(inline.indent+"    ", parsed)
				if err != nil {
					return "", nil, fmt.Errorf("rewrite PATH assignment on line %d: %w", line.lineNum, err)
				}
				for _, replacementLine := range wrapInlineAssignment(inline.prefix, inline.suffix, inline.indent+"    ", replacement) {
					rewritten = append(rewritten, sourceLine{text: replacementLine})
				}
				changes = append(changes, Change{Line: line.lineNum, Kind: "path assignment", Paths: paths})
				continue
			}
			rewritten = append(rewritten, line)
			continue
		}

		parsed, err := parseAssignmentValue(match[3])
		if err != nil {
			return "", nil, fmt.Errorf("parse PATH assignment on line %d: %w", line.lineNum, err)
		}
		replacement, paths, err := rewriteAssignment(match[1], parsed)
		if err != nil {
			return "", nil, fmt.Errorf("rewrite PATH assignment on line %d: %w", line.lineNum, err)
		}
		for _, replacementLine := range replacement {
			rewritten = append(rewritten, sourceLine{text: replacementLine})
		}
		changes = append(changes, Change{Line: line.lineNum, Kind: "path assignment", Paths: paths})
	}

	eol := detectLineEnding(lines)
	return renderLines(insertManagedBlock(rewritten, options, eol)), changes, nil
}

// Clean removes duplicate and dead PATH entries from a shell init file while
// preserving unresolved shell variables and valid compound shell syntax.
func Clean(content string, options CleanOptions) (string, []CleanChange, error) {
	lines := splitLines(content)
	withoutBlock, err := removeManagedBlock(lines)
	if err != nil {
		return "", nil, err
	}
	environment := options.Environment
	if environment == nil {
		environment = EnvironmentMap(os.Environ())
	}
	exists := options.Exists
	if exists == nil {
		exists = isExistingDir
	}

	seen := make(map[string]struct{})
	changes := make([]CleanChange, 0)
	rewritten := make([]sourceLine, 0, len(withoutBlock))

	for idx, line := range withoutBlock {
		match := assignmentPattern.FindStringSubmatch(line.text)
		if match == nil || strings.HasPrefix(strings.TrimSpace(line.text), "#") {
			if inline, ok := findInlineAssignment(line.text); ok {
				replacement, resultSeen, cleanChanges, removed, err := cleanAssignment(inline.value, seen, exists, environment, inline.indent+"    ", line.lineNum)
				if err != nil {
					return "", nil, err
				}
				seen = resultSeen
				changes = append(changes, cleanChanges...)
				if removed {
					for _, replacementLine := range wrapInlineAssignment(inline.prefix, inline.suffix, inline.indent+"    ", replacement) {
						rewritten = append(rewritten, sourceLine{text: replacementLine})
					}
				} else {
					rewritten = append(rewritten, line)
				}
				continue
			}
			if call, ok := parsePathmunge(line.text); ok {
				key, resolved, expandable, err := resolveForCheck(call.value, call.singleQuoted, environment)
				if err == nil && key != "" && !strings.Contains(resolved, ":") {
					reason := ""
					if _, duplicate := seen[key]; duplicate {
						reason = "duplicate"
					} else if expandable && !exists(resolved) {
						reason = "dead"
					}
					if reason != "" {
						changes = append(changes, CleanChange{Line: line.lineNum, Reason: reason, Path: key})
						if needsBlockNoop(rewritten, withoutBlock[idx+1:]) {
							rewritten = append(rewritten, sourceLine{text: leadingWhitespace(line.text) + ":"})
						}
						continue
					}
					seen[key] = struct{}{}
				}
			}
			rewritten = append(rewritten, line)
			continue
		}

		replacement, resultSeen, cleanChanges, removed, err := cleanAssignment(match[3], seen, exists, environment, match[1], line.lineNum)
		if err != nil {
			return "", nil, err
		}
		seen = resultSeen
		changes = append(changes, cleanChanges...)
		if !removed {
			rewritten = append(rewritten, line)
			continue
		}
		if len(replacement) == 0 && needsBlockNoop(rewritten, withoutBlock[idx+1:]) {
			rewritten = append(rewritten, sourceLine{text: match[1] + ":"})
			continue
		}
		for _, replacementLine := range replacement {
			rewritten = append(rewritten, sourceLine{text: replacementLine})
		}
	}

	if len(changes) == 0 {
		return content, nil, nil
	}
	eol := detectLineEnding(lines)
	return renderLines(insertManagedBlock(rewritten, options.Options, eol)), changes, nil
}

func cleanAssignment(rawValue string, seen map[string]struct{}, exists func(string) bool, environment map[string]string, indent string, lineNumber int) ([]string, map[string]struct{}, []CleanChange, bool, error) {
	parsed, err := parseAssignmentValue(rawValue)
	if err != nil {
		return nil, nil, nil, false, fmt.Errorf("parse PATH assignment on line %d: %w", lineNumber, err)
	}
	anchorIndex := -1
	for segmentIndex, raw := range parsed.segments {
		if isPATHAnchor(strings.TrimSpace(raw)) {
			if anchorIndex >= 0 {
				return nil, nil, nil, false, fmt.Errorf("multiple PATH anchors are not supported on line %d", lineNumber)
			}
			anchorIndex = segmentIndex
		}
	}
	assignmentSeen := seen
	if anchorIndex < 0 {
		assignmentSeen = make(map[string]struct{})
	}
	before := make([]renderedSegment, 0)
	after := make([]renderedSegment, 0)
	removed := false
	changes := make([]CleanChange, 0)

	for segmentIndex, raw := range parsed.segments {
		trimmed := strings.TrimSpace(raw)
		if isPATHAnchor(trimmed) {
			continue
		}
		if trimmed == "" {
			continue
		}
		key, resolved, expandable, err := resolveForCheck(trimmed, parsed.singleQuoted, environment)
		if err != nil {
			return nil, nil, nil, false, fmt.Errorf("expand PATH assignment on line %d: %w", lineNumber, err)
		}
		if key == "" {
			continue
		}
		reason := ""
		if _, duplicate := assignmentSeen[key]; duplicate {
			reason = "duplicate"
		} else if expandable && !exists(resolved) {
			reason = "dead"
		}
		if reason != "" {
			changes = append(changes, CleanChange{Line: lineNumber, Reason: reason, Path: key})
			removed = true
			continue
		}
		assignmentSeen[key] = struct{}{}
		formatted, err := formatSegment(trimmed, parsed.singleQuoted)
		if err != nil {
			return nil, nil, nil, false, fmt.Errorf("format PATH assignment on line %d: %w", lineNumber, err)
		}
		if anchorIndex >= 0 && segmentIndex < anchorIndex {
			before = append(before, formatted)
		} else {
			after = append(after, formatted)
		}
	}

	if !removed {
		return nil, assignmentSeen, changes, false, nil
	}
	replacement := make([]string, 0, len(before)+len(after)+1)
	if anchorIndex < 0 {
		replacement = append(replacement, indent+"PATH=; export PATH")
		for _, segment := range after {
			replacement = append(replacement, indent+"pathmunge append "+segment.arg)
		}
	} else {
		for valueIndex := len(before) - 1; valueIndex >= 0; valueIndex-- {
			replacement = append(replacement, indent+"pathmunge prepend "+before[valueIndex].arg)
		}
		for _, segment := range after {
			replacement = append(replacement, indent+"pathmunge append "+segment.arg)
		}
	}
	return replacement, assignmentSeen, changes, true, nil
}

// CleanPathValue returns a deduplicated PATH string with dead or non-directory
// entries removed, along with the audit trail of removed entries.
func CleanPathValue(value string, exists func(string) bool) (string, []CleanChange) {
	if exists == nil {
		exists = isExistingDir
	}
	seen := make(map[string]struct{})
	cleaned := make([]string, 0)
	changes := make([]CleanChange, 0)
	for _, path := range splitPath(value) {
		if _, duplicate := seen[path]; duplicate {
			changes = append(changes, CleanChange{Reason: "duplicate", Path: path})
			continue
		}
		if !exists(path) {
			changes = append(changes, CleanChange{Reason: "dead", Path: path})
			continue
		}
		seen[path] = struct{}{}
		cleaned = append(cleaned, path)
	}
	return strings.Join(cleaned, ":"), changes
}

// ManagedBlock returns the sourceable helper loader and thin ansipath() shell
// wrapper shim placed in shell init files.
func ManagedBlock(options Options) string {
	return strings.Join([]string{
		beginMarker,
		"ANSIPATH_BIN=" + ShellQuote(options.BinaryPath),
		"export ANSIPATH_BIN",
		"if [ -r " + ShellQuote(options.DataDir+"/whichfunc.sh") + " ]; then",
		"    . " + ShellQuote(options.DataDir+"/whichfunc.sh"),
		"fi",
		"if [ -r " + ShellQuote(options.DataDir+"/varmunge.sh") + " ]; then",
		"    . " + ShellQuote(options.DataDir+"/varmunge.sh"),
		"fi",
		"if [ -r " + ShellQuote(options.DataDir+"/pathmunge.sh") + " ]; then",
		"    . " + ShellQuote(options.DataDir+"/pathmunge.sh"),
		"fi",
		"ansipath() {",
		"    case \"${1-}\" in",
		"        prepend|append|remove)",
		"            if [ \"$#\" -eq 2 ] && command -v pathmunge >/dev/null 2>&1; then",
		"                pathmunge \"$1\" \"$2\"",
		"                return \"$?\"",
		"            fi",
		"            command \"${ANSIPATH_BIN:-ansipath}\" \"$@\"",
		"            ;;",
		"        varmunge)",
		"            if [ \"$#\" -eq 4 ] && command -v varmunge >/dev/null 2>&1; then",
		"                shift",
		"                varmunge \"$1\" \"$2\" \"$3\"",
		"                return \"$?\"",
		"            fi",
		"            command \"${ANSIPATH_BIN:-ansipath}\" \"$@\"",
		"            ;;",
		"        remove-dupes)",
		"            case \" $* \" in",
		"                *\" --help \"*|*\" -h \"*|*\" --files \"*)",
		"                    command \"${ANSIPATH_BIN:-ansipath}\" \"$@\"",
		"                    ;;",
		"                *\" --all \"*)",
		"                    ansipath_nocopy=",
		"                    case \" $* \" in *\" --no-copy \"*) ansipath_nocopy=--no-copy ;; esac",
		"                    command \"${ANSIPATH_BIN:-ansipath}\" remove-dupes --files || { unset ansipath_nocopy; return 1; }",
		"                    ansipath_cmd=$(command \"${ANSIPATH_BIN:-ansipath}\" remove-dupes --env --_shim ${ansipath_nocopy:+\"$ansipath_nocopy\"})",
		"                    ansipath_rc=$?",
		"                    if [ \"$ansipath_rc\" -eq 0 ] && [ -n \"$ansipath_cmd\" ]; then",
		"                        eval \"$ansipath_cmd\"",
		"                    fi",
		"                    set -- \"$ansipath_rc\"",
		"                    unset ansipath_nocopy ansipath_cmd ansipath_rc",
		"                    return \"$1\"",
		"                    ;;",
		"                *)",
		"                    ansipath_cmd=$(command \"${ANSIPATH_BIN:-ansipath}\" \"$@\" --_shim)",
		"                    ansipath_rc=$?",
		"                    if [ \"$ansipath_rc\" -eq 0 ] && [ -n \"$ansipath_cmd\" ]; then",
		"                        eval \"$ansipath_cmd\"",
		"                    fi",
		"                    set -- \"$ansipath_rc\"",
		"                    unset ansipath_cmd ansipath_rc",
		"                    return \"$1\"",
		"                    ;;",
		"            esac",
		"            ;;",
		"        *)",
		"            command \"${ANSIPATH_BIN:-ansipath}\" \"$@\"",
		"            ;;",
		"    esac",
		"}",
		endMarker,
	}, "\n") + "\n"
}

// ShellQuote wraps value in POSIX single quotes, escaping embedded single quotes.
func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

// EnvironmentMap converts an os.Environ-style KEY=VALUE slice into a map.
func EnvironmentMap(values []string) map[string]string {
	result := make(map[string]string, len(values))
	for _, value := range values {
		key, raw, ok := strings.Cut(value, "=")
		if ok {
			result[key] = raw
		}
	}
	return result
}

func rewriteAssignment(indent string, parsed parsedValue) ([]string, []string, error) {
	type item struct {
		anchor  bool
		segment renderedSegment
	}
	items := make([]item, 0, len(parsed.segments))
	anchorIndex := -1
	for _, raw := range parsed.segments {
		trimmed := strings.TrimSpace(raw)
		if isPATHAnchor(trimmed) {
			if anchorIndex >= 0 {
				return nil, nil, fmt.Errorf("multiple PATH anchors are not supported")
			}
			anchorIndex = len(items)
			items = append(items, item{anchor: true})
			continue
		}
		if trimmed == "" {
			continue
		}
		formatted, err := formatSegment(trimmed, parsed.singleQuoted)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, item{segment: formatted})
	}

	replacement := make([]string, 0, len(items)+1)
	paths := make([]string, 0, len(items))
	if anchorIndex < 0 {
		replacement = append(replacement, indent+"PATH=; export PATH")
		for _, entry := range items {
			paths = append(paths, entry.segment.display)
			replacement = append(replacement, indent+"pathmunge append "+entry.segment.arg)
		}
		return replacement, paths, nil
	}

	before := items[:anchorIndex]
	after := items[anchorIndex+1:]
	for index := len(before) - 1; index >= 0; index-- {
		paths = append(paths, before[index].segment.display)
		replacement = append(replacement, indent+"pathmunge prepend "+before[index].segment.arg)
	}
	for _, entry := range after {
		paths = append(paths, entry.segment.display)
		replacement = append(replacement, indent+"pathmunge append "+entry.segment.arg)
	}
	return replacement, paths, nil
}

// formatSegment preserves shell variables and leading tildes unexpanded in
// generated pathmunge calls, double-quoting variable expressions and
// single-quoting literal paths.
func formatSegment(segment string, singleQuoted bool) (renderedSegment, error) {
	if !singleQuoted && (strings.Contains(segment, "$(") || strings.Contains(segment, "`")) {
		return renderedSegment{}, fmt.Errorf("command substitution in PATH segment is unsupported")
	}
	if singleQuoted {
		return renderedSegment{display: segment, arg: ShellQuote(segment)}, nil
	}
	normalized := segment
	if normalized == "~" {
		normalized = "$HOME"
	} else if strings.HasPrefix(normalized, "~/") {
		normalized = "$HOME" + normalized[1:]
	}
	if strings.Contains(normalized, "$") {
		return renderedSegment{display: normalized, arg: shellDoubleQuote(normalized)}, nil
	}
	return renderedSegment{display: normalized, arg: ShellQuote(normalized)}, nil
}

// resolveForCheck resolves a segment in-memory for duplicate and existence
// checks without altering what gets written back to the profile.
// If any referenced shell variable is unset in environment, expandable is false
// so Clean will not mistakenly treat a dynamic path as dead.
func resolveForCheck(segment string, singleQuoted bool, environment map[string]string) (key string, resolved string, expandable bool, err error) {
	if !singleQuoted && (strings.Contains(segment, "$(") || strings.Contains(segment, "`")) {
		return "", "", false, fmt.Errorf("command substitution in PATH segment is unsupported")
	}
	if singleQuoted {
		return segment, segment, true, nil
	}

	normalized := segment
	if normalized == "~" {
		normalized = "$HOME"
	} else if strings.HasPrefix(normalized, "~/") {
		normalized = "$HOME" + normalized[1:]
	}

	unresolved := false
	expanded := varRefPattern.ReplaceAllStringFunc(normalized, func(match string) string {
		sub := varRefPattern.FindStringSubmatch(match)
		name := sub[1]
		if name == "" {
			name = sub[2]
		}
		val, ok := environment[name]
		if !ok || val == "" {
			unresolved = true
			return match
		}
		return val
	})
	if unresolved {
		return normalized, "", false, nil
	}
	return expanded, expanded, true, nil
}

func shellDoubleQuote(value string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '"', '\\', '`':
			b.WriteByte('\\')
			b.WriteByte(value[i])
		default:
			b.WriteByte(value[i])
		}
	}
	b.WriteByte('"')
	return b.String()
}

func parseAssignmentValue(value string) (parsedValue, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return parsedValue{}, nil
	}
	if value[0] == '"' || value[0] == '\'' {
		quote := value[0]
		end := findClosingQuote(value, quote)
		if end < 0 {
			return parsedValue{}, fmt.Errorf("unterminated quote")
		}
		trailing := strings.TrimSpace(value[end+1:])
		if !isAllowedTrailing(trailing) {
			return parsedValue{}, fmt.Errorf("unexpected text after quoted value")
		}
		inner := value[1:end]
		return parsedValue{
			segments:     strings.Split(inner, ":"),
			singleQuoted: quote == '\'',
			trailing:     trailing,
		}, nil
	}

	// Unquoted value: stop at first unescaped whitespace, comment, or semicolon.
	end := len(value)
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
			continue
		}
		if value[i] == ' ' || value[i] == '\t' || value[i] == ';' || value[i] == '#' {
			end = i
			break
		}
	}
	trailing := strings.TrimSpace(value[end:])
	if !isAllowedTrailing(trailing) {
		return parsedValue{}, fmt.Errorf("unexpected text after unquoted value")
	}
	return parsedValue{
		segments: strings.Split(value[:end], ":"),
		trailing: trailing,
	}, nil
}

func findClosingQuote(value string, quote byte) int {
	for index := 1; index < len(value); index++ {
		if quote == '"' && value[index] == '\\' {
			index++
			continue
		}
		if value[index] == quote {
			return index
		}
	}
	return -1
}

func isAllowedTrailing(trailing string) bool {
	if trailing == "" || strings.HasPrefix(trailing, "#") {
		return true
	}
	if strings.HasPrefix(trailing, ";") {
		rest := strings.TrimSpace(trailing[1:])
		if rest == "" || strings.HasPrefix(rest, "#") {
			return true
		}
		// Allow `PATH=...; export PATH` (optional trailing comment).
		if strings.HasPrefix(rest, "export") {
			afterExport := strings.TrimSpace(rest[len("export"):])
			if afterExport == "PATH" || strings.HasPrefix(afterExport, "PATH ") || strings.HasPrefix(afterExport, "PATH\t") || strings.HasPrefix(afterExport, "PATH#") {
				rem := strings.TrimSpace(afterExport[len("PATH"):])
				return rem == "" || strings.HasPrefix(rem, "#")
			}
		}
	}
	return false
}

type inlineAssignment struct {
	prefix string
	suffix string
	value  string
	indent string
}

func findInlineAssignment(line string) (inlineAssignment, bool) {
	quote := byte(0)
	for index := 0; index < len(line); index++ {
		char := line[index]
		if quote != 0 {
			if char == '\\' && quote == '"' {
				index++
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		if index == 0 || !isCommandBoundary(line[index-1]) {
			continue
		}
		start, valueStart, ok := inlineAssignmentAt(line, index)
		if !ok || start == 0 {
			continue
		}
		valueEnd := shellCommandEnd(line, valueStart)
		return inlineAssignment{
			prefix: line[:start],
			suffix: line[valueEnd:],
			value:  line[valueStart:valueEnd],
			indent: leadingWhitespace(line),
		}, true
	}
	return inlineAssignment{}, false
}

func inlineAssignmentAt(line string, index int) (int, int, bool) {
	start := index
	if strings.HasPrefix(line[index:], "export") {
		index += len("export")
		if index >= len(line) || !isShellWhitespace(line[index]) {
			return 0, 0, false
		}
		for index < len(line) && isShellWhitespace(line[index]) {
			index++
		}
	}
	if !strings.HasPrefix(line[index:], "PATH") {
		return 0, 0, false
	}
	index += len("PATH")
	for index < len(line) && isShellWhitespace(line[index]) {
		index++
	}
	if index >= len(line) || line[index] != '=' {
		return 0, 0, false
	}
	index++
	for index < len(line) && isShellWhitespace(line[index]) {
		index++
	}
	return start, index, true
}

func shellCommandEnd(line string, start int) int {
	quote := byte(0)
	for index := start; index < len(line); index++ {
		char := line[index]
		if quote != 0 {
			if char == '\\' && quote == '"' {
				index++
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		if char == ';' || char == '}' {
			return index
		}
	}
	return len(line)
}

func wrapInlineAssignment(prefix, suffix, bodyIndent string, replacement []string) []string {
	prefix = strings.TrimRight(prefix, " \t")
	if strings.HasSuffix(prefix, ";") {
		prefix = strings.TrimRight(prefix[:len(prefix)-1], " \t")
	}
	suffix = strings.TrimSpace(suffix)
	if strings.HasPrefix(suffix, ";") {
		suffix = strings.TrimSpace(suffix[1:])
	}
	wrapped := make([]string, 0, len(replacement)+3)
	if prefix != "" {
		wrapped = append(wrapped, prefix)
	}
	if len(replacement) == 0 && (isBlockOpener(prefix) || isBlockCloser(suffix)) {
		wrapped = append(wrapped, bodyIndent+":")
	} else {
		wrapped = append(wrapped, replacement...)
	}
	if suffix != "" {
		wrapped = append(wrapped, suffix)
	}
	return wrapped
}

func needsBlockNoop(prev []sourceLine, next []sourceLine) bool {
	prevText := ""
	for i := len(prev) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(prev[i].text)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		prevText = trimmed
		break
	}
	nextText := ""
	for i := 0; i < len(next); i++ {
		trimmed := strings.TrimSpace(next[i].text)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		nextText = trimmed
		break
	}
	return isBlockOpener(prevText) && isBlockCloser(nextText)
}

func isBlockOpener(text string) bool {
	trimmed := strings.TrimSpace(text)
	for _, kw := range []string{"then", "else", "do", "{"} {
		if trimmed == kw || strings.HasSuffix(trimmed, " "+kw) || strings.HasSuffix(trimmed, "\t"+kw) || strings.HasSuffix(trimmed, ";"+kw) {
			return true
		}
	}
	return false
}

func isBlockCloser(text string) bool {
	trimmed := strings.TrimSpace(text)
	for _, kw := range []string{"fi", "elif", "else", "done", "}"} {
		if trimmed == kw || strings.HasPrefix(trimmed, kw+" ") || strings.HasPrefix(trimmed, kw+"\t") || strings.HasPrefix(trimmed, kw+";") {
			return true
		}
	}
	return false
}

func isCommandBoundary(char byte) bool {
	return isShellWhitespace(char) || char == ';' || char == '{'
}

func isShellWhitespace(char byte) bool {
	return char == ' ' || char == '\t'
}

func leadingWhitespace(value string) string {
	end := 0
	for end < len(value) && isShellWhitespace(value[end]) {
		end++
	}
	return value[:end]
}

type pathmungeCall struct {
	kind         string
	value        string
	singleQuoted bool
}

func parsePathmunge(line string) (pathmungeCall, bool) {
	match := pathmungePattern.FindStringSubmatch(line)
	if match == nil {
		return pathmungeCall{}, false
	}
	value, singleQuoted, ok := parseShellWord(match[3])
	if !ok {
		return pathmungeCall{}, false
	}
	return pathmungeCall{kind: match[2], value: value, singleQuoted: singleQuoted}, true
}

func parseShellWord(value string) (string, bool, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false, false
	}
	if value[0] == '\'' || value[0] == '"' {
		quote := value[0]
		end := findClosingQuote(value, quote)
		if end < 0 {
			return "", false, false
		}
		trailing := strings.TrimSpace(value[end+1:])
		if trailing != "" && !strings.HasPrefix(trailing, "#") {
			return "", false, false
		}
		return value[1:end], quote == '\'', true
	}
	fields := strings.Fields(value)
	if len(fields) == 0 || (len(fields) > 1 && !strings.HasPrefix(fields[1], "#")) {
		return "", false, false
	}
	return fields[0], false, true
}

func isPATHAnchor(segment string) bool {
	return segment == "$PATH" || segment == "${PATH}" || segment == "PATH"
}

func isExistingDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func splitPath(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ":")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func insertManagedBlock(lines []sourceLine, options Options, eol string) []sourceLine {
	if eol == "" {
		eol = "\n"
	}
	for index := range lines {
		if lines[index].ending == "" {
			lines[index].ending = eol
		}
	}
	blockLines := splitLines(ManagedBlock(options))
	for index := range blockLines {
		blockLines[index].ending = eol
	}
	insertAt := 0
	if len(lines) > 0 && strings.HasPrefix(lines[0].text, "#!") {
		insertAt = 1
	}
	inserted := make([]sourceLine, 0, len(lines)+len(blockLines)+1)
	inserted = append(inserted, lines[:insertAt]...)
	inserted = append(inserted, blockLines...)
	if len(lines) > insertAt && strings.TrimSpace(lines[insertAt].text) != "" {
		inserted = append(inserted, sourceLine{text: "", ending: eol})
	}
	inserted = append(inserted, lines[insertAt:]...)
	return inserted
}

func splitLines(content string) []sourceLine {
	if content == "" {
		return nil
	}
	parts := strings.SplitAfter(content, "\n")
	lines := make([]sourceLine, 0, len(parts))
	for index, part := range parts {
		if index == len(parts)-1 && part == "" {
			continue
		}
		ending := ""
		text := part
		if strings.HasSuffix(text, "\n") {
			ending = "\n"
			text = strings.TrimSuffix(text, "\n")
			if strings.HasSuffix(text, "\r") {
				ending = "\r\n"
				text = strings.TrimSuffix(text, "\r")
			}
		}
		lines = append(lines, sourceLine{text: text, ending: ending, lineNum: index + 1})
	}
	return lines
}

func renderLines(lines []sourceLine) string {
	var result strings.Builder
	for _, line := range lines {
		result.WriteString(line.text)
		result.WriteString(line.ending)
	}
	return result.String()
}

func detectLineEnding(lines []sourceLine) string {
	for _, line := range lines {
		if line.ending != "" {
			return line.ending
		}
	}
	return ""
}

func removeManagedBlock(lines []sourceLine) ([]sourceLine, error) {
	result := make([]sourceLine, 0, len(lines))
	inBlock := false
	for _, line := range lines {
		switch strings.TrimSpace(line.text) {
		case beginMarker:
			if inBlock {
				return nil, fmt.Errorf("nested helper marker block")
			}
			inBlock = true
		case endMarker:
			if !inBlock {
				return nil, fmt.Errorf("helper end marker without start")
			}
			inBlock = false
		default:
			if !inBlock {
				result = append(result, line)
			}
		}
	}
	if inBlock {
		return nil, fmt.Errorf("unterminated helper marker block")
	}
	return result, nil
}
