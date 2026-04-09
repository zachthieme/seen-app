package screen

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/theme"
)

type amplifyTab int

const (
	tabBragDoc amplifyTab = iota
	tabQuarterly
	tabAsk
)

var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

type Amplify struct {
	db         *db.DB
	aiProvider func() (ai.Provider, error)
	tab        amplifyTab
	quarter    int
	year       int
	month      int
	streamView component.StreamView
	chat       component.Chat
	cancel     context.CancelFunc
	genID      string
	width, height int
	status     string
	statusErr  bool
}

func NewAmplify(database *db.DB, aiProvider func() (ai.Provider, error)) *Amplify {
	now := time.Now()
	return &Amplify{
		db:         database,
		aiProvider: aiProvider,
		quarter:    int(now.Month()-1) / 3,
		year:       now.Year(),
		streamView: component.NewStreamView(),
		chat:       component.NewChat(),
	}
}

func (a *Amplify) Init() tea.Cmd { return tea.Batch(a.streamView.Init(), a.chat.Init()) }
func (a *Amplify) SetSize(w, h int) {
	a.width = w
	a.height = h
	a.streamView.SetSize(w-4, h-10)
	a.chat.SetSize(w-4, h-6)
}
func (a *Amplify) quarterLabel() string { return fmt.Sprintf("Q%d", a.quarter+1) }
func (a *Amplify) quarterMonths() [3]int {
	base := a.quarter * 3
	return [3]int{base + 1, base + 2, base + 3}
}
func (a *Amplify) currentMonthNum() int { return a.quarterMonths()[a.month] }

func (a *Amplify) Update(msg tea.Msg) (app.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case app.StreamChunkMsg:
		if a.tab == tabAsk {
			a.chat.AppendChunk(msg.Chunk)
		} else {
			a.streamView.AppendChunk(msg.Chunk)
		}
		return a, nil
	case app.StreamDoneMsg:
		if msg.Err != nil {
			a.status = "Generation failed: " + msg.Err.Error()
			a.statusErr = true
		}
		if a.tab == tabAsk {
			a.chat.FinishStreaming()
		} else {
			a.streamView.FinishStreaming(msg.Output)
			a.genID = msg.ID
		}
		return a, nil
	case component.ChatSendMsg:
		return a, a.sendChat(msg.Content)
	case tea.KeyMsg:
		switch msg.String() {
		case "1":
			a.tab = tabBragDoc
			return a, nil
		case "2":
			a.tab = tabQuarterly
			return a, nil
		case "3":
			a.tab = tabAsk
			return a, nil
		case "ctrl+g":
			return a, a.generate()
		case "ctrl+s":
			if a.genID != "" && !a.streamView.IsStreaming() {
				return a, a.saveGeneration()
			}
		case "ctrl+d":
			if !a.streamView.IsStreaming() && a.streamView.Content() != "" {
				return a, a.exportToFile()
			}
		case "left":
			if a.tab == tabBragDoc && a.month > 0 {
				a.month--
			}
			return a, nil
		case "right":
			if a.tab == tabBragDoc && a.month < 2 {
				a.month++
			}
			return a, nil
		case "[":
			if a.quarter > 0 {
				a.quarter--
				a.month = 0
			}
			return a, nil
		case "]":
			if a.quarter < 3 {
				a.quarter++
				a.month = 0
			}
			return a, nil
		case "{":
			a.year--
			return a, nil
		case "}":
			a.year++
			return a, nil
		case "esc":
			if a.cancel != nil {
				a.cancel()
				a.cancel = nil
			}
			return a, nil
		}
	}
	var cmd tea.Cmd
	if a.tab == tabAsk {
		a.chat, cmd = a.chat.Update(msg)
	} else {
		a.streamView, cmd = a.streamView.Update(msg)
	}
	return a, cmd
}

