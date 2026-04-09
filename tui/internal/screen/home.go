package screen

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type Home struct {
	db            *db.DB
	userName      string
	weekCount     int
	quarterCount  int
	recentEntries []db.Entry
	cursor        int
	width, height int
}

func NewHome(database *db.DB) *Home { return &Home{db: database} }

type homeDataMsg struct {
	userName     string
	weekCount    int
	quarterCount int
	recent       []db.Entry
}

func (h *Home) Init() tea.Cmd { return h.loadData }
func (h *Home) SetSize(w, h2 int) {
	h.width = w
	h.height = h2
}

func (h *Home) loadData() tea.Msg {
	name, _ := h.db.GetSetting("user_name")
	now := time.Now().UTC()

	weekday := now.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	weekStart := now.AddDate(0, 0, -int(weekday-time.Monday))
	weekStart = time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day(), 0, 0, 0, 0, time.UTC)
	weekEntries, _ := h.db.ListEntriesByDateRange(weekStart.Format(time.RFC3339), now.Format(time.RFC3339))

	month := now.Month()
	qStart := time.Date(now.Year(), ((month-1)/3)*3+1, 1, 0, 0, 0, 0, time.UTC)
	qEnd := qStart.AddDate(0, 3, 0)
	quarterEntries, _ := h.db.ListEntriesByDateRange(qStart.Format(time.RFC3339), qEnd.Format(time.RFC3339))

	limit := 5
	recent, _ := h.db.ListEntries(db.ListEntriesParams{Limit: &limit})

	return homeDataMsg{userName: name, weekCount: len(weekEntries), quarterCount: len(quarterEntries), recent: recent}
}

func (h *Home) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case homeDataMsg:
		h.userName = msg.userName
		h.weekCount = msg.weekCount
		h.quarterCount = msg.quarterCount
		h.recentEntries = msg.recent
	case app.RefreshDataMsg:
		return h, h.loadData
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if h.cursor > 0 {
				h.cursor--
			}
		case "down", "j":
			if h.cursor < len(h.recentEntries)-1 {
				h.cursor++
			}
		case "enter":
			if len(h.recentEntries) > 0 {
				id := h.recentEntries[h.cursor].ID
				return h, func() tea.Msg { return app.NavigateToEntryMsg{EntryID: id} }
			}
		}
	}
	return h, nil
}

func (h *Home) View() string {
	var s strings.Builder

	greeting := "Good "
	hour := time.Now().Hour()
	switch {
	case hour < 12:
		greeting += "morning"
	case hour < 17:
		greeting += "afternoon"
	default:
		greeting += "evening"
	}
	if h.userName != "" {
		greeting += ", " + h.userName
	}
	s.WriteString(theme.TitleStyle.Render(greeting) + "\n\n")

	now := time.Now()
	quarter := fmt.Sprintf("Q%d", (now.Month()-1)/3+1)
	weekStat := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("%d", h.weekCount))
	quarterStat := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(fmt.Sprintf("%d", h.quarterCount))
	s.WriteString(fmt.Sprintf("  This week: %s entries    %s total: %s entries\n\n", weekStat, quarter, quarterStat))

	s.WriteString(theme.SubtitleStyle.Render("Recent Entries") + "\n\n")

	if len(h.recentEntries) == 0 {
		s.WriteString(theme.HelpStyle.Render("  No entries yet. Press ctrl+n to log your first win."))
	} else {
		for i, e := range h.recentEntries {
			selected := i == h.cursor
			content := truncate(e.Content, max(20, h.width-30))
			badge := theme.EntryTypeBadge(e.EntryType)
			date := ""
			if len(e.CreatedAt) >= 10 {
				date = e.CreatedAt[:10]
			}
			line := fmt.Sprintf("  %s  %s  %s", badge, content, theme.HelpStyle.Render(date))
			if selected {
				line = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render(
					fmt.Sprintf("▸ %s  %s  %s", theme.EntryTypeBadge(e.EntryType), content, date))
			}
			s.WriteString(line + "\n")
		}
	}
	s.WriteString("\n" + theme.HelpStyle.Render("  ↑↓ select  enter view in log  ctrl+n quick log"))
	return theme.ContentStyle.Width(h.width).Render(s.String())
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
