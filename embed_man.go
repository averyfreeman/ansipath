package main

import (
	"embed"
	"io/fs"
)

//go:embed man/man1/*.1
var embeddedMan embed.FS

var manFS fs.FS = embeddedMan
