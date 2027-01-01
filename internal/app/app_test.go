package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/averyfreeman/ansipath/internal/app"
)

const testPalette = `{
  "palette": ["R", "G"],
  "reset": "RESET",
  "yellow_bold": "YELLOW",
  "dim_red": "DIMRED"
}`

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"palettes/catppuccin_mocha.json": {Data: []byte(testPalette)},
		"palettes/dracula.json":          {Data: []byte(testPalette)},
		"shell_helpers/varmunge.sh":      {Data: []byte("varmunge() { :; }\n")},
		"shell_helpers/pathmunge.sh":     {Data: []byte("pathmunge() { :; }\n")},
		"shell_helpers/whichfunc.sh":     {Data: []byte("which() { :; }\n")},
		"man/man1/ansipath.1":            {Data: []byte(".Dd December 31, 2026\n.Dt ANSIPATH 1\n.Os\n")},
	}
}

func TestRunInstallCopiesBinaryAssetsAndUpdatesExistingProfile(t *testing.T) {
	home := t.TempDir()
	prefix := filepath.Join(t.TempDir(), "prefix")
	profile := filepath.Join(home, ".bashrc")
	if err := os.WriteFile(profile, []byte("export PATH=\"/one:$PATH\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("PATH", "/usr/bin")
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"install", "--prefix", prefix}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(prefix, "bin", "ansipath")); err != nil {
		t.Fatalf("installed binary missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(prefix, "share", "man", "man1", "ansipath.1")); err != nil {
		t.Fatalf("installed manpage missing: %v", err)
	}
	profileData, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(profileData), "ansipath shell helpers") {
		t.Fatalf("profile was not updated:\n%s", profileData)
	}
}

func TestRunRemoveDupesAppliesAndKeepsChangesOnN(t *testing.T) {
	home := t.TempDir()
	profile := filepath.Join(home, ".bashrc")
	live := filepath.Join(home, "live")
	if err := os.Mkdir(live, 0o755); err != nil {
		t.Fatal(err)
	}
	original := "export PATH=\"" + live + ":" + live + ":" + filepath.Join(home, "missing") + "\"\n"
	if err := os.WriteFile(profile, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("PATH", live)
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"remove-dupes", "--files"}, strings.NewReader("N\n"), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "removed duplicate") || !strings.Contains(stdout.String(), "removed dead") || !strings.Contains(stdout.String(), "Undo? N/y") {
		t.Fatalf("missing audit or prompt: %q", stdout.String())
	}
	updated, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if string(updated) == original {
		t.Fatal("profile was not changed")
	}
}

func TestRunRemoveDupesRestoresChangesOnY(t *testing.T) {
	home := t.TempDir()
	profile := filepath.Join(home, ".zshrc")
	live := filepath.Join(home, "live")
	if err := os.Mkdir(live, 0o755); err != nil {
		t.Fatal(err)
	}
	original := "PATH=\"" + live + ":" + live + "\"\n"
	if err := os.WriteFile(profile, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	t.Setenv("PATH", live)
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"remove-dupes", "--files"}, strings.NewReader("y\n"), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	restored, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != original {
		t.Fatalf("profile was not restored: %q", restored)
	}
}

