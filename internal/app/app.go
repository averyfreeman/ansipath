// Package app implements CLI dispatch, palette state selection, shell-init
// installation, and duplicate/dead PATH cleanup commands for ansipath.
package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/averyfreeman/ansipath/internal/install"
	"github.com/averyfreeman/ansipath/internal/palette"
	"github.com/averyfreeman/ansipath/internal/pathview"
	"github.com/averyfreeman/ansipath/internal/shellinit"
	"github.com/averyfreeman/ansipath/internal/xdg"
)

// Version is the semantic version reported by `ansipath --version`.
const Version = "0.4.1"

type originalFile struct {
	name string
	data []byte
	mode os.FileMode
}

// Run dispatches one ansipath CLI invocation and returns its process exit code.
//
// Breaking change in v0.4.0 (from v0.3.0): bare `ansipath remove-dupes` now
// cleans the live shell $PATH (applied directly when the ansipath() shell shim
// is sourced, or emitting sourceable commands otherwise). Shell-init file
// cleanup moved to `ansipath remove-dupes --files` (and `--all` runs both).
func Run(args []string, in io.Reader, out, errOut io.Writer, assets fs.FS) int {
	if len(args) == 0 {
		return render(args, out, errOut, assets)
	}

	switch args[0] {
	case "--help", "-h":
		_, _ = io.WriteString(out, helpText)
		return 0
	case "--version":
		_, _ = fmt.Fprintln(out, Version)
		return 0
	case "install":
		return runInstall(args[1:], out, errOut, assets)
	case "palette":
		return runPalette(args[1:], in, out, errOut, assets)
	case "remove-dupes":
		return runRemoveDupes(args[1:], in, out, errOut)
	case "prepend", "append", "remove":
		return runPathMungeSubcommand(args[0], args[1:], out, errOut)
	case "varmunge":
		return runVarMungeSubcommand(args[1:], out, errOut)
	case "man-locate":
		return runManLocate(args[1:], out, errOut)
	case "audit":
		return runAudit(args[1:], out, errOut)
	case "migrate":
		return runMigrate(args[1:], in, out, errOut)
	default:
		if strings.HasPrefix(args[0], "-") {
			return fail(errOut, "unknown option %q", args[0])
		}
		return render(args, out, errOut, assets)
	}
}

// runRemoveDupes executes live-environment and/or shell-init PATH cleanup.
//
// Breaking change in v0.4.0 (from v0.3.0): bare `remove-dupes` defaults to
// live environment cleanup (`--env` is kept as an explicit alias); shell-init
// file editing now requires `--files` (or `--all` for both files and live env).
func runRemoveDupes(args []string, in io.Reader, out, errOut io.Writer) int {
	filesMode := false
	envMode := false
	allMode := false
	noCopy := false
	shimMode := false
	for _, arg := range args {
		switch arg {
		case "--files":
			filesMode = true
		case "--env":
			envMode = true
		case "--all":
			allMode = true
		case "--no-copy":
			noCopy = true
		case "--_shim":
			shimMode = true
		case "--help", "-h":
			_, _ = io.WriteString(out, "Usage: ansipath remove-dupes [--env | --files | --all] [--no-copy]\n")
			return 0
		default:
			return fail(errOut, "unknown remove-dupes option %q", arg)
		}
	}

	if allMode {
		filesMode = true
		envMode = true
	}
	if !filesMode && !envMode {
		// v0.4.0 breaking default: clean the live shell PATH unless --files is requested.
		envMode = true
	}
	if noCopy && filesMode && !envMode {
		return fail(errOut, "--no-copy cannot be used with --files alone")
	}

	if filesMode {
		if code := runFileCleanup(in, out, errOut); code != 0 {
			return code
		}
	}
	if envMode {
		return runEnvironmentCleanup(out, errOut, noCopy, shimMode)
	}
	return 0
}

