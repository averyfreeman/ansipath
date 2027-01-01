// Package install resolves installation targets and performs atomic, symlink-safe
// installation of the ansipath binary, POSIX shell helpers, and rewritten rc files.
package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/averyfreeman/ansipath/internal/shellinit"
	"github.com/averyfreeman/ansipath/internal/xdg"
)

// User describes the resolved account metadata for a target user.
type User struct {
	Home string
	UID  int
	GID  int
}

// ResolveOptions configures how ResolveTarget determines installation destinations.
type ResolveOptions struct {
	Environment  map[string]string
	EffectiveUID int
	LookupUser   func(string) (User, error)
	Prefix       string
}

// Owner identifies a Unix UID/GID pair applied to user-owned files created under sudo.
type Owner struct {
	UID int
	GID int
}

// Target holds the resolved filesystem destinations and ownership for an installation.
type Target struct {
	Home       string
	Shell      string
	Prefix     string
	BinaryPath string
	ManPath    string
	DataDir    string
	Profiles   []string
	Owner      *Owner
}

// Result reports every filesystem path modified by Install.
type Result struct {
	Changed []string
}

// ResolveTarget determines installation paths, helper directory, shell profiles,
// and file ownership for the current user or invoking SUDO_USER.
func ResolveTarget(options ResolveOptions) (Target, error) {
	environment := options.Environment
	if environment == nil {
		environment = shellinit.EnvironmentMap(os.Environ())
	}
	if options.LookupUser == nil {
		options.LookupUser = func(name string) (User, error) {
			return User{}, fmt.Errorf("lookup for %q is unavailable", name)
		}
	}

	target := Target{}
	if options.EffectiveUID == 0 && environment["SUDO_USER"] != "" {
		if home := environment["SUDO_USER_HOME"]; home != "" {
			target.Home = filepath.Clean(home)
		} else {
			user, err := options.LookupUser(environment["SUDO_USER"])
			if err != nil {
				return Target{}, fmt.Errorf("resolve SUDO_USER home: %w", err)
			}
			target.Home = filepath.Clean(user.Home)
			target.Owner = &Owner{UID: user.UID, GID: user.GID}
		}
		target.Shell = firstNonEmpty(environment["SUDO_USER_SHELL"], environment["SHELL"])
		if target.Owner == nil {
			if uid, uidErr := strconv.Atoi(environment["SUDO_UID"]); uidErr == nil {
				if gid, gidErr := strconv.Atoi(environment["SUDO_GID"]); gidErr == nil {
					target.Owner = &Owner{UID: uid, GID: gid}
				}
			}
		}
	} else {
		target.Home = filepath.Clean(firstNonEmpty(environment["HOME"], os.Getenv("HOME")))
		target.Shell = environment["SHELL"]
	}
	if target.Home == "." || target.Home == "" {
		return Target{}, fmt.Errorf("HOME is not set")
	}
	if target.Shell == "" {
		return Target{}, fmt.Errorf("SHELL is not set")
	}

	target.Prefix = options.Prefix
	if target.Prefix == "" {
		if options.EffectiveUID == 0 {
			target.Prefix = "/usr"
		} else {
			target.Prefix = filepath.Join(target.Home, ".local")
		}
	}
	target.Prefix = filepath.Clean(target.Prefix)
	target.BinaryPath = filepath.Join(target.Prefix, "bin", "ansipath")
	target.ManPath = filepath.Join(target.Prefix, "share", "man", "man1", "ansipath.1")

	dataHome := ""
	if options.EffectiveUID == 0 && environment["SUDO_USER"] != "" {
		dataHome = environment["SUDO_USER_XDG_DATA_HOME"]
	} else {
		dataHome = environment["XDG_DATA_HOME"]
	}
	target.DataDir = filepath.Join(xdg.DataDirFor(target.Home, dataHome), "shell_helpers")
	target.Profiles = existingProfiles(target.Home, target.Shell)
	return target, nil
}

// EnvForTarget returns a cloned environment map whose HOME matches target.Home,
// preventing sudo invocations from expanding user profiles against /root.
func EnvForTarget(environment map[string]string, target Target) map[string]string {
	cloned := make(map[string]string, len(environment)+1)
	for k, v := range environment {
		cloned[k] = v
	}
	if target.Home != "" {
		cloned["HOME"] = target.Home
	}
	return cloned
}

