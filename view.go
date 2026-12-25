package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

var (
	accent = lipgloss.AdaptiveColor{Light: "#0f766e", Dark: "#5eead4"}
	muted  = lipgloss.AdaptiveColor{Light: "#6b7280", Dark: "#7c8494"}

	title  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	strong = lipgloss.NewStyle().Bold(true)
	soft   = lipgloss.NewStyle().Foreground(muted)
	mark   = lipgloss.NewStyle().Foreground(accent)
	row    = lipgloss.NewStyle().Bold(true).Reverse(true).Foreground(accent)
	card   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(muted).Padding(0, 1)
)

var resolution = regexp.MustCompile(`\.(\d{3,5})x\d{3,5}$`)

// pretty turns "autumn-stillness.3840x2160.mp4" into "Autumn stillness" and "4K".
func pretty(path string) (name, res string) {
	name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if m := resolution.FindStringSubmatch(name); m != nil {
		name = strings.TrimSuffix(name, m[0])
		switch w, _ := strconv.Atoi(m[1]); {
		case w >= 3840:
			res = "4K"
		case w >= 2560:
			res = "2K"
		case w >= 1920:
			res = "HD"
		}
	}
	name = strings.NewReplacer("-", " ", "_", " ").Replace(name)
	r, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r)) + name[size:], res
}

// fit cuts or pads plain text to exactly n cells.
func fit(s string, n int) string {
	if lipgloss.Width(s) > n {
		r := []rune(s)
		for len(r) > 0 && lipgloss.Width(string(r))+1 > n {
			r = r[:len(r)-1]
		}
		s = string(r) + "…"
	}
	return s + strings.Repeat(" ", max(n-lipgloss.Width(s), 0))
}

// slotCard shows what one slot is set to; the active one has the accent border.
func (m model) slotCard(i, width int) string {
	head := []string{"▣ Hintergrund", "☾ Schoner"}[i]
	what, how := "aus", ""
	switch v := *m.cfg.slot(i); v {
	case "":
	case random:
		what, how = "–", "Zufall pro Tag"
		if p := pick(v, m.videos, today()); p != "" {
			what, _ = pretty(p)
		}
	default:
		what, _ = pretty(v)
		how = "fest"
	}
	style, headStyle := card, soft
	if i == m.slot {
		style, headStyle = card.BorderForeground(accent), title
	}
	inner := width - 4
	return style.Width(width - 2).Render(headStyle.Render(fit(head, inner)) + "\n" +
		strong.Render(fit(what, inner)) + "\n" + soft.Render(fit(how, inner)))
}

func keys(pairs []string, width int) string {
	var lines []string
	line := ""
	for i := 0; i+1 < len(pairs); i += 2 {
		item := title.Render(pairs[i]) + " " + soft.Render(pairs[i+1])
		if line != "" && lipgloss.Width(line)+3+lipgloss.Width(item) > width {
			lines, line = append(lines, line), ""
		}
		if line != "" {
			line += "   "
		}
		line += item
	}
	return strings.Join(append(lines, line), "\n")
}

func (m model) View() string {
	width := min(max(m.width, 30), 100)
	inner := width - 2 // one cell of margin on each side

	var folders []string
	for _, f := range m.cfg.Folders {
		folders = append(folders, fmt.Sprintf("%s (%d)", filepath.Base(f), len(scan([]string{f}))))
	}
	list := "noch keiner"
	if len(folders) > 0 {
		list = strings.Join(folders, ", ")
	}

	head := title.Render("wallctl") + soft.Render(fit("  Videos für Schreibtisch und Schoner", inner-7))
	left := inner / 2
	cards := lipgloss.JoinHorizontal(lipgloss.Top, m.slotCard(0, left), m.slotCard(1, inner-left))

	var section string
	var rows []string // plain text, fitted below
	var help []string
	switch m.view {
	case viewBrowse:
		section = m.cwd
		for _, e := range m.entries {
			rows = append(rows, e.label)
		}
		help = []string{"enter", "öffnen/nehmen", "leertaste", "Ordner nehmen", "←", "hoch", "esc", "zurück"}
	case viewRemove:
		section = "Welchen Ordner aus der Liste nehmen? Dateien bleiben."
		rows = m.cfg.Folders
		help = []string{"enter", "entfernen", "esc", "zurück"}
	default:
		section = "Ordner: " + list
		help = []string{"enter", "wählen", "tab", "Platz", "r", "Zufall", "o", "aus",
			"a", "Ordner dazu", "x", "Ordner weg", "q", "Ende"}
		for _, v := range m.videos {
			name, res := pretty(v)
			dot := "  "
			if v == pick(*m.cfg.slot(m.slot), m.videos, today()) {
				dot = "● "
			}
			meta := fmt.Sprintf("  %2s  %-3s ", res, strings.ToLower(strings.TrimPrefix(filepath.Ext(v), ".")))
			rows = append(rows, fit(dot+name, inner-2-lipgloss.Width(meta))+meta)
		}
	}
	foot := keys(help, inner)
	if m.status != "" {
		foot = mark.Render(fit(m.status, inner)) + "\n" + foot
	}

	// head, blank, cards, blank, section, rule, [list], counter, foot
	room := max(m.height-lipgloss.Height(cards)-lipgloss.Height(foot)-6, 1)
	from := max(0, m.cursor-room+1)
	var body []string
	for i := from; i < len(rows) && i < from+room; i++ {
		text := fit(rows[i], inner-2)
		switch {
		case i == m.cursor:
			body = append(body, row.Render("› "+text))
		case m.view == viewBrowse && m.entries[i].path == "":
			body = append(body, soft.Render("  "+text))
		case strings.HasPrefix(text, "● "):
			body = append(body, "  "+mark.Render(text))
		default:
			body = append(body, "  "+text)
		}
	}
	if len(rows) == 0 {
		body = append(body, soft.Render(fit("  Noch keine Videos. Mit a einen Ordner hinzufügen.", inner)))
	}
	for len(body) < room {
		body = append(body, "")
	}
	counter := ""
	if len(rows) > room {
		counter = fmt.Sprintf("%d von %d", m.cursor+1, len(rows))
	}

	out := strings.Join([]string{
		head, "", cards, "", strong.Render(fit(section, inner)), soft.Render(strings.Repeat("─", inner)),
		strings.Join(body, "\n"), soft.Render(fmt.Sprintf("%*s", inner, counter)), foot,
	}, "\n")
	return lipgloss.NewStyle().PaddingLeft(1).Render(out)
}
