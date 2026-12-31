package shellinit_test

import (
	"strings"
	"testing"

	"github.com/averyfreeman/ansipath/internal/shellinit"
)

func TestRewriteMovesHelperLoadBeforeGeneratedCalls(t *testing.T) {
	input := "export PATH=\"/opt/first:/opt/second:$PATH\"\n"
	got, changes, err := shellinit.Rewrite(input, shellinit.Options{
		DataDir:    "/home/test/.local/share/ansipath",
		BinaryPath: "/home/test/.local/bin/ansipath",
		Environment: map[string]string{
			"PATH": "/usr/bin:/bin",
		},
	})
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("Rewrite returned %d changes, want 1", len(changes))
	}
	if strings.Contains(got, "export PATH=\"") {
		t.Fatalf("original export remains:\n%s", got)
	}
	load := strings.Index(got, "whichfunc.sh")
	firstCall := strings.Index(got, "pathmunge prepend")
	if load < 0 || firstCall < 0 || load > firstCall {
		t.Fatalf("helper load does not precede calls:\n%s", got)
	}
	if !strings.Contains(got, "pathmunge prepend '/opt/second'") ||
		!strings.Contains(got, "pathmunge prepend '/opt/first'") {
		t.Fatalf("prepend calls missing:\n%s", got)
	}
}

func TestRewriteResetsUnanchoredAssignmentsAndAppendsInOrder(t *testing.T) {
	got, _, err := shellinit.Rewrite(`PATH="/one:/two"
`, shellinit.Options{
		DataDir:     "/data/ansipath",
		BinaryPath:  "/bin/ansipath",
		Environment: map[string]string{"PATH": "/existing"},
	})
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if !strings.Contains(got, "PATH=; export PATH") {
		t.Fatalf("missing reset:\n%s", got)
	}
	first := strings.Index(got, "pathmunge append '/one'")
	second := strings.Index(got, "pathmunge append '/two'")
	if first < 0 || second < 0 || first > second {
		t.Fatalf("append order is wrong:\n%s", got)
	}
}

func TestRewriteRecognizesBarePathAnchor(t *testing.T) {
	got, _, err := shellinit.Rewrite(`export PATH="/local:PATH:/extra"
`, shellinit.Options{
		DataDir:     "/data/ansipath",
		BinaryPath:  "/bin/ansipath",
		Environment: map[string]string{"PATH": "/usr/bin"},
	})
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if !strings.Contains(got, "pathmunge prepend '/local'") ||
		!strings.Contains(got, "pathmunge append '/extra'") {
		t.Fatalf("bare PATH anchor was not converted:\n%s", got)
	}
}

func TestRewritePreservesInlineConditionalContext(t *testing.T) {
	got, _, err := shellinit.Rewrite(
		`if [ "$SHELL" = bash ]; then export PATH="/local:$PATH"; fi`+"\n",
		shellinit.Options{
			DataDir:     "/data/ansipath",
			BinaryPath:  "/bin/ansipath",
			Environment: map[string]string{"PATH": "/usr/bin"},
		},
	)
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if strings.Contains(got, "export PATH=\"") ||
		!strings.Contains(got, "if [ \"$SHELL\" = bash ]; then\n") ||
		!strings.Contains(got, "    pathmunge prepend '/local'\nfi") {
		t.Fatalf("inline conditional was not preserved:\n%s", got)
	}
}