// Install copies the ansipath binary, installs the embedded manual page and
// POSIX shell helpers, and rewrites existing supported shell init files for target.
func Install(source string, target Target, assets fs.FS, environment map[string]string) (Result, error) {
	if _, err := os.Stat(source); err != nil {
		return Result{}, fmt.Errorf("read executable: %w", err)
	}
	result := Result{Changed: make([]string, 0)}
	if !samePath(source, target.BinaryPath) {
		data, err := os.ReadFile(source)
		if err != nil {
			return Result{}, fmt.Errorf("read executable: %w", err)
		}
		changed, err := writeAtomic(target.BinaryPath, data, 0o755, nil)
		if err != nil {
			return Result{}, fmt.Errorf("install executable: %w", err)
		}
		if changed {
			result.Changed = append(result.Changed, target.BinaryPath)
		}
	}

	if target.ManPath != "" {
		manData, err := fs.ReadFile(assets, "man/man1/ansipath.1")
		if err == nil {
			changed, writeErr := writeAtomic(target.ManPath, manData, 0o644, nil)
			if writeErr != nil {
				return Result{}, fmt.Errorf("install manual page: %w", writeErr)
			}
			if changed {
				result.Changed = append(result.Changed, target.ManPath)
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return Result{}, fmt.Errorf("read manual page: %w", err)
		}
	}

	hasScripts := false
	for _, name := range []string{"varmunge.sh", "pathmunge.sh", "whichfunc.sh"} {
		if _, err := fs.Stat(assets, "shell_helpers/"+name); err == nil {
			hasScripts = true
			break
		}
	}
	if !hasScripts {
		return result, nil
	}

	if err := ensureDirectory(target.DataDir, target.Owner); err != nil {
		return Result{}, fmt.Errorf("prepare helper directory: %w", err)
	}
	for _, name := range []string{"varmunge.sh", "pathmunge.sh", "whichfunc.sh"} {
		data, err := fs.ReadFile(assets, "shell_helpers/"+name)
		if err != nil {
			if name == "varmunge.sh" && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return Result{}, fmt.Errorf("read helper %q: %w", name, err)
		}
		filename := filepath.Join(target.DataDir, name)
		changed, err := writeAtomic(filename, data, 0o644, target.Owner)
		if err != nil {
			return Result{}, fmt.Errorf("install helper %q: %w", name, err)
		}
		if changed {
			result.Changed = append(result.Changed, filename)
		}
	}

	targetEnv := EnvForTarget(environment, target)
	for _, profile := range target.Profiles {
		original, err := os.ReadFile(profile)
		if err != nil {
			return Result{}, fmt.Errorf("read profile %q: %w", profile, err)
		}
		info, err := os.Stat(profile)
		if err != nil {
			return Result{}, fmt.Errorf("stat profile %q: %w", profile, err)
		}
		rewritten, _, err := shellinit.Rewrite(string(original), shellinit.Options{
			DataDir:     target.DataDir,
			BinaryPath:  target.BinaryPath,
			Environment: targetEnv,
		})
		if err != nil {
			return Result{}, fmt.Errorf("rewrite profile %q: %w", profile, err)
		}
		if rewritten == string(original) {
			continue
		}
		changed, err := writeAtomic(profile, []byte(rewritten), info.Mode().Perm(), target.Owner)
		if err != nil {
			return Result{}, fmt.Errorf("write profile %q: %w", profile, err)
		}
		if changed {
			result.Changed = append(result.Changed, profile)
		}
	}
	return result, nil
}

// WriteAtomic writes data to filename atomically while preserving symlinks,
// file permissions, and optional sudo user ownership.
func WriteAtomic(filename string, data []byte, mode os.FileMode, owner *Owner) error {
	_, err := writeAtomic(filename, data, mode, owner)
	return err
}

func existingProfiles(home, shell string) []string {
	base := filepath.Base(shell)
	paths := make([]string, 0, 2)
	interactive := ""
	login := []string{}
	switch base {
	case "bash":
		interactive = ".bashrc"
		login = []string{".bash_profile", ".profile"}
	case "zsh":
		interactive = ".zshrc"
		login = []string{".zprofile", ".profile"}
	default:
		return nil
	}
	if exists(filepath.Join(home, interactive)) {
		paths = append(paths, filepath.Join(home, interactive))
	}
	for _, name := range login {
		filename := filepath.Join(home, name)
		if exists(filename) {
			paths = append(paths, filename)
			break
		}
	}
	return paths
}

func exists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func samePath(left, right string) bool {
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	return leftErr == nil && rightErr == nil && filepath.Clean(leftAbs) == filepath.Clean(rightAbs)
}

func resolveWriteTarget(filename string) (string, error) {
	info, err := os.Lstat(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return filename, nil
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return filename, nil
	}
	resolved, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return "", fmt.Errorf("resolve symlink %q: %w", filename, err)
	}
	return resolved, nil
}

func writeAtomic(filename string, data []byte, mode os.FileMode, owner *Owner) (bool, error) {
	destination, err := resolveWriteTarget(filename)
	if err != nil {
		return false, err
	}
	if existing, err := os.ReadFile(destination); err == nil && string(existing) == string(data) {
		return false, nil
	} else if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if err := ensureDirectory(filepath.Dir(destination), owner); err != nil {
		return false, err
	}
	temporary, err := os.CreateTemp(filepath.Dir(destination), ".ansipath-*")
	if err != nil {
		return false, err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(mode); err != nil {
		_ = temporary.Close()
		return false, err
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return false, err
	}
	if err := temporary.Close(); err != nil {
		return false, err
	}
	if err := os.Rename(temporaryName, destination); err != nil {
		return false, err
	}
	if owner != nil && os.Geteuid() == 0 {
		if err := os.Chown(destination, owner.UID, owner.GID); err != nil {
			return false, err
		}
	}
	return true, nil
}

func missingDirs(directory string) []string {
	clean := filepath.Clean(directory)
	missing := make([]string, 0)
	for current := clean; ; {
		if _, err := os.Stat(current); err == nil {
			break
		}
		missing = append(missing, current)
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	for left, right := 0, len(missing)-1; left < right; left, right = left+1, right-1 {
		missing[left], missing[right] = missing[right], missing[left]
	}
	return missing
}

func ensureDirectory(directory string, owner *Owner) error {
	toCreate := missingDirs(directory)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	if owner != nil && os.Geteuid() == 0 {
		for _, dir := range toCreate {
			if err := os.Chown(dir, owner.UID, owner.GID); err != nil {
				return err
			}
		}
		if len(toCreate) == 0 {
			if err := os.Chown(directory, owner.UID, owner.GID); err != nil {
				return err
			}
		}
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
