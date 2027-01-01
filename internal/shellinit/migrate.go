package shellinit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	pathBlockBegin = "# >>> ansipath managed PATH >>>"
	pathBlockEnd   = "# <<< ansipath managed PATH <<<"
	varsBlockBegin = "# >>> ansipath managed vars >>>"
	varsBlockEnd   = "# <<< ansipath managed vars <<<"
)

// MigrateOptions configures safe consolidation of user shell-init PATH and/or varmunge entries.
type MigrateOptions struct {
	Options
	Shell       string
	Home        string
	SystemFiles []string
	UserFiles   []string
	MigratePath bool
	MigrateVars bool
	Exists      func(string) bool
}

// FilePlan describes the proposed rewrite of one user shell-init file.
type FilePlan struct {
	Path      string
	Original  string
	Updated   string
	Mode      os.FileMode
	Summaries []string
}

// MigratePlan holds all proposed file updates and summary metadata before confirmation.
type MigratePlan struct {
	PrimaryFile string
	Files       []FilePlan
	Skipped     []string
}

// PrimaryInitFile selects the shell-optimized startup file for consolidated PATH/var blocks.
func PrimaryInitFile(home, shell string, userFiles []string) string {
	existing := make(map[string]bool, len(userFiles))
	for _, f := range userFiles {
		existing[filepath.Clean(f)] = true
	}
	var order []string
	switch filepath.Base(shell) {
	case "zsh":
		order = []string{".zprofile", ".zshrc", ".zshenv"}
	case "bash":
		order = []string{".bash_profile", ".profile", ".bashrc"}
	default:
		if len(userFiles) > 0 {
			return userFiles[0]
		}
		return ""
	}
	for _, name := range order {
		candidate := filepath.Clean(filepath.Join(home, name))
		if existing[candidate] {
			return candidate
		}
	}
	if len(userFiles) > 0 {
		return filepath.Clean(userFiles[0])
	}
	return ""
}

