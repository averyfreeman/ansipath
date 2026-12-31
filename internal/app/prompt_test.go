package app

import (
	"errors"
	"strings"
	"testing"
)

func TestReadUndoKeysIgnoresEditingCharacters(t *testing.T) {
	got, err := readUndoKeys(strings.NewReader("\b\x7fY"))
	if err != nil {
		t.Fatalf("readUndoKeys returned error: %v", err)
	}
	if !got {
		t.Fatal("readUndoKeys returned N after ignored editing characters and Y")
	}
}

func TestReadUndoKeysTreatsEnterAsNo(t *testing.T) {
	got, err := readUndoKeys(strings.NewReader("\n"))
	if err != nil {
		t.Fatalf("readUndoKeys returned error: %v", err)
	}
	if got {
		t.Fatal("readUndoKeys returned Y for Enter")
	}
}

func TestReadUndoResponseUsesLineFallbackForNonTTY(t *testing.T) {
	got, err := readUndoResponse(strings.NewReader("y\n"))
	if err != nil {
		t.Fatalf("readUndoResponse returned error: %v", err)
	}
	if !got {
		t.Fatal("readUndoResponse returned N for piped Y input")
	}
}

func TestReadUndoKeysHandlesCtrlCAndCtrlDAndEsc(t *testing.T) {
	if _, err := readUndoKeys(strings.NewReader("\x03")); !errors.Is(err, errInterrupted) {
		t.Fatalf("Ctrl-C error = %v, want errInterrupted", err)
	}
	for name, input := range map[string]string{"Ctrl-D": "\x04", "Esc": "\x1b"} {
		got, err := readUndoKeys(strings.NewReader(input))
		if err != nil || got {
			t.Fatalf("%s returned (%v, %v), want (false, nil)", name, got, err)
		}
	}
}
