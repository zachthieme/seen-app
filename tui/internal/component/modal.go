package component

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type ModalType int

const (
	ModalConfirm ModalType = iota
	ModalQuickLog
)

type Modal struct {
	visible   bool
	modalType ModalType
	title     string
	message   string
	onConfirm tea.Cmd
	form      *EntryForm
	width     int
	height    int
}

func NewModal() Modal { return Modal{} }

func (m *Modal) SetSize(w, h int) { m.width = w; m.height = h }
func (m Modal) Visible() bool     { return m.visible }

func (m *Modal) ShowConfirm(title, message string, onConfirm tea.Cmd) {
	m.visible = true
	m.modalType = ModalConfirm
	m.title = title
	m.message = message
	m.onConfirm = onConfirm
}

func (m *Modal) ShowQuickLog(form *EntryForm) {
	m.visible = true
	m.modalType = ModalQuickLog
	m.form = form
	m.title = "Quick Log"
}

func (m *Modal) Hide() {
	m.visible = false
	m.form = nil
	m.onConfirm = nil
}

type ModalConfirmMsg struct{}
type ModalCancelMsg struct{}

func (m Modal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	if !m.visible { return m, nil }
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "esc":
			m.visible = false
			return m, func() tea.Msg { return ModalCancelMsg{} }
		case "y", "enter":
			if m.modalType == ModalConfirm {
				m.visible = false
				cmd := m.onConfirm
				return m, cmd
			}
		case "n":
			if m.modalType == ModalConfirm {
				m.visible = false
				return m, func() tea.Msg { return ModalCancelMsg{} }
			}
		}
	}
	if m.modalType == ModalQuickLog && m.form != nil {
		newForm, cmd := m.form.Update(msg)
		*m.form = newForm
		return m, cmd
	}
	return m, nil
}

func (m Modal) View() string {
	if !m.visible { return "" }
	var content string
	switch m.modalType {
	case ModalConfirm:
		var s strings.Builder
		s.WriteString(theme.TitleStyle.Render(m.title) + "\n\n")
		s.WriteString(m.message + "\n\n")
		s.WriteString(theme.HelpStyle.Render("y confirm  n cancel  esc cancel"))
		content = s.String()
	case ModalQuickLog:
		var s strings.Builder
		s.WriteString(theme.TitleStyle.Render(m.title) + "\n\n")
		if m.form != nil { s.WriteString(m.form.View()) }
		s.WriteString("\n\n" + theme.HelpStyle.Render("esc close"))
		content = s.String()
	}
	modalWidth := min(m.width-4, 70)
	styled := theme.ModalStyle.Width(modalWidth).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, styled)
}
