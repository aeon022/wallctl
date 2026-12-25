package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	viewVideos = iota
	viewBrowse
	viewRemove
)

var (
	bold   = lipgloss.NewStyle().Bold(true)
	dim    = lipgloss.NewStyle().Faint(true)
	active = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	idle   = lipgloss.NewStyle().Padding(0, 1)
)

// entry is a line in the folder browser; take means "add this folder".
type entry struct {
	label, path string
	take        bool
}

type model struct {
	cfg     Config
	videos  []string
	view    int
	slot    int
	cursor  int
	height  int
	cwd     string
	entries []entry
	status  string
}

type syncedMsg struct{ err error }

func today() string { return time.Now().Format("2006-01-02") }

func syncCmd() tea.Msg { return syncedMsg{syncNow(today())} }

func newModel() model {
	c, err := load()
	m := model{cfg: c, videos: scan(c.Folders), height: 24}
	if err != nil {
		m.status = "config.json ist defekt: " + err.Error()
	}
	return m
}

func (m model) Init() tea.Cmd { return syncCmd }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case syncedMsg:
		m.status = ""
		if msg.err != nil {
			m.status = msg.err.Error()
		}
	case tea.KeyMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m model) rows() int {
	switch m.view {
	case viewBrowse:
		return len(m.entries)
	case viewRemove:
		return len(m.cfg.Folders)
	}
	return len(m.videos)
}

func (m model) key(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j":
		m.cursor = min(m.cursor+1, max(m.rows()-1, 0))
	case "esc":
		m.view, m.cursor = viewVideos, 0
	default:
		switch m.view {
		case viewBrowse:
			return m.browseKey(k)
		case viewRemove:
			if k == "enter" && m.rows() > 0 {
				m.cfg.Folders = slices.Delete(m.cfg.Folders, m.cursor, m.cursor+1)
				m.videos = scan(m.cfg.Folders)
				m.view, m.cursor = viewVideos, 0
				return m.store()
			}
		default:
			return m.videoKey(k)
		}
	}
	return m, nil
}

func (m model) videoKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "tab":
		m.slot = 1 - m.slot
	case "enter":
		if len(m.videos) > 0 {
			*m.cfg.slot(m.slot) = m.videos[m.cursor]
			return m.store()
		}
	case "r":
		*m.cfg.slot(m.slot) = random
		return m.store()
	case "o":
		*m.cfg.slot(m.slot) = ""
		return m.store()
	case "a":
		home, _ := os.UserHomeDir()
		m.view = viewBrowse
		return m.open(home), nil
	case "x":
		m.view, m.cursor = viewRemove, 0
	}
	return m, nil
}

func (m model) browseKey(k string) (tea.Model, tea.Cmd) {
	if len(m.entries) == 0 {
		return m, nil
	}
	e := m.entries[m.cursor]
	switch k {
	case "enter", "right", "l":
		if e.take {
			return m.add(e.path)
		}
		if e.path != "" {
			return m.open(e.path), nil
		}
	case "left", "h", "backspace":
		return m.open(filepath.Dir(m.cwd)), nil
	case " ":
		if e.path != "" && e.label != ".." {
			return m.add(e.path)
		}
	}
	return m, nil
}

func (m model) add(path string) (tea.Model, tea.Cmd) {
	if !slices.Contains(m.cfg.Folders, path) {
		m.cfg.Folders = append(m.cfg.Folders, path)
	}
	m.videos = scan(m.cfg.Folders)
	m.view, m.cursor = viewVideos, 0
	return m.store()
}

