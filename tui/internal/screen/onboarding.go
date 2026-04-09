package screen

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type Onboarding struct {
	db        *db.DB
	step      int
	fields    []textinput.Model
	focused   int
	entryForm component.EntryForm
	width     int
	height    int
	err       string
}

func NewOnboarding(database *db.DB) *Onboarding {
	nameInput := textinput.New()
	nameInput.Placeholder = "Your name"
	nameInput.Focus()

	roleInput := textinput.New()
	roleInput.Placeholder = "Your role (e.g. Senior Software Engineer)"

	managerInput := textinput.New()
	managerInput.Placeholder = "Your manager's name"

	providerInput := textinput.New()
	providerInput.Placeholder = "ollama or anthropic"
	providerInput.SetValue("ollama")

	modelInput := textinput.New()
	modelInput.Placeholder = "Model name (e.g. llama3)"
	modelInput.SetValue("llama3")

	hostInput := textinput.New()
	hostInput.Placeholder = "Ollama host (default: http://localhost:11434)"
	hostInput.SetValue("http://localhost:11434")

	apiKeyInput := textinput.New()
	apiKeyInput.Placeholder = "Anthropic API key (if using anthropic)"
	apiKeyInput.EchoMode = textinput.EchoPassword

	buckets, _ := database.ListBuckets()

	return &Onboarding{
		db:        database,
		fields:    []textinput.Model{nameInput, roleInput, managerInput, providerInput, modelInput, hostInput, apiKeyInput},
		entryForm: component.NewEntryForm(buckets),
	}
}

func (o *Onboarding) Init() tea.Cmd { return textinput.Blink }
func (o *Onboarding) SetSize(w, h int) {
	o.width = w
	o.height = h
	o.entryForm.SetSize(w-8, h-8)
}

func (o *Onboarding) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return o, tea.Quit
		case "esc":
			if o.step > 0 {
				o.step--
				o.focusStepFields()
				return o, nil
			}
		case "enter":
			return o.handleEnter()
		case "tab":
			return o.handleTab(1)
		case "shift+tab":
			return o.handleTab(-1)
		}
	case component.EntryFormSubmitMsg:
		return o.handleFirstEntry(msg)
	}

	if o.step < 2 {
		start, end := o.stepRange()
		for i := start; i < end; i++ {
			var cmd tea.Cmd
			o.fields[i], cmd = o.fields[i].Update(msg)
			if cmd != nil {
				return o, cmd
			}
		}
	} else {
		var cmd tea.Cmd
		o.entryForm, cmd = o.entryForm.Update(msg)
		return o, cmd
	}
	return o, nil
}

func (o *Onboarding) handleEnter() (app.Screen, tea.Cmd) {
	switch o.step {
	case 0:
		if o.fields[0].Value() == "" {
			o.err = "Name is required"
			return o, nil
		}
		o.db.SetSetting("user_name", o.fields[0].Value())
		o.db.SetSetting("user_role", o.fields[1].Value())
		o.db.SetSetting("manager_name", o.fields[2].Value())
		o.step = 1
		o.err = ""
		o.focusStepFields()
	case 1:
		provider := o.fields[3].Value()
		if provider != "ollama" && provider != "anthropic" {
			o.err = "Provider must be 'ollama' or 'anthropic'"
			return o, nil
		}
		o.db.SetSetting("ai_provider", provider)
		o.db.SetSetting("ai_model", o.fields[4].Value())
		o.db.SetSetting("ollama_host", o.fields[5].Value())
		if provider == "anthropic" && o.fields[6].Value() != "" {
			o.db.SetSetting("anthropic_api_key", o.fields[6].Value())
		}
		o.step = 2
		o.err = ""
	}
	return o, nil
}

func (o *Onboarding) handleFirstEntry(msg component.EntryFormSubmitMsg) (app.Screen, tea.Cmd) {
	if msg.Content == "" {
		o.err = "Enter some content for your first log entry"
		return o, nil
	}
	var sp *string
	if msg.ShoutoutPerson != "" {
		sp = &msg.ShoutoutPerson
	}
	_, err := o.db.CreateEntry(db.CreateEntryParams{
		Content:        msg.Content,
		EntryType:      msg.EntryType,
		Bucket:         msg.Bucket,
		ImpactLevel:    msg.ImpactLevel,
		ShoutoutPerson: sp,
	})
	if err != nil {
		o.err = "Failed to save entry: " + err.Error()
		return o, nil
	}
	o.db.SetSetting("onboarded", "true")
	return o, func() tea.Msg { return app.OnboardingCompleteMsg{} }
}

func (o *Onboarding) handleTab(dir int) (app.Screen, tea.Cmd) {
	if o.step == 2 {
		return o, nil
	}
	start, end := o.stepRange()
	count := end - start
	o.fields[start+o.focused].Blur()
	o.focused += dir
	if o.focused >= count {
		o.focused = 0
	} else if o.focused < 0 {
		o.focused = count - 1
	}
	o.fields[start+o.focused].Focus()
	return o, textinput.Blink
}

func (o *Onboarding) stepRange() (int, int) {
	switch o.step {
	case 0:
		return 0, 3
	case 1:
		return 3, 7
	default:
		return 0, 0
	}
}

func (o *Onboarding) focusStepFields() {
	for i := range o.fields {
		o.fields[i].Blur()
	}
	o.focused = 0
	start, _ := o.stepRange()
	o.fields[start].Focus()
}

func (o *Onboarding) View() string {
	var s strings.Builder
	title := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).MarginBottom(1)
	s.WriteString(title.Render("Welcome to Seen") + "\n")
	s.WriteString(theme.HelpStyle.Render("Do great work. Make sure it's Seen.") + "\n\n")

	steps := []string{"Profile", "AI Setup", "First Entry"}
	for i, name := range steps {
		if i == o.step {
			s.WriteString(theme.ActiveTabStyle.Render(name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(name))
		}
	}
	s.WriteString("\n\n")

	switch o.step {
	case 0:
		s.WriteString(theme.SubtitleStyle.Render("Tell us about yourself") + "\n\n")
		for i, label := range []string{"Name", "Role", "Manager"} {
			s.WriteString(theme.HelpStyle.Render(label) + "\n" + o.fields[i].View() + "\n\n")
		}
		s.WriteString(theme.HelpStyle.Render("tab next field  enter continue"))
	case 1:
		s.WriteString(theme.SubtitleStyle.Render("Configure AI Provider") + "\n\n")
		for i, label := range []string{"Provider", "Model", "Ollama Host", "API Key"} {
			s.WriteString(theme.HelpStyle.Render(label) + "\n" + o.fields[i+3].View() + "\n\n")
		}
		s.WriteString(theme.HelpStyle.Render("tab next field  enter continue  esc back"))
	case 2:
		s.WriteString(theme.SubtitleStyle.Render("Log your first entry") + "\n\n")
		s.WriteString(o.entryForm.View() + "\n\n")
		s.WriteString(theme.HelpStyle.Render("esc back"))
	}

	if o.err != "" {
		s.WriteString("\n" + theme.ErrorStyle.Render(o.err))
	}
	return lipgloss.Place(o.width, o.height, lipgloss.Center, lipgloss.Center,
		lipgloss.NewStyle().Width(60).Padding(2).Render(s.String()))
}
