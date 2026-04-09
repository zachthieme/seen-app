package screen

import (
	"context"
	"encoding/json"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type logFocus int

const (
	logFocusList logFocus = iota
	logFocusForm
)

type Log struct {
	db          *db.DB
	aiProvider  func() (ai.Provider, error)
	list        component.EntryList
	form        component.EntryForm
	modal       component.Modal
	focus       logFocus
	status      string
	statusErr   bool
	highlightID string
	width, height int
}

func NewLog(database *db.DB, aiProvider func() (ai.Provider, error)) *Log {
	buckets, _ := database.ListBuckets()
	return &Log{db: database, aiProvider: aiProvider, list: component.NewEntryList(), form: component.NewEntryForm(buckets), modal: component.NewModal()}
}

type logEntriesMsg struct{ entries []db.Entry }
type logBucketsMsg struct{ buckets []db.Bucket }
type logSuggestMsg struct{ bucket, entryType, impact string }
type logCorrectMsg struct{ content string }
type logErrorMsg struct{ err string }

func (l *Log) Init() tea.Cmd { return tea.Batch(l.loadEntries, l.loadBuckets) }
func (l *Log) SetSize(w, h int) {
	l.width = w
	l.height = h
	listWidth := w * 2 / 5
	l.list.SetSize(listWidth, h-4)
	l.form.SetSize(w-listWidth-2, h-4)
	l.modal.SetSize(w, h)
}
func (l *Log) SetHighlightEntry(id string) { l.highlightID = id }

func (l *Log) loadEntries() tea.Msg {
	entries, _ := l.db.ListEntries(db.ListEntriesParams{})
	return logEntriesMsg{entries: entries}
}
func (l *Log) loadBuckets() tea.Msg {
	buckets, _ := l.db.ListBuckets()
	return logBucketsMsg{buckets: buckets}
}

func (l *Log) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	if l.modal.Visible() {
		var cmd tea.Cmd
		l.modal, cmd = l.modal.Update(msg)
		return l, cmd
	}

	switch msg := msg.(type) {
	case logEntriesMsg:
		l.list.SetEntries(msg.entries)
		if l.highlightID != "" {
			l.list.SelectByID(l.highlightID)
			l.highlightID = ""
		}
	case logBucketsMsg:
		l.form = component.NewEntryForm(msg.buckets)
		l.form.SetSize(l.width*3/5-2, l.height-4)
	case logSuggestMsg:
		l.form.SetBucketByName(msg.bucket)
		l.form.SetEntryType(msg.entryType)
		l.form.SetImpactLevel(msg.impact)
		l.status = "AI suggestion applied"
		l.statusErr = false
	case logCorrectMsg:
		l.form.SetContent(msg.content)
		l.status = "Spelling corrected"
		l.statusErr = false
	case logErrorMsg:
		l.status = msg.err
		l.statusErr = true
	case app.RefreshDataMsg:
		l.form.Clear()
		l.focus = logFocusList
		l.list.SetFocused(true)
		return l, l.loadEntries
	case component.EntryFormSubmitMsg:
		return l, l.handleSubmit(msg)
	case component.EntrySelectedMsg:
		l.form.LoadEntry(msg.Entry)
		l.focus = logFocusForm
		l.list.SetFocused(false)
	case component.EntryDeleteRequestMsg:
		entry := msg.Entry
		l.modal.ShowConfirm("Delete Entry", "Delete \""+truncate(entry.Content, 40)+"\"?",
			func() tea.Msg { l.db.DeleteEntry(entry.ID); return app.RefreshDataMsg{} })
	case component.ModalCancelMsg:
		// dismissed
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s":
			if l.focus == logFocusForm && l.form.Content() != "" {
				return l, l.suggestBucket
			}
		case "ctrl+a":
			if l.focus == logFocusForm && l.form.Content() != "" {
				return l, l.correctSpelling
			}
		case "tab":
			if l.focus == logFocusList {
				l.focus = logFocusForm
				l.list.SetFocused(false)
			} else {
				var cmd tea.Cmd
				l.form, cmd = l.form.Update(msg)
				return l, cmd
			}
			return l, nil
		case "esc":
			if l.focus == logFocusForm {
				l.focus = logFocusList
				l.list.SetFocused(true)
				l.form.Clear()
				return l, nil
			}
		case "n":
			if l.focus == logFocusList {
				l.focus = logFocusForm
				l.list.SetFocused(false)
				l.form.Clear()
				return l, nil
			}
		}
	}

	switch l.focus {
	case logFocusList:
		l.list.SetFocused(true)
		var cmd tea.Cmd
		l.list, cmd = l.list.Update(msg)
		return l, cmd
	case logFocusForm:
		var cmd tea.Cmd
		l.form, cmd = l.form.Update(msg)
		return l, cmd
	}
	return l, nil
}

