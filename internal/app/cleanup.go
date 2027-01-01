package app

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/averyfreeman/ansipath/internal/shellinit"
)

type clipboardCommand struct {
	name string
	args []string
}

var clipboardCommands = []clipboardCommand{
	{name: "pbcopy"},
	{name: "wl-copy"},
	{name: "xclip", args: []string{"-selection", "clipboard"}},
	{name: "xsel", args: []string{"--clipboard", "--input"}},
}

var clipboardCopy = copyToClipboard

// runEnvironmentCleanup deduplicates and prunes dead/non-directory entries from
// the current process PATH. When shimMode is true (invoked by the ansipath()
// shell wrapper), human-readable audit lines go to errOut and only the clean
// shell export command is emitted to out for evaluation.
func runEnvironmentCleanup(out, errOut io.Writer, noCopy, shimMode bool) int {
	cleaned, changes := shellinit.CleanPathValue(os.Getenv("PATH"), nil)
	exportLine := "export PATH=" + shellinit.ShellQuote(cleaned)

	if shimMode {
		if len(changes) == 0 {
			_, _ = io.WriteString(errOut, "No duplicate or dead PATH entries found.\n")
		} else {
			for _, change := range changes {
				_, _ = fmt.Fprintf(errOut, "changed: env PATH removed %s %s\n", change.Reason, change.Path)
			}
		}
		if !noCopy {
			copied, copyErr := clipboardCopy(exportLine)
			switch {
			case copyErr != nil:
				_, _ = io.WriteString(errOut, "ansipath: clipboard copy failed; copy the export manually if needed.\n")
			case copied:
				_, _ = io.WriteString(errOut, "ansipath: copied the cleaned PATH export to the clipboard.\n")
			}
		}
		if len(changes) > 0 {
			_, _ = fmt.Fprintln(out, exportLine)
		}
		return 0
	}

	if len(changes) == 0 {
		_, _ = io.WriteString(out, "# ansipath: no duplicate or dead PATH entries found.\n")
	} else {
		for _, change := range changes {
			_, _ = fmt.Fprintf(out, "# changed: env PATH removed %s %s\n", change.Reason, shellinit.ShellQuote(change.Path))
		}
		_, _ = io.WriteString(out, "if command -v pathmunge >/dev/null 2>&1; then\n")
		for _, change := range changes {
			_, _ = fmt.Fprintf(out, "    pathmunge remove %s\n", shellinit.ShellQuote(change.Path))
		}
		_, _ = io.WriteString(out, "fi\n")
	}

	if !noCopy {
		copied, copyErr := clipboardCopy(exportLine)
		switch {
		case copyErr != nil:
			_, _ = io.WriteString(out, "# ansipath: clipboard copy failed; copy the final export manually.\n")
		case copied:
			_, _ = io.WriteString(out, "# ansipath: copied the cleaned PATH export to the clipboard.\n")
		default:
			_, _ = io.WriteString(out, "# ansipath: clipboard utility unavailable; copy the final export manually.\n")
		}
	}
	_, _ = fmt.Fprintln(out, exportLine)
	return 0
}

func copyToClipboard(value string) (bool, error) {
	var lastErr error
	for _, candidate := range clipboardCommands {
		binary, err := exec.LookPath(candidate.name)
		if err != nil {
			continue
		}
		command := exec.Command(binary, candidate.args...)
		command.Stdin = strings.NewReader(value + "\n")
		if err := command.Run(); err == nil {
			return true, nil
		} else {
			lastErr = fmt.Errorf("%s: %w", candidate.name, err)
		}
	}
	if lastErr != nil {
		return false, lastErr
	}
	return false, nil
}
