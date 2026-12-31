package pathview_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/averyfreeman/ansipath/internal/pathview"
)

func TestRenderReportsColorizedEntriesAndDiagnostics(t *testing.T) {
	style := pathview.Style{
		Palette:    []string{"R", "G"},
		Reset:      "RESET",
		YellowBold: "YELLOW",
		DimRed:     "DIMRED",
	}

	output, err := pathview.Render(
		"/usr/bin:/usr/bin:/missing:/missing",
		style,
		func(path string) bool { return path != "/missing" },
	)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	for _, want := range []string{
		"G/usrR/binRESET",
		"G/missingRESET DIMRED[DEAD LINK]RESET",
		"Duplicate entries detected",
		"/usr/bin (2 times)",
		"Broken paths found",
		"  • /missing (2 times)",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
}

func TestSanitizeWhichFailureOutput(t *testing.T) {
	got := pathview.Sanitize("which: no missingapp in (/usr/bin:/bin)")
	if got != "/usr/bin:/bin" {
		t.Fatalf("Sanitize returned %q", got)
	}
}

func TestRenderRejectsEmptyInput(t *testing.T) {
	if _, err := pathview.Render("", pathview.Style{Palette: []string{"R"}}, nil); err == nil {
		t.Fatal("Render accepted empty input")
	}
}

func TestRenderPreservesRelativePathsAndRoot(t *testing.T) {
	style := pathview.Style{
		Palette:    []string{"R", "G"},
		Reset:      "RESET",
		YellowBold: "YELLOW",
		DimRed:     "DIMRED",
	}
	output, err := pathview.Render(".:bin/tools:/", style, func(string) bool { return true })
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines: %q", len(lines), output)
	}
	if lines[0] != "R.RESET" {
		t.Fatalf("relative dot rendered as %q, want %q", lines[0], "R.RESET")
	}
	if lines[1] != "RbinG/toolsRESET" {
		t.Fatalf("relative nested path rendered as %q, want %q", lines[1], "RbinG/toolsRESET")
	}
	if lines[2] != "R/RESET" {
		t.Fatalf("root path rendered as %q, want %q", lines[2], "R/RESET")
	}
}

func TestRenderFlagsRegularFileAsBroken(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := pathview.Render(dir+":"+file, pathview.Style{
		Palette: []string{""},
	}, nil)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if !strings.Contains(output, file+" [DEAD LINK]") {
		t.Fatalf("regular file was not flagged as broken:\n%s", output)
	}
}

func TestSanitizePreservesUnpairedTrailingParen(t *testing.T) {
	raw := "/mnt/c/Program Files (x86):/usr/bin"
	if got := pathview.Sanitize(raw); got != raw {
		t.Fatalf("Sanitize corrupted path: got %q, want %q", got, raw)
	}
}
