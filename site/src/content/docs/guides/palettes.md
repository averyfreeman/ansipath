---
title: Palettes & Live Switcher
description: Browse 22 embedded MIT palettes with live $PATH preview, drop custom JSON themes in XDG config, or disable colors via NO_COLOR or -tags monochrome.
---

## Interactive live switcher

Run `ansipath palette` (or `ansipath palette switch`) in any TTY to enter the zero-dependency alternate-screen picker:

- **`↑` / `↓`** or **`j` / `k`**: cycle palettes while re-rendering your host's real `$PATH` live on screen.
- **`g` / `G`**: jump to the first or last palette.
- **`Enter`**: save the selection atomically to `$XDG_STATE_HOME/ansipath/palette` (default `~/.local/state/ansipath/palette`, mode `0600`).
- **`Esc` / `q` / `Ctrl-C`**: exit without changing your saved palette.

## Bundled palettes (22)

`ayu_dark`, `ayu_light`, `ayu_mirage`, `catppuccin_frappe`, `catppuccin_latte`, `catppuccin_macchiato`, `catppuccin_mocha` *(default)*, `dracula`, `everblush`, `gruvbox_dark`, `gruvbox_light`, `monokai`, `nord`, `rose_pine`, `rose_pine_dawn`, `rose_pine_moon`, `solarized_dark`, `solarized_light`, `stonewall`, `tokyo_night`, `tokyo_night_light`, `tokyo_night_storm`.

See [`THIRD_PARTY_NOTICES.md`](https://github.com/averyfreeman/ansipath/blob/main/THIRD_PARTY_NOTICES.md) for upstream MIT theme attributions.

## Adding custom palettes at runtime

Drop any valid JSON palette file into `$XDG_CONFIG_HOME/ansipath/palettes/` (default `~/.config/ansipath/palettes/<name>.json`) — no rebuild required. Files matching an embedded name override it cleanly:

```json
{
  "palette": [
    "\u001b[38;2;255;121;198m",
    "\u001b[38;2;189;147;249m",
    "\u001b[38;2;139;233;253m"
  ],
  "reset": "\u001b[0m",
  "yellow_bold": "\u001b[1;33m",
  "dim_red": "\u001b[2;31m"
}
```

## Disabling color

- **At runtime:** Set `NO_COLOR=1` (any non-empty value) to disable ANSI escape sequences while keeping line layout and diagnostics.
- **At compile time:** Build with `make monochrome` (`-tags monochrome`) to strip all embedded palettes from the executable.
