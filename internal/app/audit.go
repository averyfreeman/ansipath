package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/averyfreeman/ansipath/internal/install"
	"github.com/averyfreeman/ansipath/internal/shellinit"
)

func runAudit(args []string, out, errOut io.Writer) int {
	for _, arg := range args {
		switch arg {
		case "--help", "-h":
			_, _ = io.WriteString(out, "Usage: ansipath audit\n")
			return 0
		default:
			return fail(errOut, "unknown audit option %q", arg)
		}
	}

	environment := shellinit.EnvironmentMap(os.Environ())
	target, err := install.ResolveTarget(install.ResolveOptions{
		Environment:  environment,
		EffectiveUID: os.Geteuid(),
		LookupUser:   lookupUser,
	})
	if err != nil {
		return fail(errOut, "%v", err)
	}
	targetEnv := install.EnvForTarget(environment, target)
	sysFiles := shellinit.SystemInitFiles(runtime.GOOS)
	userFiles := shellinit.UserInitFiles(target.Home, target.Shell)

	report, err := shellinit.Audit(shellinit.AuditOptions{
		SystemFiles: sysFiles,
		UserFiles:   userFiles,
		Environment: targetEnv,
	})
	if err != nil {
		return fail(errOut, "audit shell init files: %v", err)
	}

	_, _ = fmt.Fprintf(out, "Audited %d system file(s) and %d user file(s) for %s.\n",
		len(report.SystemFiles), len(report.UserFiles), target.Shell)

	if len(report.Duplicates) == 0 {
		_, _ = io.WriteString(out, "Duplicates: none detected.\n")
	} else {
		_, _ = fmt.Fprintf(out, "\nDuplicates (%d):\n", len(report.Duplicates))
		for _, dup := range report.Duplicates {
			tag := "user/user"
			if dup.SystemDuplicatedByUser {
				tag = "system->user"
			}
			_, _ = fmt.Fprintf(out, "  • [%s] %s\n      first: %s:%d (%s)\n      again: %s:%d (%s)\n",
				tag, dup.Path, dup.First.File, dup.First.Line, dup.First.Kind,
				dup.Duplicate.File, dup.Duplicate.Line, dup.Duplicate.Kind)
		}
	}

	if len(report.DeadEntries) > 0 {
		_, _ = fmt.Fprintf(out, "\nBroken / missing PATH entries (%d):\n", len(report.DeadEntries))
		for _, dead := range report.DeadEntries {
			_, _ = fmt.Fprintf(out, "  • %s:%d: %s\n", dead.File, dead.Line, dead.Resolved)
		}
	}

	if len(report.VarOpportunities) > 0 {
		_, _ = fmt.Fprintf(out, "\nvarmunge opportunities (%d):\n", len(report.VarOpportunities))
		for _, opp := range report.VarOpportunities {
			scope := "top-level"
			if opp.Conditional {
				scope = "conditional"
			}
			_, _ = fmt.Fprintf(out, "  • %s:%d: %s (%s, %d entries)\n",
				opp.File, opp.Line, opp.VarName, scope, len(opp.Entries))
		}
	}
	return 0
}

func runMigrate(args []string, in io.Reader, out, errOut io.Writer) int {
	migratePath := false
	migrateVars := false
	autoYes := false
	for _, arg := range args {
		switch arg {
		case "--path":
			migratePath = true
		case "--vars":
			migrateVars = true
		case "--all":
			migratePath = true
			migrateVars = true
		case "--yes", "-y":
			autoYes = true
		case "--help", "-h":
			_, _ = io.WriteString(out, "Usage: ansipath migrate [--path | --vars | --all] [--yes]\n")
			return 0
		default:
			return fail(errOut, "unknown migrate option %q", arg)
		}
	}
	if !migratePath && !migrateVars {
		migratePath = true
	}

	environment := shellinit.EnvironmentMap(os.Environ())
	target, err := install.ResolveTarget(install.ResolveOptions{
		Environment:  environment,
		EffectiveUID: os.Geteuid(),
		LookupUser:   lookupUser,
	})
	if err != nil {
		return fail(errOut, "%v", err)
	}
	targetEnv := install.EnvForTarget(environment, target)
	sysFiles := shellinit.SystemInitFiles(runtime.GOOS)
	userFiles := shellinit.UserInitFiles(target.Home, target.Shell)

	plan, err := shellinit.PlanMigration(shellinit.MigrateOptions{
		Options: shellinit.Options{
			DataDir:     target.DataDir,
			BinaryPath:  target.BinaryPath,
			Environment: targetEnv,
		},
		Shell:       target.Shell,
		Home:        target.Home,
		SystemFiles: sysFiles,
		UserFiles:   userFiles,
		MigratePath: migratePath,
		MigrateVars: migrateVars,
	})
	if err != nil {
		return fail(errOut, "plan migration: %v", err)
	}
	if len(plan.Files) == 0 {
		_, _ = io.WriteString(out, "No shell-init migration changes needed.\n")
		return 0
	}

	_, _ = fmt.Fprintf(out, "Primary consolidated profile: %s\n", plan.PrimaryFile)
	for _, skip := range plan.Skipped {
		_, _ = fmt.Fprintf(out, "  skip: %s\n", skip)
	}
	for _, file := range plan.Files {
		_, _ = fmt.Fprintf(out, "\nFile: %s\n", file.Path)
		for _, summary := range file.Summaries {
			_, _ = fmt.Fprintf(out, "  • %s\n", summary)
		}
	}

	confirmed := autoYes
	if !confirmed {
		_, _ = io.WriteString(out, "\nApply changes? [y/N] ")
		answer, readErr := readUndoResponse(in)
		_, _ = io.WriteString(out, "\n")
		if errors.Is(readErr, errInterrupted) {
			_, _ = io.WriteString(out, "Cancelled.\n")
			return 130
		}
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return fail(errOut, "read confirmation: %v", readErr)
		}
		confirmed = answer
	}
	if !confirmed {
		_, _ = io.WriteString(out, "No files were modified.\n")
		return 0
	}

	originals := make([]originalFile, 0, len(plan.Files))
	for _, file := range plan.Files {
		if err := install.WriteAtomic(file.Path, []byte(file.Updated), file.Mode, target.Owner); err != nil {
			_ = restoreOriginals(originals, target.Owner)
			return fail(errOut, "write %q: %v", file.Path, err)
		}
		originals = append(originals, originalFile{name: file.Path, data: []byte(file.Original), mode: file.Mode})
		_, _ = fmt.Fprintf(out, "updated: %s\n", file.Path)
	}
	return 0
}
