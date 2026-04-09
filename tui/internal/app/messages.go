package app

import tea "github.com/charmbracelet/bubbletea"

type NavigateMsg struct{ Screen ScreenID }

func NavigateTo(id ScreenID) tea.Cmd {
	return func() tea.Msg { return NavigateMsg{Screen: id} }
}

type StreamChunkMsg struct{ Chunk string }

type StreamDoneMsg struct {
	ID     string
	Output string
	Err    error
}

type StatusMsg struct {
	Text    string
	IsError bool
}

type ShowQuickLogMsg struct{}
type OnboardingCompleteMsg struct{}
type RefreshDataMsg struct{}

type NavigateToEntryMsg struct{ EntryID string }
