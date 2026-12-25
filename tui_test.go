package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func press(t *testing.T, m tea.Model, keys ...string) model {
	t.Helper()
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "space":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		}
		m, _ = m.Update(msg)
	}
	return m.(model)
}

func TestSlots(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	src := t.TempDir()
	write(t, filepath.Join(src, "a.mp4"), "a")
	write(t, filepath.Join(src, "b.mp4"), "b")
	if err := save(Config{Folders: []string{src}}); err != nil {
		t.Fatal(err)
	}
	m := press(t, newModel(), "j", "enter", "tab", "r")
	c, _ := load()
	if !strings.HasSuffix(c.Wallpaper, "b.mp4") || c.Saver != random {
		t.Fatalf("%+v", c)
	}
	press(t, m, "o", "tab", "o")
	if c, _ = load(); c.Wallpaper != "" || c.Saver != "" {
		t.Fatalf("off: %+v", c)
	}
}

func TestFolders(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	write(t, filepath.Join(home, "Clips", "a.mp4"), "a")
	write(t, filepath.Join(home, "Library", "CloudStorage", "Dropbox", "x.txt"), "x")

	m := press(t, newModel(), "a")
	if v := m.View(); !strings.Contains(v, "Dropbox") || !strings.Contains(v, "Clips") {
		t.Fatal(v)
	}
	// entries: Dropbox shortcut, then "..", Clips, Library
	m = press(t, m, "j", "j", "space")
	c, _ := load()
	if len(c.Folders) != 1 || filepath.Base(c.Folders[0]) != "Clips" || len(m.videos) != 1 {
		t.Fatalf("%+v %v", c, m.videos)
	}
	m = press(t, m, "x", "enter") // remove the folder again
	if c, _ = load(); len(c.Folders) != 0 || len(m.videos) != 0 {
		t.Fatalf("%+v %v", c, m.videos)
	}
}

func TestOpenedFolderCanBeTaken(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	write(t, filepath.Join(home, "Wallpapers", "a.mp4"), "a")
	write(t, filepath.Join(home, "Wallpapers", "b.MOV"), "b")

	// home: "..", Wallpapers
	m := press(t, newModel(), "a", "j", "enter")
	if v := m.View(); !strings.Contains(v, "diesen Ordner nehmen (2 Videos)") || !strings.Contains(v, "a.mp4") {
		t.Fatal(v)
	}
	m = press(t, m, "j", "space") // on "..": must not add the parent
	if c, _ := load(); len(c.Folders) != 0 {
		t.Fatalf("added: %v", c.Folders)
	}
	press(t, m, "k", "enter")
	c, _ := load()
	if len(c.Folders) != 1 || filepath.Base(c.Folders[0]) != "Wallpapers" {
		t.Fatalf("%v", c.Folders)
	}
}
