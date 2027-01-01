//go:build !noscripts

package app

// NoScriptsBuild reports whether this binary was compiled with `-tags noscripts`.
const NoScriptsBuild = false
