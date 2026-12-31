// Command ansipath renders colorized $PATH diagnostics, manages embedded color
// palettes, installs POSIX shell helpers, and cleans shell initialization files.
package main

import (
	"embed"
	"os"

	"github.com/averyfreeman/ansipath/internal/app"
)

// embeddedAssets keeps palettes, shell adapters, and manual pages in the single executable.
//
//go:embed palettes/*.json shell_helpers/*.sh man/man1/*.1
var embeddedAssets embed.FS

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, embeddedAssets))
}
