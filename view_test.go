package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestPretty(t *testing.T) {
	for in, want := range map[string][2]string{
		"/x/autumn-stillness-in-japan.3840x2160.mp4": {"Autumn stillness in japan", "4K"},
		"/x/beach.1920x1080.MOV":                     {"Beach", "HD"},
		"/x/über_den_wolken.mov":                     {"Über den wolken", ""},
	} {
		if name, res := pretty(in); name != want[0] || res != want[1] {
			t.Errorf("%s: %q %q", in, name, res)
		}
	}
}

func TestViewFits(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	src := filepath.Join(t.TempDir(), "Wallpapers")
	long := write(t, filepath.Join(src, strings.Repeat("sehr-lang-", 20)+".3840x2160.mp4"), "a")
	for i := range 30 {
		write(t, filepath.Join(src, "clip-"+string(rune('a'+i%26))+strings.Repeat("x", i/26)+".mov"), "b")
	}
	if err := save(Config{Folders: []string{src}, Wallpaper: long, Saver: random}); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{100, 30}, {60, 20}, {40, 16}} {
		var m tea.Model = newModel()
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		v := m.View()
		if !strings.Contains(v, "Wallpapers (31)") || !strings.Contains(v, "a ") {
			t.Errorf("%v: folders or key hint missing:\n%s", size, v)
		}
		if w, h := lipgloss.Width(v), lipgloss.Height(v); w > size[0] || h > size[1] {
			t.Errorf("%v: view is %dx%d:\n%s", size, w, h, v)
		}
	}
}

func TestNamesCannotControlTheTerminal(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	src := filepath.Join(home, "v\x1b]0;x\x07dir")
	bad := write(t, filepath.Join(src, "a\x1b[2Jb\u009b31m.mp4"), "a")
	if err := save(Config{Folders: []string{src}, Wallpaper: bad}); err != nil {
		t.Fatal(err)
	}
	m := newModel()
	views := []string{m.View(), press(t, m, "x").View(), press(t, m, "a").View(), press(t, m, "a", "j", "enter").View()}
	for i, v := range views {
		for _, evil := range []string{"\x1b[2J", "\x1b]0;", "\x07", "\u009b"} {
			if strings.Contains(v, evil) {
				t.Errorf("view %d passes through %q", i, evil)
			}
		}
	}
}
