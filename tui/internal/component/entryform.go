package component

import (
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

var (
	entryTypes   = []string{"win", "blocker", "shoutout", "learning", "delivery"}
	impactLevels = []string{"team", "org", "cross-org"}
)

type EntryFormField int

const (
	FieldContent EntryFormField = iota
	FieldEntryType
	FieldBucket
	FieldImpact
	FieldShoutout
	FieldSubmit
)

type EntryForm struct {
	content        textarea.Model
	shoutoutPerson textinput.Model
	entryType      int
	bucket         int
	impact         int
	buckets        []db.Bucket
	focusedField   EntryFormField
	editingID      string
	width, height  int
}

func NewEntryForm(buckets []db.Bucket) EntryForm {
	ta := textarea.New()
	ta.Placeholder = "What did you ship, learn, or unblock today?"
	ta.SetWidth(50)
	ta.SetHeight(3)
	ta.Focus()

	ti := textinput.New()
	ti.Placeholder = "Person's name"
	ti.Width = 30

	return EntryForm{content: ta, shoutoutPerson: ti, buckets: buckets, focusedField: FieldContent}
}

func (f *EntryForm) SetBuckets(buckets []db.Bucket) { f.buckets = buckets }
func (f *EntryForm) SetSize(w, h int) {
	f.width = w
	f.height = h
	f.content.SetWidth(min(w-4, 60))
}

func (f *EntryForm) LoadEntry(e db.Entry) {
	f.editingID = e.ID
	f.content.SetValue(e.Content)
	for i, t := range entryTypes {
		if t == e.EntryType { f.entryType = i; break }
	}
	for i, b := range f.buckets {
		if b.ID == e.Bucket { f.bucket = i; break }
	}
	for i, l := range impactLevels {
		if l == e.ImpactLevel { f.impact = i; break }
	}
	if e.ShoutoutPerson != nil {
		f.shoutoutPerson.SetValue(*e.ShoutoutPerson)
	}
}

func (f *EntryForm) Clear() {
	f.editingID = ""
	f.content.Reset()
	f.shoutoutPerson.Reset()
	f.entryType = 0
	f.bucket = 0
	f.impact = 0
	f.focusedField = FieldContent
	f.content.Focus()
}

func (f *EntryForm) IsEditing() bool     { return f.editingID != "" }
func (f *EntryForm) EditingID() string    { return f.editingID }
func (f *EntryForm) Content() string      { return f.content.Value() }
func (f *EntryForm) SetContent(s string)  { f.content.SetValue(s) }
func (f *EntryForm) SelectedEntryType() string { return entryTypes[f.entryType] }
func (f *EntryForm) SelectedBucket() string {
	if len(f.buckets) == 0 { return "" }
	return f.buckets[f.bucket].ID
}
func (f *EntryForm) SelectedBucketName() string {
	if len(f.buckets) == 0 { return "" }
	return f.buckets[f.bucket].Name
}
func (f *EntryForm) SelectedImpact() string  { return impactLevels[f.impact] }
func (f *EntryForm) ShoutoutPerson() string  { return f.shoutoutPerson.Value() }

func (f *EntryForm) SetBucketByName(name string) {
	for i, b := range f.buckets {
		if b.Name == name { f.bucket = i; return }
	}
}
func (f *EntryForm) SetEntryType(t string) {
	for i, et := range entryTypes {
		if et == t { f.entryType = i; return }
	}
}
func (f *EntryForm) SetImpactLevel(l string) {
	for i, il := range impactLevels {
		if il == l { f.impact = i; return }
	}
}

type EntryFormSubmitMsg struct {
	EditingID, Content, EntryType, Bucket, ImpactLevel, ShoutoutPerson string
}

func (f EntryForm) Update(msg tea.Msg) (EntryForm, tea.Cmd) {
	var cmds []tea.Cmd

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "tab":
			f.nextField()
			return f, nil
		case "shift+tab":
			f.prevField()
			return f, nil
		case "left", "right":
			if f.focusedField == FieldEntryType {
				if msg.String() == "left" && f.entryType > 0 { f.entryType-- }
				if msg.String() == "right" && f.entryType < len(entryTypes)-1 { f.entryType++ }
				return f, nil
			}
			if f.focusedField == FieldBucket && len(f.buckets) > 0 {
				if msg.String() == "left" && f.bucket > 0 { f.bucket-- }
				if msg.String() == "right" && f.bucket < len(f.buckets)-1 { f.bucket++ }
				return f, nil
			}
			if f.focusedField == FieldImpact {
				if msg.String() == "left" && f.impact > 0 { f.impact-- }
				if msg.String() == "right" && f.impact < len(impactLevels)-1 { f.impact++ }
				return f, nil
			}
		case "enter":
			if f.focusedField == FieldSubmit {
				sp := f.shoutoutPerson.Value()
				return f, func() tea.Msg {
					return EntryFormSubmitMsg{
						EditingID: f.editingID, Content: f.content.Value(),
						EntryType: entryTypes[f.entryType], Bucket: f.buckets[f.bucket].ID,
						ImpactLevel: impactLevels[f.impact], ShoutoutPerson: sp,
					}
				}
			}
		}
	}

	switch f.focusedField {
	case FieldContent:
		var cmd tea.Cmd
		f.content, cmd = f.content.Update(msg)
		cmds = append(cmds, cmd)
	case FieldShoutout:
		var cmd tea.Cmd
		f.shoutoutPerson, cmd = f.shoutoutPerson.Update(msg)
		cmds = append(cmds, cmd)
	}
	return f, tea.Batch(cmds...)
}

