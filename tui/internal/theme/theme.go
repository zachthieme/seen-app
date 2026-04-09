package theme

import "github.com/charmbracelet/lipgloss"

var (
	Accent        = lipgloss.AdaptiveColor{Light: "#B8860B", Dark: "#DAA520"}
	Subtle        = lipgloss.AdaptiveColor{Light: "#666666", Dark: "#999999"}
	Error         = lipgloss.AdaptiveColor{Light: "#CC0000", Dark: "#FF6666"}
	Success       = lipgloss.AdaptiveColor{Light: "#008800", Dark: "#66CC66"}
	WinColor      = lipgloss.AdaptiveColor{Light: "#008800", Dark: "#66CC66"}
	BlockerColor  = lipgloss.AdaptiveColor{Light: "#CC0000", Dark: "#FF6666"}
	ShoutoutColor = lipgloss.AdaptiveColor{Light: "#6600CC", Dark: "#CC99FF"}
	LearningColor = lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#66AAFF"}
	DeliveryColor = lipgloss.AdaptiveColor{Light: "#CC8800", Dark: "#FFCC00"}

	SidebarWidth      = 22
	SidebarStyle      = lipgloss.NewStyle().Width(SidebarWidth).BorderStyle(lipgloss.NormalBorder()).BorderRight(true).BorderForeground(Subtle).Padding(1, 1)
	SidebarItemStyle  = lipgloss.NewStyle().PaddingLeft(1)
	SidebarActiveStyle = lipgloss.NewStyle().PaddingLeft(1).Bold(true).Foreground(Accent)

	TitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(Accent).MarginBottom(1)
	SubtitleStyle = lipgloss.NewStyle().Bold(true).Foreground(Subtle)
	StatusBarStyle = lipgloss.NewStyle().MarginTop(1)
	ErrorStyle    = lipgloss.NewStyle().Foreground(Error)
	SuccessStyle  = lipgloss.NewStyle().Foreground(Success)

	FocusedInputStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(Accent).Padding(0, 1)
	BlurredInputStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(Subtle).Padding(0, 1)
	BadgeStyle        = lipgloss.NewStyle().Padding(0, 1)
	ContentStyle      = lipgloss.NewStyle().Padding(1, 2)
	HelpStyle         = lipgloss.NewStyle().Foreground(Subtle)

	ActiveTabStyle   = lipgloss.NewStyle().Bold(true).Foreground(Accent).BorderStyle(lipgloss.NormalBorder()).BorderBottom(true).BorderForeground(Accent).Padding(0, 2)
	InactiveTabStyle = lipgloss.NewStyle().Foreground(Subtle).Padding(0, 2)

	ModalStyle    = lipgloss.NewStyle().BorderStyle(lipgloss.DoubleBorder()).BorderForeground(Accent).Padding(1, 2).Width(60)
	StreamingStyle = lipgloss.NewStyle().Foreground(Subtle).Italic(true)
)

func EntryTypeBadge(entryType string) string {
	var color lipgloss.AdaptiveColor
	switch entryType {
	case "win":
		color = WinColor
	case "blocker":
		color = BlockerColor
	case "shoutout":
		color = ShoutoutColor
	case "learning":
		color = LearningColor
	case "delivery":
		color = DeliveryColor
	default:
		color = Subtle
	}
	return BadgeStyle.Foreground(color).Render(entryType)
}

func ImpactBadge(level string) string {
	return lipgloss.NewStyle().Foreground(Subtle).Render("[" + level + "]")
}
