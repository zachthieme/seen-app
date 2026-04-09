package component

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type EntryList struct {
	entries []db.Entry
	cursor  int
	offset  int
	height  int
	width   int
	focused bool
}

func NewEntryList() EntryList { return EntryList{} }

func (l *EntryList) SetEntries(entries []db.Entry) {
	l.entries = entries
	if l.cursor >= len(entries) { l.cursor = max(0, len(entries)-1) }
}
func (l *EntryList) SetSize(w, h int)   { l.width = w; l.height = h }
func (l *EntryList) SetFocused(f bool)   { l.focused = f }
func (l EntryList) Focused() bool        { return l.focused }
func (l EntryList) Entries() []db.Entry  { return l.entries }

func (l EntryList) SelectedEntry() *db.Entry {
	if len(l.entries) == 0 { return nil }
	return &l.entries[l.cursor]
}

func (l *EntryList) SelectByID(id string) {
	for i, e := range l.entries {
		if e.ID == id { l.cursor = i; break }
	}
}

type EntrySelectedMsg struct{ Entry db.Entry }
type EntryDeleteRequestMsg struct{ Entry db.Entry }

func (l EntryList) Update(msg tea.Msg) (EntryList, tea.Cmd) {
	if !l.focused || len(l.entries) == 0 { return l, nil }
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "up", "k":
			if l.cursor > 0 {
				l.cursor--
				if l.cursor < l.offset { l.offset = l.cursor }
			}
		case "down", "j":
			if l.cursor < len(l.entries)-1 {
				l.cursor++
				visible := l.visibleCount()
				if l.cursor >= l.offset+visible { l.offset = l.cursor - visible + 1 }
			}
		case "enter":
			return l, func() tea.Msg { return EntrySelectedMsg{Entry: l.entries[l.cursor]} }
		case "d":
			return l, func() tea.Msg { return EntryDeleteRequestMsg{Entry: l.entries[l.cursor]} }
		}
	}
	return l, nil
}

func (l EntryList) visibleCount() int {
	if l.height <= 0 { return 10 }
	return max(1, (l.height-2)/3)
}

func (l EntryList) View() string {
	if len(l.entries) == 0 {
		return theme.HelpStyle.Render("  No entries yet. Press ctrl+n to log your first win.")
	}
	var lines []string
	visible := l.visibleCount()
	end := min(l.offset+visible, len(l.entries))
	for i := l.offset; i < end; i++ {
		e := l.entries[i]
		selected := i == l.cursor && l.focused
		content := truncate(e.Content, max(20, l.width-10))
		badge := theme.EntryTypeBadge(e.EntryType)
		impact := theme.ImpactBadge(e.ImpactLevel)
		date := ""
		if len(e.CreatedAt) >= 10 { date = e.CreatedAt[:10] }

		line1 := fmt.Sprintf("  %s %s  %s", badge, impact, date)
		line2 := fmt.Sprintf("  %s", content)
		if selected {
			style := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
			line1 = style.Render("▸ " + line1[2:])
			line2 = style.Render("  " + content)
		}
		lines = append(lines, line1, line2, "")
	}
	if len(l.entries) > visible {
		lines = append(lines, theme.HelpStyle.Render(fmt.Sprintf("  %d/%d entries", l.cursor+1, len(l.entries))))
	}
	return strings.Join(lines, "\n")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen { return s }
	return s[:maxLen-3] + "..."
}