func (f *EntryForm) nextField() {
	f.content.Blur()
	f.shoutoutPerson.Blur()
	f.focusedField++
	if f.focusedField == FieldShoutout && f.SelectedEntryType() != "shoutout" { f.focusedField++ }
	if int(f.focusedField) > int(FieldSubmit) { f.focusedField = FieldContent }
	switch f.focusedField {
	case FieldContent: f.content.Focus()
	case FieldShoutout: f.shoutoutPerson.Focus()
	}
}

func (f *EntryForm) prevField() {
	f.content.Blur()
	f.shoutoutPerson.Blur()
	f.focusedField--
	if f.focusedField == FieldShoutout && f.SelectedEntryType() != "shoutout" { f.focusedField-- }
	if f.focusedField < FieldContent { f.focusedField = FieldSubmit }
	switch f.focusedField {
	case FieldContent: f.content.Focus()
	case FieldShoutout: f.shoutoutPerson.Focus()
	}
}

func (f EntryForm) View() string {
	var s strings.Builder
	action := "New Entry"
	if f.editingID != "" { action = "Edit Entry" }
	s.WriteString(theme.SubtitleStyle.Render(action) + "\n\n")

	label := "Content"
	if f.focusedField == FieldContent { label = "Content (editing)" }
	s.WriteString(theme.HelpStyle.Render(label) + "\n" + f.content.View() + "\n\n")

	s.WriteString(theme.HelpStyle.Render("Type ←→") + "\n")
	for i, t := range entryTypes {
		if i == f.entryType {
			s.WriteString(theme.ActiveTabStyle.Render(t))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(t))
		}
	}
	s.WriteString("\n\n")

	s.WriteString(theme.HelpStyle.Render("Bucket ←→  ctrl+s suggest") + "\n")
	if len(f.buckets) > 0 {
		name := f.buckets[f.bucket].Name
		if f.focusedField == FieldBucket {
			s.WriteString(theme.ActiveTabStyle.Render(name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(name))
		}
	}
	s.WriteString("\n\n")

	s.WriteString(theme.HelpStyle.Render("Impact ←→") + "\n")
	for i, l := range impactLevels {
		if i == f.impact {
			s.WriteString(theme.ActiveTabStyle.Render(l))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(l))
		}
	}
	s.WriteString("\n\n")

	if f.SelectedEntryType() == "shoutout" {
		s.WriteString(theme.HelpStyle.Render("Shoutout Person") + "\n" + f.shoutoutPerson.View() + "\n\n")
	}

	btnStyle := theme.InactiveTabStyle
	if f.focusedField == FieldSubmit {
		btnStyle = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	}
	label2 := "[ Save ]"
	if f.editingID != "" { label2 = "[ Update ]" }
	s.WriteString(btnStyle.Render(label2))
	return s.String()
}
