package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func write(t *testing.T, path, data string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func current(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir(), "current", name))
	if err != nil {
		return ""
	}
	return string(b)
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	a := write(t, filepath.Join(root, "v", "Über den Wolken.MP4"), "a")
	b := write(t, filepath.Join(root, "v", "sub", "b.mov"), "b")
	write(t, filepath.Join(root, "v", "c.webm"), "c")
	write(t, filepath.Join(root, "v", ".hidden.mp4"), "h")
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "v"), link); err != nil {
		t.Fatal(err)
	}
	got := scan([]string{filepath.Join(root, "v"), link, filepath.Join(root, "v")})
	want := []string{a, b}
	for i := range want {
		want[i], _ = filepath.EvalSymlinks(want[i])
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPick(t *testing.T) {
	v := []string{"/a.mp4", "/b.mp4", "/c.mp4"}
	if got := pick("", v, "2026-01-01"); got != "" {
		t.Fatal("off:", got)
	}
	if got := pick("/weg.mp4", v, "2026-01-01"); got != "/weg.mp4" {
		t.Fatal("fixed:", got)
	}
	if got := pick("random", nil, "2026-01-01"); got != "" {
		t.Fatal("empty:", got)
	}
	seen := map[string]bool{}
	for d := 1; d <= 28; d++ {
		day := "2026-02-" + string(rune('0'+d/10)) + string(rune('0'+d%10))
		p := pick("random", v, day)
		if p != pick("random", v, day) {
			t.Fatal("not stable within a day")
		}
		seen[p] = true
	}
	if len(seen) != 3 {
		t.Fatal("random never changes:", seen)
	}
}

func TestSync(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	src := t.TempDir()
	a := write(t, filepath.Join(src, "a.mp4"), "AAA")
	b := write(t, filepath.Join(src, "b.mov"), "BB")
	step := func(c Config) {
		t.Helper()
		if err := save(c); err != nil {
			t.Fatal(err)
		}
		if err := syncNow("2026-01-01"); err != nil {
			t.Fatal(err)
		}
	}
	step(Config{Wallpaper: a})
	if current(t, "wallpaper.mp4") != "AAA" {
		t.Fatal("not copied")
	}
	step(Config{Wallpaper: b, Saver: a})
	if current(t, "wallpaper.mov") != "BB" || current(t, "wallpaper.mp4") != "" || current(t, "saver.mp4") != "AAA" {
		t.Fatal("not switched")
	}
	os.Remove(b)
	step(Config{Wallpaper: b})
	if current(t, "wallpaper.mov") != "BB" {
		t.Fatal("lost copy when source is gone")
	}
	if current(t, "saver.mp4") != "" {
		t.Fatal("saver off but copy kept")
	}
}

func TestSyncRemovesAbandonedCopies(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	old := write(t, filepath.Join(dir(), "current", ".tmp-old", "v.mp4"), "x")
	busy := write(t, filepath.Join(dir(), "current", ".tmp-busy", "v.mp4"), "x")
	past := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(filepath.Dir(old), past, past); err != nil {
		t.Fatal(err)
	}
	if err := syncNow("2026-01-01"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("abandoned copy kept")
	}
	if _, err := os.Stat(busy); err != nil {
		t.Fatal("removed a copy that may still be running")
	}
}

func TestCopiesArePrivate(t *testing.T) {
	d := filepath.Join(t.TempDir(), "wallctl")
	t.Setenv("WALLCTL_DIR", d)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syncNow("2026-01-01"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(d); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatal(info.Mode().Perm(), err)
	}
}

func TestSyncCopiesOnlyRegularFiles(t *testing.T) {
	t.Setenv("WALLCTL_DIR", t.TempDir())
	trap := filepath.Join(t.TempDir(), "trap.mp4")
	// /dev/null stands in for /dev/zero, which would fill the disk
	if err := os.Symlink("/dev/null", trap); err != nil {
		t.Fatal(err)
	}
	if err := save(Config{Wallpaper: trap}); err != nil {
		t.Fatal(err)
	}
	if err := syncNow("2026-01-01"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir(), "current", "wallpaper.mp4")); err == nil {
		t.Fatal("copied a device")
	}
}
