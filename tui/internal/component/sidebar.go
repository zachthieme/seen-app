package component

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/theme"

	tea "github.com/charmbracelet/bubbletea"
)

type SidebarItem struct {
	ID   app.ScreenID
	Name string
}

type Sidebar struct {
	items   []SidebarItem
	active  app.ScreenID
	cursor  int
	focused bool
	height  int
}

func NewSidebar() Sidebar {
	return Sidebar{
		items: []SidebarItem{
			{ID: app.ScreenHome, Name: "Home"},
			{ID: app.ScreenLog, Name: "Log"},
			{ID: app.ScreenAmplify, Name: "Amplify"},
			{ID: app.ScreenSettings, Name: "Settings"},
		},
	}
}

func (s Sidebar) Focused() bool      { return s.focused }
func (s *Sidebar) SetFocused(f bool)  { s.focused = f }
func (s *Sidebar) SetHeight(h int)    { s.height = h }

func (s *Sidebar) SetActive(id app.ScreenID) {
	s.active = id
	for i, item := range s.items {
		if item.ID == id {
			s.cursor = i
			break
		}
	}
}

func (s Sidebar) Update(msg tea.Msg) (Sidebar, tea.Cmd) {
	if !s.focused {
		return s, nil
	}
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.items)-1 {
				s.cursor++
			}
		case "enter":
			return s, app.NavigateTo(s.items[s.cursor].ID)
		}
	}
	return s, nil
}

func (s Sidebar) View() string {
	var items []string
	title := theme.TitleStyle.Render("seen")
	items = append(items, title, "")

	for i, item := range s.items {
		var style lipgloss.Style
		switch {
		case item.ID == s.active:
			style = theme.SidebarActiveStyle
		case s.focused && i == s.cursor:
			style = theme.SidebarActiveStyle
		default:
			style = theme.SidebarItemStyle
		}
		prefix := "  "
		if item.ID == s.active {
			prefix = "▸ "
		}
		items = append(items, style.Render(prefix+item.Name))
	}

	if s.focused {
		items = append(items, "", theme.HelpStyle.Render("  ↑↓ navigate"))
		items = append(items, theme.HelpStyle.Render("  enter select"))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, items...)
	return theme.SidebarStyle.Height(s.height).Render(content)
}