func (a *Amplify) generate() tea.Cmd {
	if a.cancel != nil {
		a.cancel()
	}
	switch a.tab {
	case tabBragDoc:
		return a.generateBragMonth()
	case tabQuarterly:
		return a.generateQuarterly()
	default:
		return nil
	}
}

func (a *Amplify) generateBragMonth() tea.Cmd {
	a.streamView.StartStreaming()
	a.status = ""
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	monthNum := a.currentMonthNum()
	year := a.year
	quarter := a.quarterLabel()
	dbRef := a.db
	providerFn := a.aiProvider
	return func() tea.Msg {
		start := time.Date(year, time.Month(monthNum), 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(year, time.Month(monthNum)+1, 1, 0, 0, 0, 0, time.UTC)
		entries, err := dbRef.ListEntriesByDateRange(start.Format(time.RFC3339), end.Format(time.RFC3339))
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		if len(entries) == 0 {
			return app.StreamDoneMsg{Output: "No entries for " + monthNames[monthNum-1] + " " + fmt.Sprint(year)}
		}
		hash := contentHash(entries)
		cached, _ := dbRef.GetGeneration(db.GetGenerationParams{Type: "brag_month", Year: &year, Month: &monthNum})
		if cached != nil && cached.ContentHash != nil && *cached.ContentHash == hash {
			return app.StreamDoneMsg{ID: cached.ID, Output: cached.Output}
		}
		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		bucketNames, _ := dbRef.BucketNameMap()
		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{Name: settings["user_name"], Role: settings["user_role"], Manager: settings["manager_name"]}
		prompt := ai.BuildBragMonthPrompt(toPromptEntries(entries), monthNames[monthNum-1], year, user, bucketNames)
		var output strings.Builder
		err = provider.Stream(ctx, prompt, func(chunk string) { output.WriteString(chunk) })
		fullOutput := output.String()
		id, _ := dbRef.SaveGeneration(db.SaveGenerationParams{
			Type: "brag_month", Quarter: quarter, Year: year, Month: &monthNum, ContentHash: hash, Output: fullOutput,
		})
		return app.StreamDoneMsg{ID: id, Output: fullOutput, Err: err}
	}
}

func (a *Amplify) generateQuarterly() tea.Cmd {
	a.streamView.StartStreaming()
	a.status = ""
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	year := a.year
	quarter := a.quarterLabel()
	qIdx := a.quarter
	dbRef := a.db
	providerFn := a.aiProvider
	return func() tea.Msg {
		months := [3]int{qIdx*3 + 1, qIdx*3 + 2, qIdx*3 + 3}
		start := time.Date(year, time.Month(months[0]), 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(year, time.Month(months[2])+1, 1, 0, 0, 0, 0, time.UTC)
		entries, err := dbRef.ListEntriesByDateRange(start.Format(time.RFC3339), end.Format(time.RFC3339))
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		if len(entries) == 0 {
			return app.StreamDoneMsg{Output: "No entries for " + quarter + " " + fmt.Sprint(year)}
		}
		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{Name: settings["user_name"], Role: settings["user_role"], Manager: settings["manager_name"]}
		prompt := ai.BuildQuarterlyPrompt(toPromptEntries(entries), quarter, year, user)
		var output strings.Builder
		err = provider.Stream(ctx, prompt, func(chunk string) { output.WriteString(chunk) })
		fullOutput := output.String()
		id, _ := dbRef.SaveGeneration(db.SaveGenerationParams{Type: "quarterly", Quarter: quarter, Year: year, Output: fullOutput})
		return app.StreamDoneMsg{ID: id, Output: fullOutput, Err: err}
	}
}

func (a *Amplify) sendChat(content string) tea.Cmd {
	a.chat.StartStreaming()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	dbRef := a.db
	providerFn := a.aiProvider
	mode := a.chat.Mode()
	messages := a.chat.Messages()
	return func() tea.Msg {
		provider, err := providerFn()
		if err != nil {
			return app.StreamDoneMsg{Err: err}
		}
		entries, _ := dbRef.ListEntries(db.ListEntriesParams{})
		settings, _ := dbRef.GetAllSettings()
		user := ai.UserContext{Name: settings["user_name"], Role: settings["user_role"], Manager: settings["manager_name"]}
		system := ai.BuildAskSystemPrompt(toPromptEntries(entries), mode, user)
		var output strings.Builder
		err = provider.StreamChat(ctx, system, messages, func(chunk string) { output.WriteString(chunk) })
		return app.StreamDoneMsg{Output: output.String(), Err: err}
	}
}

func (a *Amplify) saveGeneration() tea.Cmd {
	id := a.genID
	output := a.streamView.Content()
	dbRef := a.db
	return func() tea.Msg {
		dbRef.UpdateGenerationOutput(id, output)
		return app.StatusMsg{Text: "Saved"}
	}
}

func (a *Amplify) exportToFile() tea.Cmd {
	content := a.streamView.Content()
	quarter := a.quarterLabel()
	year := a.year
	return func() tea.Msg {
		filename := fmt.Sprintf("seen_%s_%d.txt", quarter, year)
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			return app.StatusMsg{Text: "Export failed: " + err.Error(), IsError: true}
		}
		return app.StatusMsg{Text: "Exported to " + filename}
	}
}

func (a *Amplify) View() string {
	var s strings.Builder
	tabs := []struct {
		name string
		id   amplifyTab
	}{{"1 Brag Doc", tabBragDoc}, {"2 Quarterly", tabQuarterly}, {"3 Ask", tabAsk}}
	for _, t := range tabs {
		if t.id == a.tab {
			s.WriteString(theme.ActiveTabStyle.Render(t.name))
		} else {
			s.WriteString(theme.InactiveTabStyle.Render(t.name))
		}
	}
	s.WriteString("\n\n")
	if a.tab != tabAsk {
		s.WriteString(fmt.Sprintf("  %s %d  ", a.quarterLabel(), a.year))
		s.WriteString(theme.HelpStyle.Render("[/] quarter  {/} year") + "\n")
		if a.tab == tabBragDoc {
			months := a.quarterMonths()
			for i, m := range months {
				name := monthNames[m-1][:3]
				if i == a.month {
					s.WriteString(theme.ActiveTabStyle.Render(name))
				} else {
					s.WriteString(theme.InactiveTabStyle.Render(name))
				}
			}
			s.WriteString("  " + theme.HelpStyle.Render("←→ month") + "\n")
		}
		s.WriteString("\n")
	}
	switch a.tab {
	case tabBragDoc, tabQuarterly:
		s.WriteString(a.streamView.View() + "\n\n")
		s.WriteString(theme.HelpStyle.Render("ctrl+g generate  ctrl+s save  ctrl+d export  esc cancel"))
	case tabAsk:
		s.WriteString(a.chat.View())
	}
	if a.status != "" {
		s.WriteString("\n")
		if a.statusErr {
			s.WriteString(theme.ErrorStyle.Render(a.status))
		} else {
			s.WriteString(theme.SuccessStyle.Render(a.status))
		}
	}
	return theme.ContentStyle.Width(a.width).Render(s.String())
}

func toPromptEntries(entries []db.Entry) []ai.PromptEntry {
	result := make([]ai.PromptEntry, len(entries))
	for i, e := range entries {
		sp := ""
		if e.ShoutoutPerson != nil {
			sp = *e.ShoutoutPerson
		}
		result[i] = ai.PromptEntry{
			ID:             e.ID,
			Content:        e.Content,
			EntryType:      e.EntryType,
			Bucket:         e.Bucket,
			ImpactLevel:    e.ImpactLevel,
			CreatedAt:      e.CreatedAt,
			ShoutoutPerson: sp,
		}
	}
	return result
}

func contentHash(entries []db.Entry) string {
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.ID)
		b.WriteString(e.Content)
	}
	h := sha256.Sum256([]byte(b.String()))
	return fmt.Sprintf("%x", h)
}
