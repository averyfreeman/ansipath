package shellinit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/averyfreeman/ansipath/internal/shellinit"
)

func TestAuditDetectsSystemUserDuplicatesDeadAndVarOpportunities(t *testing.T) {
	root := t.TempDir()
	live := filepath.Join(root, "live")
	if err := os.Mkdir(live, 0o755); err != nil {
		t.Fatal(err)
	}
	sysPaths := filepath.Join(root, "etc_paths")
	// Note: test /etc/paths parser indirectly via standard shell assignment in system file.
	if err := os.WriteFile(sysPaths, []byte("export PATH=\"/usr/bin:/bin\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zshrc := filepath.Join(root, ".zshrc")
	zshrcContent := strings.Join([]string{
		`export PATH="/usr/bin:` + live + `:/missing_dir:$PATH"`,
		`export EDITOR="vim"`,
		`export MANPATH="$HOME/.local/share/man:$MANPATH"`,
	}, "\n") + "\n"
	if err := os.WriteFile(zshrc, []byte(zshrcContent), 0o600); err != nil {
		t.Fatal(err)
	}

	report, err := shellinit.Audit(shellinit.AuditOptions{
		SystemFiles: []string{sysPaths},
		UserFiles:   []string{zshrc},
		Environment: map[string]string{"HOME": root},
		Exists:      func(p string) bool { return p == "/usr/bin" || p == "/bin" || p == live },
	})
	if err != nil {
		t.Fatalf("Audit error: %v", err)
	}
	if len(report.Duplicates) != 1 || !report.Duplicates[0].SystemDuplicatedByUser || report.Duplicates[0].Path != "/usr/bin" {
		t.Fatalf("unexpected duplicates: %#v", report.Duplicates)
	}
	if len(report.DeadEntries) != 1 || report.DeadEntries[0].Resolved != "/missing_dir" {
		t.Fatalf("unexpected dead entries: %#v", report.DeadEntries)
	}
	if len(report.VarOpportunities) != 1 || report.VarOpportunities[0].VarName != "MANPATH" {
		t.Fatalf("unexpected var opportunities (should skip scalar EDITOR): %#v", report.VarOpportunities)
	}
}

func TestPlanMigrationConsolidatesPathAndVarsAndKeepsConditionalsInPlace(t *testing.T) {
	home := t.TempDir()
	sysFile := filepath.Join(home, "sys_profile")
	if err := os.WriteFile(sysFile, []byte("export PATH=\"/usr/bin:/bin\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zprofile := filepath.Join(home, ".zprofile")
	zshrc := filepath.Join(home, ".zshrc")
	if err := os.WriteFile(zprofile, []byte("# login profile\nexport PATH=\"/opt/a:$PATH\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	zshrcContent := strings.Join([]string{
		`export PATH="/usr/bin:/opt/b:$PATH"`,
		`if [ -d /opt/cond ]; then export PATH="/opt/cond:$PATH"; fi`,
		`export MANPATH="$HOME/.local/share/man:$MANPATH"`,
		`export EDITOR="nvim"`,
	}, "\n") + "\n"
	if err := os.WriteFile(zshrc, []byte(zshrcContent), 0o600); err != nil {
		t.Fatal(err)
	}

	plan, err := shellinit.PlanMigration(shellinit.MigrateOptions{
		Options: shellinit.Options{
			DataDir:     filepath.Join(home, ".local/share/ansipath/shell_helpers"),
			BinaryPath:  filepath.Join(home, ".local/bin/ansipath"),
			Environment: map[string]string{"HOME": home},
		},
		Shell:       "/bin/zsh",
		Home:        home,
		SystemFiles: []string{sysFile},
		UserFiles:   []string{zprofile, zshrc},
		MigratePath: true,
		MigrateVars: true,
		Exists:      func(string) bool { return true },
	})
	if err != nil {
		t.Fatalf("PlanMigration error: %v", err)
	}
	if plan.PrimaryFile != zprofile {
		t.Fatalf("PrimaryFile = %q, want %q", plan.PrimaryFile, zprofile)
	}
	byPath := make(map[string]shellinit.FilePlan)
	for _, f := range plan.Files {
		byPath[f.Path] = f
	}
	zp, ok := byPath[zprofile]
	if !ok {
		t.Fatalf("missing primary file plan for %s", zprofile)
	}
	for _, want := range []string{
		"# >>> ansipath managed PATH >>>",
		"pathmunge prepend '/opt/a'",
		"pathmunge prepend '/opt/b'",
		"# >>> ansipath managed vars >>>",
		`varmunge MANPATH prepend "$HOME/.local/share/man"`,
	} {
		if !strings.Contains(zp.Updated, want) {
			t.Errorf("zprofile missing %q:\n%s", want, zp.Updated)
		}
	}
	if strings.Contains(zp.Updated, "pathmunge prepend '/usr/bin'") {
		t.Errorf("system-initialized /usr/bin should have been skipped:\n%s", zp.Updated)
	}

	zr, ok := byPath[zshrc]
	if !ok {
		t.Fatalf("missing secondary file plan for %s", zshrc)
	}
	if !strings.Contains(zr.Updated, "if [ -d /opt/cond ]; then\n    pathmunge prepend '/opt/cond'\nfi") {
		t.Errorf("conditional PATH was not preserved in place:\n%s", zr.Updated)
	}
	if !strings.Contains(zr.Updated, `export EDITOR="nvim"`) {
		t.Errorf("scalar EDITOR export should stay untouched:\n%s", zr.Updated)
	}
	if strings.Contains(zr.Updated, "export MANPATH=") {
		t.Errorf("top-level MANPATH should have been consolidated out of .zshrc:\n%s", zr.Updated)
	}
}
