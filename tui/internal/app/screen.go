package app

import tea "github.com/charmbracelet/bubbletea"

type ScreenID int

const (
	ScreenHome ScreenID = iota
	ScreenLog
	ScreenAmplify
	ScreenSettings
	ScreenOnboarding
)

func (s ScreenID) String() string {
	switch s {
	case ScreenHome:
		return "Home"
	case ScreenLog:
		return "Log"
	case ScreenAmplify:
		return "Amplify"
	case ScreenSettings:
		return "Settings"
	case ScreenOnboarding:
		return "Onboarding"
	default:
		return "Unknown"
	}
}

type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Screen, tea.Cmd)
	View() string
	SetSize(width, height int)
}