// open lists path: at home the cloud folders come first, elsewhere "take this folder".
func (m model) open(path string) model {
	list, err := os.ReadDir(path)
	if err != nil {
		m.status = err.Error()
		return m
	}
	m.cwd, m.cursor, m.status, m.entries = path, 0, "", nil
	var files []entry
	for _, d := range list {
		if !d.IsDir() && !strings.HasPrefix(d.Name(), ".") && slices.Contains(exts, strings.ToLower(filepath.Ext(d.Name()))) {
			files = append(files, entry{label: dim.Render(d.Name())})
		}
	}
	home, _ := os.UserHomeDir()
	if path != home {
		label := fmt.Sprintf("✓ diesen Ordner nehmen (%d Videos)", len(files))
		if len(files) == 0 {
			label = "✓ diesen Ordner nehmen (Videos nur in Unterordnern)"
		}
		m.entries = append(m.entries, entry{label: label, path: path, take: true})
	}
	if path == home {
		icloud := filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs")
		if _, err := os.Stat(icloud); err == nil {
			m.entries = append(m.entries, entry{label: "☁ iCloud Drive", path: icloud})
		}
		cloud := filepath.Join(home, "Library", "CloudStorage")
		providers, _ := os.ReadDir(cloud)
		for _, p := range providers {
			if p.IsDir() && !strings.HasPrefix(p.Name(), ".") {
				m.entries = append(m.entries, entry{label: "☁ " + p.Name(), path: filepath.Join(cloud, p.Name())})
			}
		}
	}
	m.entries = append(m.entries, entry{label: "..", path: filepath.Dir(path)})
	for _, d := range list {
		p := filepath.Join(path, d.Name())
		if info, err := os.Stat(p); err == nil && info.IsDir() && !strings.HasPrefix(d.Name(), ".") {
			m.entries = append(m.entries, entry{label: d.Name() + "/", path: p})
		}
	}
	m.entries = append(m.entries, files...)
	return m
}

func (m model) store() (tea.Model, tea.Cmd) {
	if err := save(m.cfg); err != nil {
		m.status = err.Error()
		return m, nil
	}
	m.status = "übernehme …"
	return m, syncCmd
}

func (m model) describe(slot string) string {
	switch slot {
	case "":
		return "aus"
	case random:
		p := pick(slot, m.videos, today())
		if p == "" {
			return "Zufall pro Tag"
		}
		return "Zufall pro Tag, heute " + filepath.Base(p)
	}
	return filepath.Base(slot)
}

func (m model) View() string {
	var b strings.Builder
	for i, name := range []string{"Hintergrund", "Schoner"} {
		style := idle
		if i == m.slot {
			style = active
		}
		fmt.Fprintf(&b, "%s %s\n", style.Render(fmt.Sprintf("%-11s", name)), m.describe(*m.cfg.slot(i)))
	}
	b.WriteByte('\n')

	var lines []string
	var help string
	switch m.view {
	case viewBrowse:
		b.WriteString(bold.Render(m.cwd) + "\n")
		for _, e := range m.entries {
			lines = append(lines, e.label)
		}
		help = "enter öffnen/nehmen · leertaste markierten Ordner nehmen · ← hoch · esc zurück"
	case viewRemove:
		b.WriteString(bold.Render("Ordner aus der Liste nehmen (Dateien bleiben)") + "\n")
		lines = m.cfg.Folders
		help = "enter entfernen · esc zurück"
	default:
		for _, v := range m.videos {
			mark := "  "
			if v == pick(*m.cfg.slot(m.slot), m.videos, today()) {
				mark = "● "
			}
			lines = append(lines, mark+filepath.Base(v)+dim.Render("  "+filepath.Base(filepath.Dir(v))))
		}
		if len(lines) == 0 {
			b.WriteString(dim.Render("Noch keine Videos. Mit a einen Ordner hinzufügen.") + "\n")
		}
		help = "enter wählen · tab Platz · r Zufall · o aus · a Ordner dazu · x Ordner weg · q Ende"
	}

	room := max(m.height-7, 3)
	from := max(0, m.cursor-room+1)
	for i := from; i < len(lines) && i < from+room; i++ {
		cur := "  "
		if i == m.cursor {
			cur = "› "
		}
		b.WriteString(cur + lines[i] + "\n")
	}
	if m.status != "" {
		b.WriteString("\n" + m.status)
	}
	b.WriteString("\n" + dim.Render(help) + "\n")
	return b.String()
}