func runFileCleanup(in io.Reader, out, errOut io.Writer) int {

	environment := shellinit.EnvironmentMap(os.Environ())
	target, err := install.ResolveTarget(install.ResolveOptions{
		Environment:  environment,
		EffectiveUID: os.Geteuid(),
		LookupUser:   lookupUser,
	})
	if err != nil {
		return fail(errOut, "%v", err)
	}
	if len(target.Profiles) == 0 {
		return fail(errOut, "no existing supported shell init file found")
	}

	targetEnv := install.EnvForTarget(environment, target)
	originals := make([]originalFile, 0)
	for _, profile := range target.Profiles {
		original, err := os.ReadFile(profile)
		if err != nil {
			_ = restoreOriginals(originals, target.Owner)
			return fail(errOut, "read profile %q: %v", profile, err)
		}
		info, err := os.Stat(profile)
		if err != nil {
			_ = restoreOriginals(originals, target.Owner)
			return fail(errOut, "stat profile %q: %v", profile, err)
		}
		cleaned, changes, err := shellinit.Clean(string(original), shellinit.CleanOptions{
			Options: shellinit.Options{
				DataDir:     target.DataDir,
				BinaryPath:  target.BinaryPath,
				Environment: targetEnv,
			},
		})
		if err != nil {
			_ = restoreOriginals(originals, target.Owner)
			return fail(errOut, "clean profile %q: %v", profile, err)
		}
		if len(changes) == 0 || cleaned == string(original) {
			continue
		}
		if err := install.WriteAtomic(profile, []byte(cleaned), info.Mode().Perm(), target.Owner); err != nil {
			_ = restoreOriginals(originals, target.Owner)
			return fail(errOut, "write profile %q: %v", profile, err)
		}
		originals = append(originals, originalFile{name: profile, data: original, mode: info.Mode().Perm()})
		for _, change := range changes {
			_, _ = fmt.Fprintf(out, "changed: %s:%d: removed %s %s\n", profile, change.Line, change.Reason, change.Path)
		}
	}

	if len(originals) == 0 {
		_, _ = io.WriteString(out, "No duplicate or dead PATH entries found.\n")
		return 0
	}
	_, _ = io.WriteString(out, "Undo? N/y ")
	answer, readErr := readUndoResponse(in)
	_, _ = io.WriteString(out, "\n")
	if errors.Is(readErr, errInterrupted) {
		if err := restoreOriginals(originals, target.Owner); err != nil {
			return fail(errOut, "undo changes after interrupt: %v", err)
		}
		for _, original := range originals {
			_, _ = fmt.Fprintf(out, "interrupted: restored %s\n", original.name)
		}
		return 130
	}
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return fail(errOut, "read undo response: %v", readErr)
	}
	if answer {
		if err := restoreOriginals(originals, target.Owner); err != nil {
			return fail(errOut, "undo changes: %v", err)
		}
		for _, original := range originals {
			_, _ = fmt.Fprintf(out, "undo: restored %s\n", original.name)
		}
	}
	return 0
}

func restoreOriginals(files []originalFile, owner *install.Owner) error {
	for _, file := range files {
		if err := install.WriteAtomic(file.name, file.data, file.mode, owner); err != nil {
			return err
		}
	}
	return nil
}

func runInstall(args []string, out, errOut io.Writer, assets fs.FS) int {
	prefix := ""
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--help", "-h":
			_, _ = io.WriteString(out, "Usage: ansipath install [--prefix DIR]\n")
			return 0
		case "--prefix":
			if index+1 >= len(args) {
				return fail(errOut, "--prefix requires a directory")
			}
			prefix = args[index+1]
			index++
		default:
			return fail(errOut, "unknown install option %q", args[index])
		}
	}

	environment := shellinit.EnvironmentMap(os.Environ())
	target, err := install.ResolveTarget(install.ResolveOptions{
		Environment:  environment,
		EffectiveUID: os.Geteuid(),
		Prefix:       prefix,
		LookupUser:   lookupUser,
	})
	if err != nil {
		return fail(errOut, "%v", err)
	}
	if NoScriptsBuild {
		target.Profiles = nil
	}
	source, err := os.Executable()
	if err != nil {
		return fail(errOut, "resolve executable: %v", err)
	}
	result, err := install.Install(source, target, assets, environment)
	if err != nil {
		return fail(errOut, "%v", err)
	}
	_, _ = fmt.Fprintf(out, "Installed ansipath at %s\n", target.BinaryPath)
	for _, filename := range result.Changed {
		_, _ = fmt.Fprintf(out, "changed: %s\n", filename)
	}
	if NoScriptsBuild {
		_, _ = io.WriteString(out, "Built with -tags noscripts: skipped shell helpers and profile edits.\n")
	} else if len(target.Profiles) > 0 {
		_, _ = fmt.Fprintf(out, "Reload your shell or source %s\n", target.Profiles[0])
	} else {
		_, _ = io.WriteString(out, "No existing supported shell init file was modified.\n")
	}
	return 0
}

func lookupUser(name string) (install.User, error) {
	account, err := user.Lookup(name)
	if err != nil {
		return install.User{}, err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return install.User{}, fmt.Errorf("parse UID for %q: %w", name, err)
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return install.User{}, fmt.Errorf("parse GID for %q: %w", name, err)
	}
	return install.User{Home: account.HomeDir, UID: uid, GID: gid}, nil
}

func render(args []string, out, errOut io.Writer, assets fs.FS) int {
	if len(args) > 1 {
		return fail(errOut, "expected at most one PATH argument")
	}
	style := pathview.Style{Palette: []string{""}}
	if !MonochromeBuild && os.Getenv("NO_COLOR") == "" {
		catalog, err := loadPaletteCatalog(assets)
		if err != nil {
			return fail(errOut, "%v", err)
		}
		_, definition, err := selectedPalette(catalog, errOut)
		if err != nil {
			return fail(errOut, "%v", err)
		}
		style = pathview.Style{
			Palette:    definition.Colors,
			Reset:      definition.Reset,
			YellowBold: definition.YellowBold,
			DimRed:     definition.DimRed,
		}
	}

	pathSource := os.Getenv("PATH")
	if len(args) == 1 {
		pathSource = args[0]
	}
	output, err := pathview.Render(pathSource, style, nil)
	if err != nil {
		return fail(errOut, "%v", err)
	}
	_, _ = io.WriteString(out, output)
	return 0
}

