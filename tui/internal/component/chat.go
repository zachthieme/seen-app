package component

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type ChatMessage struct {
	Role    string
	Content string
}

type Chat struct {
	messages     []ChatMessage
	viewport     viewport.Model
	input        textarea.Model
	spinner      spinner.Model
	streaming    bool
	streamBuf    strings.Builder
	mode         string
	width        int
	height       int
	inputFocused bool
}

func NewChat() Chat {
	ta := textarea.New()
	ta.Placeholder = "Ask about your work..."
	ta.SetHeight(2)
	ta.Focus()

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return Chat{input: ta, spinner: sp, mode: "normal", inputFocused: true}
}

func (c *Chat) SetSize(w, h int) {
	c.width = w; c.height = h
	inputHeight := 4
	c.viewport = viewport.New(w, max(1, h-inputHeight-3))
	c.input.SetWidth(w - 4)
	c.renderMessages()
}

func (c *Chat) StartStreaming()                { c.streaming = true; c.streamBuf.Reset() }
func (c *Chat) AppendChunk(chunk string) {
	c.streamBuf.WriteString(chunk)
	c.renderMessages()
	c.viewport.GotoBottom()
}
func (c *Chat) FinishStreaming() {
	c.streaming = false
	content := c.streamBuf.String()
	c.streamBuf.Reset()
	if content != "" {
		c.messages = append(c.messages, ChatMessage{Role: "assistant", Content: content})
	}
	c.renderMessages()
	c.viewport.GotoBottom()
}

func (c Chat) Mode() string { return c.mode }

func (c Chat) Messages() []ai.ChatMessage {
	msgs := make([]ai.ChatMessage, len(c.messages))
	for i, m := range c.messages {
		msgs[i] = ai.ChatMessage{Role: m.Role, Content: m.Content}
	}
	return msgs
}

type ChatSendMsg struct{ Content string }

func (c Chat) Update(msg tea.Msg) (Chat, tea.Cmd) {
	var cmds []tea.Cmd
	if c.streaming {
		var cmd tea.Cmd
		c.spinner, cmd = c.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+b":
			if c.mode == "normal" { c.mode = "brag" } else { c.mode = "normal" }
			return c, nil
		case "enter":
			if !c.streaming && c.input.Value() != "" {
				content := c.input.Value()
				c.messages = append(c.messages, ChatMessage{Role: "user", Content: content})
				c.input.Reset()
				c.renderMessages()
				c.viewport.GotoBottom()
				return c, func() tea.Msg { return ChatSendMsg{Content: content} }
			}
		}
	}
	if c.inputFocused {
		var cmd tea.Cmd
		c.input, cmd = c.input.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		var cmd tea.Cmd
		c.viewport, cmd = c.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}
	return c, tea.Batch(cmds...)
}

func (c *Chat) renderMessages() {
	var parts []string
	for _, m := range c.messages {
		switch m.Role {
		case "user":
			styled := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("You: ")
			parts = append(parts, styled+m.Content)
		case "assistant":
			styled := lipgloss.NewStyle().Bold(true).Foreground(theme.Success).Render("Seen AI: ")
			parts = append(parts, styled+m.Content)
		}
		parts = append(parts, "")
	}
	if c.streaming {
		prefix := lipgloss.NewStyle().Bold(true).Foreground(theme.Success).Render("Seen AI: ")
		if c.streamBuf.Len() > 0 {
			parts = append(parts, prefix+c.streamBuf.String())
		} else {
			parts = append(parts, prefix+c.spinner.View()+" thinking...")
		}
	}
	c.viewport.SetContent(strings.Join(parts, "\n"))
}

func (c Chat) View() string {
	modeLabel := theme.HelpStyle.Render(fmt.Sprintf("mode: %s  ctrl+b toggle", c.mode))
	return lipgloss.JoinVertical(lipgloss.Left, c.viewport.View(), modeLabel, c.input.View())
}

func (c Chat) Init() tea.Cmd { return c.spinner.Tick }