// PlanMigration analyzes user startup files and produces a reviewable, safe
// consolidation plan without writing to disk.
//
// Unconditional top-level PATH / colon-list variable assignments are grouped
// into a single managed block in the shell-optimized primary file (deduplicated
// against system-initialized PATH entries). Conditional or function-scoped
// directives remain in place (rewritten in place to pathmunge/varmunge) so
// shell guards are never broken.
func PlanMigration(options MigrateOptions) (MigratePlan, error) {
	if !options.MigratePath && !options.MigrateVars {
		options.MigratePath = true
	}
	environment := options.Environment
	if environment == nil {
		environment = EnvironmentMap(os.Environ())
	}
	exists := options.Exists
	if exists == nil {
		exists = isExistingDir
	}

	audit, err := Audit(AuditOptions{
		SystemFiles: options.SystemFiles,
		UserFiles:   options.UserFiles,
		Environment: environment,
		Exists:      exists,
	})
	if err != nil {
		return MigratePlan{}, err
	}

	primary := PrimaryInitFile(options.Home, options.Shell, options.UserFiles)
	if primary == "" {
		return MigratePlan{}, fmt.Errorf("no existing supported shell init file found")
	}

	systemPaths := make(map[string]bool)
	for _, entry := range audit.Entries {
		if entry.Scope == "system" && entry.VarName == "PATH" && entry.Resolved != "" {
			systemPaths[entry.Resolved] = true
		}
	}

	type consolidatedCall struct {
		varName string
		action  string
		arg     string
		key     string
	}
	pathCalls := make([]consolidatedCall, 0)
	pathSeen := make(map[string]bool)
	varCalls := make([]consolidatedCall, 0)
	varSeen := make(map[string]bool)
	skipped := make([]string, 0)

	fileContents := make(map[string]string, len(options.UserFiles))
	fileModes := make(map[string]os.FileMode, len(options.UserFiles))
	fileSummaries := make(map[string][]string, len(options.UserFiles))

	for _, file := range options.UserFiles {
		cleanFile := filepath.Clean(file)
		raw, err := os.ReadFile(cleanFile)
		if err != nil {
			return MigratePlan{}, fmt.Errorf("read %q: %w", cleanFile, err)
		}
		info, err := os.Stat(cleanFile)
		if err != nil {
			return MigratePlan{}, fmt.Errorf("stat %q: %w", cleanFile, err)
		}
		original := string(raw)
		fileContents[cleanFile] = original
		fileModes[cleanFile] = info.Mode().Perm()

		lines := splitLines(original)
		eol := detectLineEnding(lines)
		if eol == "" {
			eol = "\n"
		}
		lines = stripCustomBlock(lines, pathBlockBegin, pathBlockEnd)
		lines = stripCustomBlock(lines, varsBlockBegin, varsBlockEnd)
		withoutHelper, err := removeManagedBlock(lines)
		if err != nil {
			return MigratePlan{}, fmt.Errorf("parse managed block in %q: %w", cleanFile, err)
		}

		depth := 0
		rewritten := make([]sourceLine, 0, len(withoutHelper))
		for _, line := range withoutHelper {
			trimmed := strings.TrimSpace(line.text)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				rewritten = append(rewritten, line)
				continue
			}
			depth = adjustDepthBefore(depth, trimmed)
			conditional := depth > 0

			// Inline conditional PATH assignment stays in place (rewritten in place).
			if options.MigratePath && assignmentPattern.FindStringSubmatch(line.text) == nil {
				if inline, ok := findInlineAssignment(line.text); ok {
					parsed, err := parseAssignmentValue(inline.value)
					if err == nil {
						replacement, _, rwErr := rewriteAssignment(inline.indent+"    ", parsed)
						if rwErr == nil {
							for _, repLine := range wrapInlineAssignment(inline.prefix, inline.suffix, inline.indent+"    ", replacement) {
								rewritten = append(rewritten, sourceLine{text: repLine, ending: eol})
							}
							fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: rewrote inline conditional PATH in place", line.lineNum))
							depth = adjustDepthAfter(depth, trimmed)
							continue
						}
					}
				}
			}

			// Top-level pathmunge calls when migrating PATH get hoisted into primary managed block.
			if options.MigratePath && !conditional {
				if call, ok := parsePathmunge(line.text); ok {
					key, resolved, expandable, err := resolveForCheck(call.value, call.singleQuoted, environment)
					if err == nil && key != "" {
						formatted, _ := formatSegment(call.value, call.singleQuoted)
						if expandable && systemPaths[resolved] {
							skipped = append(skipped, fmt.Sprintf("%s:%d: skipped system-initialized PATH %s", cleanFile, line.lineNum, resolved))
						} else if !pathSeen[key] {
							pathSeen[key] = true
							pathCalls = append(pathCalls, consolidatedCall{varName: "PATH", action: call.kind, arg: formatted.arg, key: key})
						}
						fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: consolidated pathmunge %s %s", line.lineNum, call.kind, formatted.arg))
						depth = adjustDepthAfter(depth, trimmed)
						continue
					}
				}
			}

			// Top-level varmunge calls when migrating vars get hoisted into primary managed vars block.
			if options.MigrateVars && !conditional {
				if vm := varmungeCallPattern.FindStringSubmatch(line.text); vm != nil {
					if val, singleQuoted, ok := parseShellWord(vm[4]); ok {
						key, _, _, err := resolveForCheck(val, singleQuoted, environment)
						if err == nil && key != "" {
							formatted, _ := formatSegment(val, singleQuoted)
							dedupKey := vm[2] + "=" + key
							if !varSeen[dedupKey] {
								varSeen[dedupKey] = true
								varCalls = append(varCalls, consolidatedCall{varName: vm[2], action: vm[3], arg: formatted.arg, key: dedupKey})
							}
							fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: consolidated varmunge %s %s %s", line.lineNum, vm[2], vm[3], formatted.arg))
							depth = adjustDepthAfter(depth, trimmed)
							continue
						}
					}
				}
			}

			if match := genericAssignPattern.FindStringSubmatch(line.text); match != nil {
				indent := match[1]
				varName := match[3]
				rawVal := match[4]
				if options.MigratePath && varName == "PATH" {
					parsed, err := parseAssignmentValue(rawVal)
					if err == nil {
						if conditional {
							replacement, _, rwErr := rewriteAssignment(indent, parsed)
							if rwErr == nil {
								for _, repLine := range replacement {
									rewritten = append(rewritten, sourceLine{text: repLine, ending: eol})
								}
								fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: rewrote conditional PATH assignment in place", line.lineNum))
								depth = adjustDepthAfter(depth, trimmed)
								continue
							}
						} else {
							entries := entriesFromParsed(cleanFile, line.lineNum, "user", "assignment", "PATH", parsed, false, environment, exists)
							// Preserve prepend order: iterate prepends in reverse (matching shellinit.Rewrite).
							prepends := make([]AuditEntry, 0)
							appends := make([]AuditEntry, 0)
							for _, entry := range entries {
								if entry.Action == "prepend" {
									prepends = append(prepends, entry)
								} else {
									appends = append(appends, entry)
								}
							}
							for i := len(prepends) - 1; i >= 0; i-- {
								e := prepends[i]
								key := e.Resolved
								if !e.Expandable {
									key = e.Raw
								}
								if e.Expandable && systemPaths[e.Resolved] {
									skipped = append(skipped, fmt.Sprintf("%s:%d: skipped system-initialized PATH %s", cleanFile, line.lineNum, e.Resolved))
									continue
								}
								if !pathSeen[key] {
									pathSeen[key] = true
									pathCalls = append(pathCalls, consolidatedCall{varName: "PATH", action: "prepend", arg: e.Formatted, key: key})
								}
							}
							for _, e := range appends {
								key := e.Resolved
								if !e.Expandable {
									key = e.Raw
								}
								if e.Expandable && systemPaths[e.Resolved] {
									skipped = append(skipped, fmt.Sprintf("%s:%d: skipped system-initialized PATH %s", cleanFile, line.lineNum, e.Resolved))
									continue
								}
								if !pathSeen[key] {
									pathSeen[key] = true
									pathCalls = append(pathCalls, consolidatedCall{varName: "PATH", action: "append", arg: e.Formatted, key: key})
								}
							}
							fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: moved PATH assignment into managed PATH block", line.lineNum))
							depth = adjustDepthAfter(depth, trimmed)
							continue
						}
					}
				} else if options.MigrateVars && varName != "PATH" {
					parsed, err := parseAssignmentValue(rawVal)
					if err == nil && isVarMungeCandidate(varName, parsed) {
						entries := entriesFromParsed(cleanFile, line.lineNum, "user", "assignment", varName, parsed, conditional, environment, exists)
						if len(entries) > 0 {
							if conditional {
								for _, e := range entries {
									rewritten = append(rewritten, sourceLine{text: fmt.Sprintf("%svarmunge %s %s %s", indent, varName, e.Action, e.Formatted), ending: eol})
								}
								fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: rewrote conditional %s assignment in place to varmunge", line.lineNum, varName))
							} else {
								for _, e := range entries {
									key := e.Resolved
									if !e.Expandable {
										key = e.Raw
									}
									dedupKey := varName + "=" + key
									if !varSeen[dedupKey] {
										varSeen[dedupKey] = true
										varCalls = append(varCalls, consolidatedCall{varName: varName, action: e.Action, arg: e.Formatted, key: dedupKey})
									}
								}
								fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("line %d: moved %s assignment into managed vars block", line.lineNum, varName))
							}
							depth = adjustDepthAfter(depth, trimmed)
							continue
						}
					}
				}
			}

			rewritten = append(rewritten, line)
			depth = adjustDepthAfter(depth, trimmed)
		}

		fileContents[cleanFile] = renderLines(rewritten)
	}

	plan := MigratePlan{
		PrimaryFile: primary,
		Skipped:     skipped,
	}

	for _, file := range options.UserFiles {
		cleanFile := filepath.Clean(file)
		raw, _ := os.ReadFile(cleanFile)
		original := string(raw)
		bodyLines := splitLines(fileContents[cleanFile])
		eol := detectLineEnding(splitLines(original))
		if eol == "" {
			eol = "\n"
		}

		var extraBlocks []sourceLine
		if cleanFile == primary {
			if options.MigratePath && len(pathCalls) > 0 {
				extraBlocks = append(extraBlocks, sourceLine{text: pathBlockBegin, ending: eol})
				for _, c := range pathCalls {
					extraBlocks = append(extraBlocks, sourceLine{text: fmt.Sprintf("pathmunge %s %s", c.action, c.arg), ending: eol})
				}
				extraBlocks = append(extraBlocks, sourceLine{text: pathBlockEnd, ending: eol})
				fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("wrote managed PATH block (%d entries)", len(pathCalls)))
			}
			if options.MigrateVars && len(varCalls) > 0 {
				if len(extraBlocks) > 0 {
					extraBlocks = append(extraBlocks, sourceLine{text: "", ending: eol})
				}
				extraBlocks = append(extraBlocks, sourceLine{text: varsBlockBegin, ending: eol})
				for _, c := range varCalls {
					extraBlocks = append(extraBlocks, sourceLine{text: fmt.Sprintf("varmunge %s %s %s", c.varName, c.action, c.arg), ending: eol})
				}
				extraBlocks = append(extraBlocks, sourceLine{text: varsBlockEnd, ending: eol})
				fileSummaries[cleanFile] = append(fileSummaries[cleanFile], fmt.Sprintf("wrote managed vars block (%d entries)", len(varCalls)))
			}
		}

		if len(fileSummaries[cleanFile]) == 0 && len(extraBlocks) == 0 {
			continue
		}

		combined := make([]sourceLine, 0, len(extraBlocks)+len(bodyLines)+1)
		if len(extraBlocks) > 0 {
			combined = append(combined, extraBlocks...)
			if len(bodyLines) > 0 && strings.TrimSpace(bodyLines[0].text) != "" {
				combined = append(combined, sourceLine{text: "", ending: eol})
			}
		}
		combined = append(combined, bodyLines...)

		updated := renderLines(insertManagedBlock(combined, options.Options, eol))
		if updated == original {
			continue
		}
		plan.Files = append(plan.Files, FilePlan{
			Path:      cleanFile,
			Original:  original,
			Updated:   updated,
			Mode:      fileModes[cleanFile],
			Summaries: fileSummaries[cleanFile],
		})
	}

	return plan, nil
}

func stripCustomBlock(lines []sourceLine, begin, end string) []sourceLine {
	out := make([]sourceLine, 0, len(lines))
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line.text)
		if trimmed == begin {
			inBlock = true
			continue
		}
		if trimmed == end {
			inBlock = false
			continue
		}
		if !inBlock {
			out = append(out, line)
		}
	}
	return out
}