func loadPaletteCatalog(assets fs.FS) (palette.Catalog, error) {
	customDir := ""
	if cfgDir, err := xdg.ConfigDir(); err == nil {
		customDir = filepath.Join(cfgDir, "palettes")
	}
	return palette.LoadWithCustom(assets, customDir)
}

func runPalette(args []string, in io.Reader, out, errOut io.Writer, assets fs.FS) int {
	if MonochromeBuild {
		return fail(errOut, "built with -tags monochrome: palettes are disabled")
	}
	catalog, err := loadPaletteCatalog(assets)
	if err != nil {
		return fail(errOut, "%v", err)
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "switch" || args[0] == "pick")) {
		active, _, err := selectedPalette(catalog, errOut)
		if err != nil {
			return fail(errOut, "%v", err)
		}
		chosen, saved, err := runPalettePicker(in, out, errOut, catalog, active, os.Getenv("PATH"))
		if err != nil {
			return fail(errOut, "%v", err)
		}
		if !saved {
			return 0
		}
		stateDir, err := xdg.StateDir()
		if err != nil {
			return fail(errOut, "%v", err)
		}
		if err := saveSelection(filepath.Join(stateDir, "palette"), chosen); err != nil {
			return fail(errOut, "%v", err)
		}
		_, _ = fmt.Fprintf(out, "palette: %s\n", chosen)
		return 0
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, _ = io.WriteString(out, "Usage: ansipath palette [list | switch | NAME]\n")
		return 0
	}
	if len(args) == 1 && args[0] == "list" {
		active, _, err := selectedPalette(catalog, errOut)
		if err != nil {
			return fail(errOut, "%v", err)
		}
		for _, name := range catalog.Names() {
			prefix := "  "
			if name == active {
				prefix = "* "
			}
			_, _ = fmt.Fprintf(out, "%s%s\n", prefix, name)
		}
		return 0
	}
	if len(args) != 1 {
		return fail(errOut, "usage: ansipath palette [list | switch | NAME]")
	}
	if _, err := catalog.Get(args[0]); err != nil {
		return fail(errOut, "%v", err)
	}
	stateDir, err := xdg.StateDir()
	if err != nil {
		return fail(errOut, "%v", err)
	}
	if err := saveSelection(filepath.Join(stateDir, "palette"), args[0]); err != nil {
		return fail(errOut, "%v", err)
	}
	_, _ = fmt.Fprintf(out, "palette: %s\n", args[0])
	return 0
}

func selectedPalette(catalog palette.Catalog, errOut io.Writer) (string, palette.Definition, error) {
	name := palette.DefaultName
	stateDir, err := xdg.StateDir()
	if err != nil {
		return "", palette.Definition{}, err
	}
	data, err := os.ReadFile(filepath.Join(stateDir, "palette"))
	switch {
	case err == nil:
		candidate := strings.TrimSpace(string(data))
		if candidate != "" {
			if _, getErr := catalog.Get(candidate); getErr == nil {
				name = candidate
			} else {
				_, _ = fmt.Fprintf(errOut, "Warning: ignoring invalid palette state %q\n", candidate)
			}
		}
	case errors.Is(err, os.ErrNotExist):
		// The default is used until the user selects a palette.
	default:
		return "", palette.Definition{}, fmt.Errorf("read palette state: %w", err)
	}
	definition, err := catalog.Get(name)
	if err != nil {
		return "", palette.Definition{}, fmt.Errorf("resolve palette: %w", err)
	}
	return name, definition, nil
}

func saveSelection(filename, name string) error {
	if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	if err := install.WriteAtomic(filename, []byte(name+"\n"), 0o600, nil); err != nil {
		return fmt.Errorf("commit palette state: %w", err)
	}
	return nil
}

func fail(errOut io.Writer, format string, args ...any) int {
	_, _ = fmt.Fprintf(errOut, "Error: "+format+"\n", args...)
	return 1
}

const helpText = `ansipath - colorized PATH diagnostics

Usage:
  ansipath [PATH]
  ansipath prepend DIR
  ansipath append DIR
  ansipath remove DIR
  ansipath varmunge VAR <prepend|append|remove> DIR
  ansipath remove-dupes [--env | --files | --all] [--no-copy]
  ansipath palette [list | switch | NAME]
  ansipath audit
  ansipath migrate [--path | --vars | --all] [--yes]
  ansipath install [--prefix DIR]
  ansipath man-locate [--verbose]

With no command, ansipath renders the current PATH. A positional PATH
argument renders that value instead. Set NO_COLOR to a non-empty value to
disable ANSI color escape sequences.

When the managed shell helper block is sourced, prepend/append/remove,
varmunge, and remove-dupes mutate the active shell directly without manual eval.
Use remove-dupes --files to prune shell-init files (with Undo? N/y), or --all
for both files and the live shell.
`