func TestRunRemoveDupesEnvEmitsSourceableCleanupAndCopiesExport(t *testing.T) {
	home := t.TempDir()
	live := filepath.Join(home, "live")
	clipboardDir := filepath.Join(home, "clipboard")
	capture := filepath.Join(home, "captured")
	dead := filepath.Join(home, "missing")
	for _, directory := range []string{live, clipboardDir} {
		if err := os.Mkdir(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pbcopy := filepath.Join(clipboardDir, "pbcopy")
	script := "#!/bin/sh\n: > \"$ANSIPATH_CLIPBOARD_CAPTURE\"\nwhile IFS= read -r line || [ -n \"$line\" ]; do\n  printf '%s\\n' \"$line\" >> \"$ANSIPATH_CLIPBOARD_CAPTURE\"\ndone\n"
	if err := os.WriteFile(pbcopy, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{live, live, dead, dead, clipboardDir}, ":"))
	t.Setenv("ANSIPATH_CLIPBOARD_CAPTURE", capture)
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"remove-dupes", "--env"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if strings.Count(output, "pathmunge remove '"+live+"'") != 1 {
		t.Fatalf("duplicate removal count is wrong: %q", output)
	}
	if strings.Count(output, "pathmunge remove '"+dead+"'") != 2 {
		t.Fatalf("dead removal count is wrong: %q", output)
	}
	if !strings.Contains(output, "# changed: env PATH removed duplicate") ||
		!strings.Contains(output, "# changed: env PATH removed dead") {
		t.Fatalf("sourceable audit comments missing: %q", output)
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	wantExport := "export PATH='" + live + ":" + clipboardDir + "'"
	if lines[len(lines)-1] != wantExport {
		t.Fatalf("final export = %q, want %q", lines[len(lines)-1], wantExport)
	}
	copied, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("read clipboard capture: %v", err)
	}
	if string(copied) != wantExport+"\n" {
		t.Fatalf("clipboard content = %q, want %q", copied, wantExport+"\n")
	}
}

func TestRunRendersPathFromEnvironment(t *testing.T) {
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("HOME", t.TempDir())
	var stdout, stderr bytes.Buffer

	code := app.Run(nil, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "usr") || !strings.Contains(stdout.String(), "bin") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}

func TestRunHelpDocumentsCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := app.Run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("Run exit code = %d, stderr = %q", code, stderr.String())
	}
	for _, want := range []string{"ansipath install", "ansipath palette", "ansipath remove-dupes", "ansipath prepend", "ansipath varmunge", "ansipath man-locate"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help missing %q: %s", want, stdout.String())
		}
	}
}

