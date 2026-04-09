package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type App struct {
	screens      map[ScreenID]Screen
	active       ScreenID
	sidebar      Sidebar
	modal        component.Modal
	quickLogForm *component.EntryForm
	sidebarFocus bool
	status       string
	statusErr    bool
	width        int
	height       int
	onboarding   bool
}

type AppConfig struct {
	Screens    map[ScreenID]Screen
	Onboarding bool
}

func New(cfg AppConfig) App {
	sidebar := NewSidebar()
	startScreen := ScreenHome
	if cfg.Onboarding {
		startScreen = ScreenOnboarding
	}
	sidebar.SetActive(startScreen)
	return App{
		screens: cfg.Screens, active: startScreen, sidebar: sidebar,
		modal: component.NewModal(), onboarding: cfg.Onboarding,
	}
}

func (a App) Init() tea.Cmd {
	if screen, ok := a.screens[a.active]; ok {
		return screen.Init()
	}
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.resizeAll()
		return a, nil
	case tea.KeyMsg:
		if !a.modal.Visible() {
			switch msg.String() {
			case "ctrl+c":
				return a, tea.Quit
			case "q":
				if !a.onboarding && a.sidebarFocus {
					return a, tea.Quit
				}
			case "ctrl+n":
				if !a.onboarding && a.quickLogForm != nil {
					a.modal.ShowQuickLog(a.quickLogForm)
					return a, nil
				}
			}
			if msg.String() == "tab" && !a.onboarding {
				a.sidebarFocus = !a.sidebarFocus
				a.sidebar.SetFocused(a.sidebarFocus)
				return a, nil
			}
		}
	case NavigateMsg:
		return a.switchScreen(msg.Screen)
	case NavigateToEntryMsg:
		a.active = ScreenLog
		a.sidebar.SetActive(ScreenLog)
		a.onboarding = false
		if screen, ok := a.screens[ScreenLog]; ok {
			if setter, ok := screen.(interface{ SetHighlightEntry(string) }); ok {
				setter.SetHighlightEntry(msg.EntryID)
			}
			return a, screen.Init()
		}
		return a, nil
	case OnboardingCompleteMsg:
		a.onboarding = false
		return a.switchScreen(ScreenHome)
	case StatusMsg:
		a.status = msg.Text
		a.statusErr = msg.IsError
		return a, nil
	case component.EntryFormSubmitMsg:
		a.modal.Hide()
		if screen, ok := a.screens[ScreenLog]; ok {
			var cmd tea.Cmd
			a.screens[ScreenLog], cmd = screen.Update(msg)
			cmds = append(cmds, cmd)
		}
		return a, tea.Batch(cmds...)
	}

	if a.modal.Visible() {
		var cmd tea.Cmd
		a.modal, cmd = a.modal.Update(msg)
		cmds = append(cmds, cmd)
		return a, tea.Batch(cmds...)
	}

	if a.sidebarFocus && !a.onboarding {
		var cmd tea.Cmd
		a.sidebar, cmd = a.sidebar.Update(msg)
		cmds = append(cmds, cmd)
	}

	if screen, ok := a.screens[a.active]; ok {
		newScreen, cmd := screen.Update(msg)
		a.screens[a.active] = newScreen
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a App) View() string {
	if a.width == 0 || a.height == 0 {
		return "Loading..."
	}

	screen, ok := a.screens[a.active]
	if !ok {
		return "Unknown screen"
	}

	if a.onboarding {
		if a.modal.Visible() {
			return a.modal.View()
		}
		return screen.View()
	}

	sidebarView := a.sidebar.View()
	contentView := screen.View()
	main := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, contentView)

	if a.status != "" {
		var statusView string
		if a.statusErr {
			statusView = theme.ErrorStyle.Render(a.status)
		} else {
			statusView = theme.SuccessStyle.Render(a.status)
		}
		main = lipgloss.JoinVertical(lipgloss.Left, main, statusView)
	}

	if a.modal.Visible() {
		return a.modal.View()
	}

	return main
}

func (a *App) switchScreen(id ScreenID) (App, tea.Cmd) {
	a.active = id
	a.sidebar.SetActive(id)
	a.sidebarFocus = false
	a.sidebar.SetFocused(false)
	a.status = ""
	if screen, ok := a.screens[id]; ok {
		return *a, screen.Init()
	}
	return *a, nil
}

func (a *App) resizeAll() {
	contentWidth := a.width - theme.SidebarWidth - 2
	contentHeight := a.height - 2
	a.sidebar.SetHeight(a.height - 2)
	a.modal.SetSize(a.width, a.height)
	for _, screen := range a.screens {
		if a.onboarding {
			screen.SetSize(a.width, a.height)
		} else {
			screen.SetSize(contentWidth, contentHeight)
		}
	}
}

func (a *App) SetQuickLogForm(form *component.EntryForm) {
	a.quickLogForm = form
}