func TestRewriteIsIdempotent(t *testing.T) {
	input := "export PATH=\"/one:$PATH\"\n"
	options := shellinit.Options{
		DataDir:     "/data/ansipath",
		BinaryPath:  "/bin/ansipath",
		Environment: map[string]string{"PATH": "/usr/bin"},
	}
	first, _, err := shellinit.Rewrite(input, options)
	if err != nil {
		t.Fatalf("first Rewrite returned error: %v", err)
	}
	second, _, err := shellinit.Rewrite(first, options)
	if err != nil {
		t.Fatalf("second Rewrite returned error: %v", err)
	}
	if first != second {
		t.Fatalf("Rewrite is not idempotent:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

func TestCleanRemovesDuplicateAndDeadLiteralEntries(t *testing.T) {
	input := "export PATH=\"/one:/one:/missing:$PATH\"\n"
	got, changes, err := shellinit.Clean(input, shellinit.CleanOptions{
		Options: shellinit.Options{
			DataDir:     "/data/ansipath",
			BinaryPath:  "/bin/ansipath",
			Environment: map[string]string{"PATH": "/usr/bin"},
		},
		Exists: func(path string) bool { return path == "/one" || path == "/usr/bin" },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 2 {
		t.Fatalf("Clean returned %d changes, want 2: %#v", len(changes), changes)
	}
	if !strings.Contains(got, "pathmunge prepend '/one'") || strings.Contains(got, "/missing") {
		t.Fatalf("cleaned profile is wrong:\n%s", got)
	}
	if changes[0].Reason != "duplicate" || changes[1].Reason != "dead" {
		t.Fatalf("unexpected change reasons: %#v", changes)
	}
}

func TestCleanPreservesInlineConditionalContext(t *testing.T) {
	input := `if [ "$SHELL" = bash ]; then export PATH="/one:/one:$PATH"; fi` + "\n"
	got, changes, err := shellinit.Clean(input, shellinit.CleanOptions{
		Options: shellinit.Options{
			DataDir:     "/data/ansipath",
			BinaryPath:  "/bin/ansipath",
			Environment: map[string]string{"PATH": "/usr/bin"},
		},
		Exists: func(path string) bool { return path == "/one" || path == "/usr/bin" },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 1 || changes[0].Reason != "duplicate" {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if !strings.Contains(got, "if [ \"$SHELL\" = bash ]; then\n") ||
		!strings.Contains(got, "    pathmunge prepend '/one'\nfi") {
		t.Fatalf("inline conditional was not preserved:\n%s", got)
	}
}

func TestCleanPathValueRemovesDuplicatesAndDeadEntries(t *testing.T) {
	got, changes := shellinit.CleanPathValue(
		"/one:/one:/missing:/two",
		func(path string) bool { return path == "/one" || path == "/two" },
	)
	if got != "/one:/two" {
		t.Fatalf("CleanPathValue = %q", got)
	}
	if len(changes) != 2 || changes[0].Reason != "duplicate" || changes[1].Reason != "dead" {
		t.Fatalf("unexpected changes: %#v", changes)
	}
}
func TestCleanPathmungeCalls(t *testing.T) {
	content := "pathmunge append '/tmp/live'\npathmunge append '/tmp/live'\npathmunge prepend '/tmp/dead'\n"
	cleaned, changes, err := shellinit.Clean(content, shellinit.CleanOptions{
		Options: shellinit.Options{DataDir: "/tmp/helpers", BinaryPath: "/tmp/ansipath"},
		Exists:  func(path string) bool { return path == "/tmp/live" },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 2 || changes[0].Reason != "duplicate" || changes[1].Reason != "dead" {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if strings.Count(cleaned, "pathmunge append '/tmp/live'") != 1 {
		t.Fatalf("expected one live pathmunge call, got:\n%s", cleaned)
	}
	if strings.Contains(cleaned, "/tmp/dead") {
		t.Fatalf("dead path remained in cleaned profile:\n%s", cleaned)
	}
}

func TestRewritePreservesShellVariablesAndTildeUnexpanded(t *testing.T) {
	input := "export PATH=\"$CARGO_HOME/bin:~/bin:/opt/static:$PATH\"\n"
	got, _, err := shellinit.Rewrite(input, shellinit.Options{
		DataDir:     "/home/avery/.local/share/ansipath/shell_helpers",
		BinaryPath:  "/home/avery/.local/bin/ansipath",
		Environment: map[string]string{"HOME": "/root"},
	})
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if !strings.Contains(got, `pathmunge prepend "$CARGO_HOME/bin"`) {
		t.Fatalf("unresolved variable was not preserved:\n%s", got)
	}
	if !strings.Contains(got, `pathmunge prepend "$HOME/bin"`) {
		t.Fatalf("tilde was not normalized portably to $HOME:\n%s", got)
	}
	if strings.Contains(got, "/root") || strings.Contains(got, "pathmunge prepend '/bin'") {
		t.Fatalf("variable was corrupted or expanded against /root:\n%s", got)
	}
	if !strings.Contains(got, "pathmunge prepend '/opt/static'") {
		t.Fatalf("static literal path should stay single-quoted:\n%s", got)
	}
}

func TestRewriteSupportsSemicolonExportPATH(t *testing.T) {
	input := "PATH=\"/opt/a:$PATH\"; export PATH\n"
	got, changes, err := shellinit.Rewrite(input, shellinit.Options{
		DataDir:    "/data/ansipath",
		BinaryPath: "/bin/ansipath",
	})
	if err != nil {
		t.Fatalf("Rewrite returned error: %v", err)
	}
	if len(changes) != 1 || !strings.Contains(got, "pathmunge prepend '/opt/a'") {
		t.Fatalf("unexpected rewrite output:\n%s", got)
	}
}

func TestCleanPreservesUnresolvedVariablesAndAvoidsEmptyInlineBlock(t *testing.T) {
	input := strings.Join([]string{
		`export PATH="$UNSET_VAR/bin:$PATH"`,
		`if [ -d /missing ]; then export PATH="/missing:$PATH"; fi`,
	}, "\n") + "\n"
	got, changes, err := shellinit.Clean(input, shellinit.CleanOptions{
		Options: shellinit.Options{
			DataDir:     "/data/ansipath",
			BinaryPath:  "/bin/ansipath",
			Environment: map[string]string{"HOME": "/home/avery"},
		},
		Exists: func(string) bool { return false },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 1 || changes[0].Path != "/missing" || changes[0].Line != 2 {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if !strings.Contains(got, `export PATH="$UNSET_VAR/bin:$PATH"`) {
		t.Fatalf("unresolved variable line should be preserved:\n%s", got)
	}
	if !strings.Contains(got, "if [ -d /missing ]; then\n    :\nfi") {
		t.Fatalf("empty inline conditional missing POSIX no-op:\n%s", got)
	}
}

func TestCleanReportsOriginalLineNumbersAfterManagedBlock(t *testing.T) {
	block := shellinit.ManagedBlock(shellinit.Options{
		DataDir:    "/data/ansipath",
		BinaryPath: "/bin/ansipath",
	})
	input := block + "\npathmunge append '/dead'\n"
	blockLineCount := strings.Count(block, "\n")
	wantLine := blockLineCount + 2

	_, changes, err := shellinit.Clean(input, shellinit.CleanOptions{
		Options: shellinit.Options{
			DataDir:    "/data/ansipath",
			BinaryPath: "/bin/ansipath",
		},
		Exists: func(string) bool { return false },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 1 || changes[0].Line != wantLine {
		t.Fatalf("changes = %#v, want line %d", changes, wantLine)
	}
}

func TestCleanAvoidsEmptyMultilineIfBlock(t *testing.T) {
	input := "if [ -d /dead ]; then\n    pathmunge prepend '/dead'\nfi\n"
	got, changes, err := shellinit.Clean(input, shellinit.CleanOptions{
		Options: shellinit.Options{
			DataDir:    "/data/ansipath",
			BinaryPath: "/bin/ansipath",
		},
		Exists: func(string) bool { return false },
	})
	if err != nil {
		t.Fatalf("Clean returned error: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("unexpected changes: %#v", changes)
	}
	if !strings.Contains(got, "if [ -d /dead ]; then\n    :\nfi") {
		t.Fatalf("multiline block missing POSIX no-op:\n%s", got)
	}
}
