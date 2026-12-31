package install_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/averyfreeman/ansipath/internal/install"
)

func TestResolveTargetUsesSudoUserHomeAndSystemPrefix(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{".bashrc", ".bash_profile"} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(""), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	target, err := install.ResolveTarget(install.ResolveOptions{
		Environment: map[string]string{
			"SUDO_USER":      "avery",
			"SUDO_USER_HOME": home,
			"SHELL":          "/bin/bash",
		},
		EffectiveUID: 0,
		LookupUser: func(string) (install.User, error) {
			t.Fatal("LookupUser should not be called when SUDO_USER_HOME is set")
			return install.User{}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if target.BinaryPath != "/usr/bin/ansipath" {
		t.Fatalf("BinaryPath = %q", target.BinaryPath)
	}
	if target.ManPath != "/usr/share/man/man1/ansipath.1" {
		t.Fatalf("ManPath = %q", target.ManPath)
	}
	if target.DataDir != filepath.Join(home, ".local/share/ansipath/shell_helpers") {
		t.Fatalf("DataDir = %q", target.DataDir)
	}
	if len(target.Profiles) != 2 {
		t.Fatalf("Profiles = %v", target.Profiles)
	}
}

func TestInstallWritesExecutableAssetsAndProfile(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.WriteFile(source, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(root, ".bashrc")
	if err := os.WriteFile(profile, []byte("export PATH=\"/one:$PATH\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := install.Target{
		BinaryPath: filepath.Join(root, "bin", "ansipath"),
		ManPath:    filepath.Join(root, "share", "man", "man1", "ansipath.1"),
		DataDir:    filepath.Join(root, "share", "ansipath"),
		Profiles:   []string{profile},
	}
	assets := fstest.MapFS{
		"shell_helpers/pathmunge.sh": {Data: []byte("pathmunge() { :; }\n")},
		"shell_helpers/whichfunc.sh": {Data: []byte("which() { :; }\n")},
		"man/man1/ansipath.1":        {Data: []byte(".Dd December 31, 2026\n.Dt ANSIPATH 1\n.Os\n")},
	}
	result, err := install.Install(source, target, assets, map[string]string{"PATH": "/usr/bin"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changed) != 5 {
		t.Fatalf("Changed = %v", result.Changed)
	}
	if data, err := os.ReadFile(target.ManPath); err != nil || !strings.Contains(string(data), ".Dt ANSIPATH 1") {
		t.Fatalf("installed manpage = %q, err = %v", data, err)
	}
	if data, err := os.ReadFile(target.BinaryPath); err != nil || string(data) != "binary" {
		t.Fatalf("installed binary = %q, err = %v", data, err)
	}
	profileData, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(profileData), "export PATH=") || !strings.Contains(string(profileData), "pathmunge prepend") {
		t.Fatalf("profile was not rewritten:\n%s", profileData)
	}
}

func TestWriteAtomicPreservesSymlinkTarget(t *testing.T) {
	root := t.TempDir()
	realProfile := filepath.Join(root, "dotfiles", "bashrc")
	if err := os.MkdirAll(filepath.Dir(realProfile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realProfile, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkProfile := filepath.Join(root, ".bashrc")
	if err := os.Symlink(realProfile, linkProfile); err != nil {
		t.Fatal(err)
	}

	if err := install.WriteAtomic(linkProfile, []byte("updated\n"), 0o600, nil); err != nil {
		t.Fatalf("WriteAtomic returned error: %v", err)
	}
	info, err := os.Lstat(linkProfile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink %q was replaced by a regular file", linkProfile)
	}
	got, err := os.ReadFile(realProfile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "updated\n" {
		t.Fatalf("symlink target = %q, want %q", got, "updated\n")
	}
}

func TestEnvForTargetOverridesHomeWithoutMutatingCallerMap(t *testing.T) {
	orig := map[string]string{"HOME": "/root", "SHELL": "/bin/zsh"}
	got := install.EnvForTarget(orig, install.Target{Home: "/home/avery"})
	if got["HOME"] != "/home/avery" {
		t.Fatalf("EnvForTarget HOME = %q, want /home/avery", got["HOME"])
	}
	if orig["HOME"] != "/root" {
		t.Fatalf("caller map was mutated: %#v", orig)
	}
}
