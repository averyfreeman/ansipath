//go:build !noscripts

package main

import (
	"embed"
	"io/fs"
)

//go:embed shell_helpers/*.sh
var embeddedScripts embed.FS

var scriptsFS fs.FS = embeddedScripts