func TestPaletteSelectionPersists(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", "/usr/bin")
	var stdout, stderr bytes.Buffer
	if code := app.Run([]string{"palette", "dracula"}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("palette set exit code = %d, stderr = %q", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := app.Run([]string{"palette", "list"}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("palette list exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "* dracula") {
		t.Fatalf("active palette missing: %q", stdout.String())
	}
}

func TestRenderHonorsNoColorAndAvoidsDoubleErrorPrefix(t *testing.T) {
	home := t.TempDir()
	liveDir := filepath.Join(home, "bin")
	if err := os.Mkdir(liveDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("NO_COLOR", "1")
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{liveDir}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("NO_COLOR exit code = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "RESET") {
		t.Fatalf("NO_COLOR did not suppress palette sequences: %q", stdout.String())
	}
	if strings.TrimSpace(stdout.String()) != liveDir {
		t.Fatalf("unexpected NO_COLOR output: %q, want %q", stdout.String(), liveDir)
	}

	stdout.Reset()
	stderr.Reset()
	code = app.Run([]string{""}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 1 {
		t.Fatalf("empty PATH exit code = %d, want 1", code)
	}
	if strings.Contains(stderr.String(), "Error: Error:") {
		t.Fatalf("doubled Error prefix: %q", stderr.String())
	}
}

func TestRunRemoveDupesEnvNoCopySkipsClipboard(t *testing.T) {
	home := t.TempDir()
	live := filepath.Join(home, "live")
	clipboardDir := filepath.Join(home, "clipboard")
	capture := filepath.Join(home, "captured")
	for _, directory := range []string{live, clipboardDir} {
		if err := os.Mkdir(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pbcopy := filepath.Join(clipboardDir, "pbcopy")
	script := "#!/bin/sh\n: > \"$ANSIPATH_CLIPBOARD_CAPTURE\"\nwhile IFS= read -r line || [ -n \"$line\" ]; do\n  printf '%s\\n' \"$line\" >> \"$ANSIPATH_CLIPBOARD_CAPTURE\"\ndone\n"
	if err := os.WriteFile(pbcopy, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{live, live, clipboardDir}, ":"))
	t.Setenv("ANSIPATH_CLIPBOARD_CAPTURE", capture)
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"remove-dupes", "--env", "--no-copy"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(capture); !os.IsNotExist(err) {
		t.Fatalf("clipboard should not have been invoked with --no-copy")
	}
	if strings.Contains(stdout.String(), "# ansipath: copied") || strings.Contains(stdout.String(), "# ansipath: clipboard") {
		t.Fatalf("clipboard comment should not appear with --no-copy: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = app.Run([]string{"remove-dupes", "--files", "--no-copy"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 1 || !strings.Contains(stderr.String(), "--no-copy cannot be used with --files alone") {
		t.Fatalf("--no-copy with --files = (%d, %q)", code, stderr.String())
	}
}

func TestRunRemoveDupesDefaultsToLiveEnvironmentInV040(t *testing.T) {
	home := t.TempDir()
	live := filepath.Join(home, "live")
	if err := os.Mkdir(live, 0o755); err != nil {
		t.Fatal(err)
	}
	dead := filepath.Join(home, "missing")
	t.Setenv("PATH", live+":"+live+":"+dead)
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"remove-dupes", "--no-copy"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "export PATH='"+live+"'") {
		t.Fatalf("bare remove-dupes did not emit live PATH cleanup: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = app.Run([]string{"remove-dupes", "--no-copy", "--_shim"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("shim exit code = %d, stderr = %q", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "export PATH='"+live+"'" {
		t.Fatalf("shim stdout = %q, want only export line", stdout.String())
	}
	if !strings.Contains(stderr.String(), "changed: env PATH removed duplicate") {
		t.Fatalf("shim stderr missing audit summary: %q", stderr.String())
	}
}

func TestRunPrependAppendRemoveAndVarMunge(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	t.Setenv("PATH", dir1)
	var stdout, stderr bytes.Buffer

	if code := app.Run([]string{"prepend", dir2}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("prepend code = %d, stderr = %q", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "export PATH='"+dir2+":"+dir1+"'" {
		t.Fatalf("prepend stdout = %q", stdout.String())
	}

	stdout.Reset()
	if code := app.Run([]string{"append", dir1}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 3 {
		t.Fatalf("duplicate append code = %d, want 3", code)
	}

	stdout.Reset()
	t.Setenv("MANPATH", dir1+":"+dir2)
	if code := app.Run([]string{"varmunge", "MANPATH", "remove", dir1}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 4 {
		t.Fatalf("varmunge remove code = %d, want 4", code)
	}
	if strings.TrimSpace(stdout.String()) != "export MANPATH='"+dir2+"'" {
		t.Fatalf("varmunge remove stdout = %q", stdout.String())
	}

	if code := app.Run([]string{"varmunge", "BAD;VAR", "append", dir1}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 1 {
		t.Fatalf("invalid identifier code = %d, want 1", code)
	}
}

func TestRunManLocateFindsInstalledManPage(t *testing.T) {
	dataHome := t.TempDir()
	manFile := filepath.Join(dataHome, "man", "man1", "ansipath.1")
	if err := os.MkdirAll(filepath.Dir(manFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manFile, []byte(".Dd December 31, 2026\n.Dt ANSIPATH 1\n.Os\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("HOME", t.TempDir())
	var stdout, stderr bytes.Buffer

	code := app.Run([]string{"man-locate"}, strings.NewReader(""), &stdout, &stderr, testAssets())
	if code != 0 {
		t.Fatalf("man-locate code = %d, stderr = %q", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != manFile {
		t.Fatalf("man-locate = %q, want %q", strings.TrimSpace(stdout.String()), manFile)
	}
}

func TestRunAuditAndMigrateInteractiveConfirmation(t *testing.T) {
	home := t.TempDir()
	zshrc := filepath.Join(home, ".zshrc")
	orig := "export PATH=\"/opt/x:/opt/x:$PATH\"\nexport MANPATH=\"$HOME/.local/share/man:$MANPATH\"\n"
	if err := os.WriteFile(zshrc, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	var stdout, stderr bytes.Buffer

	if code := app.Run([]string{"audit"}, strings.NewReader(""), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("audit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "/opt/x") || !strings.Contains(stdout.String(), "MANPATH") {
		t.Fatalf("audit output missing findings: %q", stdout.String())
	}

	// Default N must not modify files.
	stdout.Reset()
	stderr.Reset()
	if code := app.Run([]string{"migrate", "--all"}, strings.NewReader("\n"), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("migrate N code = %d, stderr = %q", code, stderr.String())
	}
	afterNo, _ := os.ReadFile(zshrc)
	if string(afterNo) != orig {
		t.Fatalf("migrate with default N modified file:\n%s", afterNo)
	}

	// Answering y applies managed PATH and vars blocks.
	stdout.Reset()
	stderr.Reset()
	if code := app.Run([]string{"migrate", "--all"}, strings.NewReader("y\n"), &stdout, &stderr, testAssets()); code != 0 {
		t.Fatalf("migrate y code = %d, stderr = %q", code, stderr.String())
	}
	afterYes, _ := os.ReadFile(zshrc)
	if !strings.Contains(string(afterYes), "# >>> ansipath managed PATH >>>") ||
		!strings.Contains(string(afterYes), "# >>> ansipath managed vars >>>") {
		t.Fatalf("migrate y did not write managed blocks:\n%s", afterYes)
	}
}