func (l *Log) handleSubmit(msg component.EntryFormSubmitMsg) tea.Cmd {
	return func() tea.Msg {
		if msg.Content == "" {
			return logErrorMsg{err: "Content is required"}
		}
		var sp *string
		if msg.ShoutoutPerson != "" {
			sp = &msg.ShoutoutPerson
		}
		if msg.EditingID != "" {
			_, err := l.db.UpdateEntry(msg.EditingID, db.UpdateEntryParams{
				Content:        &msg.Content,
				EntryType:      &msg.EntryType,
				Bucket:         &msg.Bucket,
				ImpactLevel:    &msg.ImpactLevel,
				ShoutoutPerson: sp,
			})
			if err != nil {
				return logErrorMsg{err: "Update failed: " + err.Error()}
			}
		} else {
			_, err := l.db.CreateEntry(db.CreateEntryParams{
				Content:        msg.Content,
				EntryType:      msg.EntryType,
				Bucket:         msg.Bucket,
				ImpactLevel:    msg.ImpactLevel,
				ShoutoutPerson: sp,
			})
			if err != nil {
				return logErrorMsg{err: "Save failed: " + err.Error()}
			}
		}
		return app.RefreshDataMsg{}
	}
}

func (l *Log) suggestBucket() tea.Msg {
	provider, err := l.aiProvider()
	if err != nil {
		return logErrorMsg{err: "AI unavailable: " + err.Error()}
	}
	prompt := ai.BuildSuggestPrompt(l.form.Content())
	result, err := provider.Complete(context.Background(), prompt)
	if err != nil {
		return logErrorMsg{err: "AI suggestion failed: " + err.Error()}
	}
	var suggestion struct {
		Bucket      string `json:"bucket"`
		EntryType   string `json:"entry_type"`
		ImpactLevel string `json:"impact_level"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(result)), &suggestion); err != nil {
		return logErrorMsg{err: "Could not parse AI suggestion"}
	}
	return logSuggestMsg{bucket: suggestion.Bucket, entryType: suggestion.EntryType, impact: suggestion.ImpactLevel}
}

func (l *Log) correctSpelling() tea.Msg {
	provider, err := l.aiProvider()
	if err != nil {
		return logErrorMsg{err: "AI unavailable: " + err.Error()}
	}
	prompt := ai.BuildCorrectPrompt(l.form.Content())
	result, err := provider.Complete(context.Background(), prompt)
	if err != nil {
		return logErrorMsg{err: "Spelling correction failed: " + err.Error()}
	}
	return logCorrectMsg{content: strings.TrimSpace(result)}
}

func (l *Log) View() string {
	listPane := lipgloss.NewStyle().Width(l.width*2/5).Height(l.height-4).
		BorderStyle(lipgloss.NormalBorder()).BorderRight(true).BorderForeground(theme.Subtle).
		Render(l.list.View())
	formPane := lipgloss.NewStyle().Width(l.width*3/5).Height(l.height-4).Padding(0, 2).Render(l.form.View())
	main := lipgloss.JoinHorizontal(lipgloss.Top, listPane, formPane)

	var statusBar string
	if l.status != "" {
		if l.statusErr {
			statusBar = theme.ErrorStyle.Render(l.status)
		} else {
			statusBar = theme.SuccessStyle.Render(l.status)
		}
	}
	help := theme.HelpStyle.Render("tab switch pane  n new  esc back to list  ctrl+s suggest  ctrl+a correct  d delete")
	content := lipgloss.JoinVertical(lipgloss.Left, main, statusBar, help)
	if l.modal.Visible() {
		return l.modal.View()
	}
	return content
}
