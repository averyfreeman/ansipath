//go:build !monochrome

package main

import (
	"embed"
	"io/fs"
)

//go:embed palettes/*.json
var embeddedPalettes embed.FS

var palettesFS fs.FS = embeddedPalettes
