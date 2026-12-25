package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const random = "random"

var (
	slots = []string{"wallpaper", "saver"}
	exts  = []string{".mp4", ".mov", ".m4v"}
)

// Config is the whole state. A slot is "" (off), "random" or a video path.
type Config struct {
	Folders   []string `json:"folders"`
	Wallpaper string   `json:"wallpaper"`
	Saver     string   `json:"saver"`
}

func (c *Config) slot(i int) *string {
	if i == 0 {
		return &c.Wallpaper
	}
	return &c.Saver
}

func dir() string {
	if d := os.Getenv("WALLCTL_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "wallctl")
}

func load() (c Config, err error) {
	b, err := os.ReadFile(filepath.Join(dir(), "config.json"))
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

func save(c Config) error {
	if err := os.MkdirAll(dir(), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := filepath.Join(dir(), "config.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir(), "config.json"))
}

// scan lists all videos below the folders, sorted and without duplicates.
func scan(folders []string) []string {
	var out []string
	for _, f := range folders {
		root, err := filepath.EvalSymlinks(f)
		if err != nil {
			continue // offline or gone
		}
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return nil
			case p != root && strings.HasPrefix(d.Name(), "."):
				if d.IsDir() {
					return fs.SkipDir
				}
			case !d.IsDir() && slices.Contains(exts, strings.ToLower(filepath.Ext(p))):
				out = append(out, p)
			}
			return nil
		})
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// pick resolves a slot to a video. "random" stays the same for one day.
func pick(slot string, videos []string, day string) string {
	if slot != random {
		return slot
	}
	if len(videos) == 0 {
		return ""
	}
	h := fnv.New32a()
	h.Write([]byte(day))
	return videos[h.Sum32()%uint32(len(videos))]
}

// syncNow keeps current/<slot>.<ext> a local copy of what each slot should show.
func syncNow(day string) error {
	c, err := load()
	if err != nil {
		return err
	}
	cur := filepath.Join(dir(), "current")
	if err := os.MkdirAll(cur, 0o700); err != nil {
		return err
	}
	// the copies may be private videos
	if err := os.Chmod(dir(), 0o700); err != nil {
		return err
	}
	// left behind when wallctl quit in the middle of a copy
	stale, _ := filepath.Glob(filepath.Join(cur, ".tmp-*"))
	for _, t := range stale {
		if info, err := os.Stat(t); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.RemoveAll(t)
		}
	}
	var videos []string
	if c.Wallpaper == random || c.Saver == random {
		videos = scan(c.Folders)
	}
	for i, name := range slots {
		if *c.slot(i) == "" {
			remove(cur, name, "")
			os.Remove(filepath.Join(cur, name+".src"))
			continue
		}
		if err := copyTo(cur, name, pick(*c.slot(i), videos, day)); err != nil {
			return err
		}
	}
	return nil
}

func copyTo(cur, name, src string) error {
	info, err := os.Stat(src)
	// source not there: keep the last copy. A link to a device or pipe would never end.
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(src))
	dst := filepath.Join(cur, name+ext)
	mark := fmt.Sprintf("%s|%d|%d", src, info.Size(), info.ModTime().UnixNano())
	marker := filepath.Join(cur, name+".src")
	if old, _ := os.ReadFile(marker); string(old) == mark {
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
	}
	tmp, err := os.MkdirTemp(cur, ".tmp-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	part := filepath.Join(tmp, "v"+ext)
	// -c clones on APFS (instant, no extra space) and falls back to a plain copy
	if out, err := exec.Command("/bin/cp", "-c", src, part).CombinedOutput(); err != nil {
		return fmt.Errorf("copy %s: %v: %s", src, err, out)
	}
	if err := os.Rename(part, dst); err != nil {
		return err
	}
	remove(cur, name, ext)
	return os.WriteFile(marker, []byte(mark), 0o644)
}

func remove(cur, name, keep string) {
	for _, e := range exts {
		if e != keep {
			os.Remove(filepath.Join(cur, name+e))
		}
	}
}
