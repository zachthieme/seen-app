package component

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type StreamView struct {
	viewport  viewport.Model
	spinner   spinner.Model
	content   strings.Builder
	streaming bool
	editing   bool
	width     int
	height    int
}

func NewStreamView() StreamView {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	return StreamView{spinner: sp}
}

func (v *StreamView) SetSize(w, h int) {
	v.width = w; v.height = h
	v.viewport = viewport.New(w, h)
	v.viewport.SetContent(v.content.String())
}

func (v *StreamView) StartStreaming()       { v.content.Reset(); v.streaming = true; v.editing = false }
func (v *StreamView) AppendChunk(chunk string) {
	v.content.WriteString(chunk)
	v.viewport.SetContent(v.content.String())
	v.viewport.GotoBottom()
}
func (v *StreamView) FinishStreaming(fullOutput string) {
	v.streaming = false
	v.content.Reset()
	v.content.WriteString(fullOutput)
	v.viewport.SetContent(fullOutput)
}
func (v *StreamView) SetContent(s string) {
	v.content.Reset()
	v.content.WriteString(s)
	v.viewport.SetContent(s)
}
func (v StreamView) Content() string    { return v.content.String() }
func (v StreamView) IsStreaming() bool   { return v.streaming }
func (v StreamView) IsEditing() bool     { return v.editing }
func (v *StreamView) ToggleEdit()        { v.editing = !v.editing }

func (v StreamView) Update(msg tea.Msg) (StreamView, tea.Cmd) {
	var cmds []tea.Cmd
	if v.streaming {
		var cmd tea.Cmd
		v.spinner, cmd = v.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}
	var cmd tea.Cmd
	v.viewport, cmd = v.viewport.Update(msg)
	cmds = append(cmds, cmd)
	return v, tea.Batch(cmds...)
}

func (v StreamView) View() string {
	if v.streaming && v.content.Len() == 0 {
		return v.spinner.View() + " Generating..."
	}
	header := ""
	if v.streaming {
		header = theme.StreamingStyle.Render(v.spinner.View()+" streaming...") + "\n"
	}
	return header + v.viewport.View()
}

func (v StreamView) Init() tea.Cmd { return v.spinner.Tick }
