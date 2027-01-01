package palette_test

import (
	"os"
	"path/filepath"
	"testing"

	"testing/fstest"

	"github.com/averyfreeman/ansipath/internal/palette"
)

func TestLoadCatalogListsAndResolvesNamedPalettes(t *testing.T) {
	assets := fstest.MapFS{
		"palettes/dracula.json": {Data: []byte(`{
            "palette": ["RED", "BLUE"],
            "reset": "RESET",
            "yellow_bold": "YELLOW",
            "dim_red": "DIMRED"
        }`)},
		"palettes/ayu_dark.json": {Data: []byte(`{
            "palette": ["CYAN"],
            "reset": "RESET",
            "yellow_bold": "YELLOW",
            "dim_red": "DIMRED"
        }`)},
	}

	catalog, err := palette.Load(assets)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	wantNames := []string{"ayu_dark", "dracula"}
	gotNames := catalog.Names()
	if len(gotNames) != len(wantNames) {
		t.Fatalf("Names returned %v, want %v", gotNames, wantNames)
	}
	for i := range wantNames {
		if gotNames[i] != wantNames[i] {
			t.Errorf("Names[%d] = %q, want %q", i, gotNames[i], wantNames[i])
		}
	}

	got, err := catalog.Get("dracula")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if len(got.Colors) != 2 || got.Colors[0] != "RED" {
		t.Fatalf("Get returned %#v", got)
	}
}

func TestCatalogUsesCanonicalDefault(t *testing.T) {
	if palette.DefaultName != "catppuccin_mocha" {
		t.Fatalf("DefaultName = %q", palette.DefaultName)
	}
}

func TestLoadWithCustomOverlaysUserPalettes(t *testing.T) {
	assets := fstest.MapFS{
		"palettes/dracula.json": {Data: []byte(`{"palette":["OLD"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`)},
	}
	customDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(customDir, "dracula.json"), []byte(`{"palette":["NEW"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customDir, "custom_neon.json"), []byte(`{"palette":["NEON"],"reset":"R","yellow_bold":"Y","dim_red":"D"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	catalog, err := palette.LoadWithCustom(assets, customDir)
	if err != nil {
		t.Fatalf("LoadWithCustom error: %v", err)
	}
	dracula, err := catalog.Get("dracula")
	if err != nil || dracula.Colors[0] != "NEW" {
		t.Fatalf("custom override failed: %#v, err=%v", dracula, err)
	}
	if _, err := catalog.Get("custom_neon"); err != nil {
		t.Fatalf("custom palette missing: %v", err)
	}
}
