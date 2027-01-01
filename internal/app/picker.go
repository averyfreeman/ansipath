package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/averyfreeman/ansipath/internal/palette"
	"github.com/averyfreeman/ansipath/internal/pathview"
	"golang.org/x/term"
)

// runPalettePicker opens an interactive alt-screen palette switcher on a TTY,
// rendering the host's live PATH as the user browses palettes.
func runPalettePicker(in io.Reader, out, errOut io.Writer, catalog palette.Catalog, activeName, pathSource string) (string, bool, error) {
	file, ok := in.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return "", false, fmt.Errorf("interactive palette switcher requires a TTY; use 'ansipath palette list' or 'ansipath palette NAME'")
	}

	width, height, sizeErr := term.GetSize(int(file.Fd()))
	if sizeErr != nil || width <= 0 || height <= 0 {
		width, height = 80, 24
	}

	state, err := term.MakeRaw(int(file.Fd()))
	if err != nil {
		return "", false, fmt.Errorf("enter raw terminal mode: %w", err)
	}
	_, _ = io.WriteString(out, "\x1b[?1049h\x1b[?25l")
	defer func() {
		_, _ = io.WriteString(out, "\x1b[?25h\x1b[?1049l")
		_ = term.Restore(int(file.Fd()), state)
	}()

	return runPickerLoop(file, out, catalog, activeName, pathSource, width, height)
}

func runPickerLoop(in io.Reader, out io.Writer, catalog palette.Catalog, activeName, pathSource string, width, height int) (string, bool, error) {
	names := catalog.Names()
	if len(names) == 0 {
		return "", false, fmt.Errorf("no palettes available")
	}

	index := 0
	for i, name := range names {
		if name == activeName {
			index = i
			break
		}
	}

	for {
		name := names[index]
		def, err := catalog.Get(name)
		if err != nil {
			return "", false, err
		}
		frame := renderPickerFrame(name, activeName, index, len(names), def, pathSource, width, height)
		if _, err := io.WriteString(out, frame); err != nil {
			return "", false, err
		}

		action, err := readPickerAction(in)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", false, nil
			}
			return "", false, err
		}
		switch action {
		case pickerUp:
			index = (index - 1 + len(names)) % len(names)
		case pickerDown:
			index = (index + 1) % len(names)
		case pickerHome:
			index = 0
		case pickerEnd:
			index = len(names) - 1
		case pickerSave:
			return names[index], true, nil
		case pickerCancel:
			return "", false, nil
		}
	}
}

type pickerAction int

const (
	pickerNone pickerAction = iota
	pickerUp
	pickerDown
	pickerHome
	pickerEnd
	pickerSave
	pickerCancel
)

func readPickerAction(in io.Reader) (pickerAction, error) {
	var buf [3]byte
	n, err := in.Read(buf[:1])
	if err != nil {
		return pickerNone, err
	}
	if n == 0 {
		return pickerNone, nil
	}
	switch buf[0] {
	case 'k', 'K':
		return pickerUp, nil
	case 'j', 'J':
		return pickerDown, nil
	case 'g':
		return pickerHome, nil
	case 'G':
		return pickerEnd, nil
	case '\r', '\n':
		return pickerSave, nil
	case 'q', 'Q', 0x03, 0x04:
		return pickerCancel, nil
	case 0x1b:
		// Attempt to read CSI arrow/home/end sequence (`\x1b[A`, `\x1b[B`, `\x1b[H`, `\x1b[F`).
		n2, err2 := in.Read(buf[1:2])
		if err2 != nil || n2 == 0 {
			return pickerCancel, nil
		}
		if buf[1] != '[' && buf[1] != 'O' {
			return pickerCancel, nil
		}
		n3, err3 := in.Read(buf[2:3])
		if err3 != nil || n3 == 0 {
			return pickerCancel, nil
		}
		switch buf[2] {
		case 'A', 'D':
			return pickerUp, nil
		case 'B', 'C':
			return pickerDown, nil
		case 'H':
			return pickerHome, nil
		case 'F':
			return pickerEnd, nil
		default:
			return pickerNone, nil
		}
	default:
		return pickerNone, nil
	}
}

func renderPickerFrame(name, activeName string, index, total int, def palette.Definition, pathSource string, width, height int) string {
	var b strings.Builder
	b.WriteString("\x1b[H\x1b[2J")

	activeTag := ""
	if name == activeName {
		activeTag = " (active)"
	}
	fmt.Fprintf(&b, "ansipath palette [%d/%d] %s%s\r\n", index+1, total, name, activeTag)

	b.WriteString("Swatches: ")
	for _, color := range def.Colors {
		b.WriteString(color)
		b.WriteString("██")
		b.WriteString(def.Reset)
		b.WriteByte(' ')
	}
	b.WriteString("\r\n")
	b.WriteString("Keys: ↑/↓ or j/k preview · g/G first/last · Enter save · q/Esc cancel\r\n")
	sepWidth := width
	if sepWidth <= 0 || sepWidth > 80 {
		sepWidth = 80
	}
	b.WriteString(strings.Repeat("─", sepWidth))
	b.WriteString("\r\n")

	rendered, err := pathview.Render(pathSource, pathview.Style{
		Palette:    def.Colors,
		Reset:      def.Reset,
		YellowBold: def.YellowBold,
		DimRed:     def.DimRed,
	}, nil)
	if err != nil {
		fmt.Fprintf(&b, "(PATH preview unavailable: %v)\r\n", err)
		return b.String()
	}

	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")
	maxBody := height - 5
	if maxBody < 3 {
		maxBody = len(lines)
	}
	if len(lines) > maxBody {
		hidden := len(lines) - (maxBody - 1)
		lines = lines[:maxBody-1]
		for _, line := range lines {
			b.WriteString(line)
			b.WriteString("\r\n")
		}
		fmt.Fprintf(&b, "... (+%d more lines)\r\n", hidden)
	} else {
		for _, line := range lines {
			b.WriteString(line)
			b.WriteString("\r\n")
		}
	}
	return b.String()
}
