package app

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/averyfreeman/ansipath/internal/palette"
)

func pickerTestCatalog(t *testing.T) palette.Catalog {
	t.Helper()
	assets := fstest.MapFS{
		"palettes/catppuccin_mocha.json": {Data: []byte(`{"palette":["C1","C2"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`)},
		"palettes/dracula.json":          {Data: []byte(`{"palette":["D1","D2"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`)},
		"palettes/nord.json":             {Data: []byte(`{"palette":["N1","N2"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`)},
	}
	catalog, err := palette.Load(assets)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestRunPickerLoopPreviewsAndSavesSelection(t *testing.T) {
	catalog := pickerTestCatalog(t)
	var out bytes.Buffer
	// Start on catppuccin_mocha (0), press Down arrow (\x1b[B) -> dracula (1), press j -> nord (2), press Enter.
	selected, saved, err := runPickerLoop(
		strings.NewReader("\x1b[Bj\r"),
		&out,
		catalog,
		"catppuccin_mocha",
		"/usr/bin:/bin",
		80,
		24,
	)
	if err != nil {
		t.Fatalf("runPickerLoop error: %v", err)
	}
	if !saved || selected != "nord" {
		t.Fatalf("got (%q, %v), want (%q, true)", selected, saved, "nord")
	}
	rendered := out.String()
	for _, want := range []string{"catppuccin_mocha (active)", "dracula", "nord", "D2/usrD1/bin", "N2/usrN1/bin"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("picker output missing live preview token %q", want)
		}
	}
}

func TestRunPickerLoopCancelsWithoutSaving(t *testing.T) {
	catalog := pickerTestCatalog(t)
	var out bytes.Buffer
	selected, saved, err := runPickerLoop(
		strings.NewReader("jq"),
		&out,
		catalog,
		"catppuccin_mocha",
		"/usr/bin",
		80,
		24,
	)
	if err != nil {
		t.Fatalf("runPickerLoop error: %v", err)
	}
	if saved || selected != "" {
		t.Fatalf("cancel got (%q, %v), want (\"\", false)", selected, saved)
	}
}
