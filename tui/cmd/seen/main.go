package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/leelakumili/seen-app/tui/internal/ai"
	"github.com/leelakumili/seen-app/tui/internal/app"
	"github.com/leelakumili/seen-app/tui/internal/component"
	"github.com/leelakumili/seen-app/tui/internal/config"
	"github.com/leelakumili/seen-app/tui/internal/db"
	"github.com/leelakumili/seen-app/tui/internal/screen"
)

func main() {
	cfg := config.Parse(os.Args[1:])

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// Auto-archive old entries
	archiveDays, _ := database.GetSetting("archive_days")
	if archiveDays == "" {
		archiveDays = "90"
	}
	days := 90
	fmt.Sscanf(archiveDays, "%d", &days)
	database.ArchiveOldEntries(days)

	// AI provider factory
	aiProvider := func() (ai.Provider, error) {
		settings, _ := database.GetAllSettings()
		return ai.NewProvider(ai.ProviderConfig{
			Provider:     settings["ai_provider"],
			Model:        settings["ai_model"],
			OllamaHost:   settings["ollama_host"],
			AnthropicKey: settings["anthropic_api_key"],
		})
	}

	// Check onboarding state
	onboarded, _ := database.GetSetting("onboarded")
	needsOnboarding := onboarded != "true"

	// Build screens
	screens := map[app.ScreenID]app.Screen{
		app.ScreenHome:       screen.NewHome(database),
		app.ScreenLog:        screen.NewLog(database, aiProvider),
		app.ScreenAmplify:    screen.NewAmplify(database, aiProvider),
		app.ScreenSettings:   screen.NewSettings(database),
		app.ScreenOnboarding: screen.NewOnboarding(database),
	}

	// Set up quick-log form
	buckets, _ := database.ListBuckets()
	quickLogForm := component.NewEntryForm(buckets)

	application := app.New(app.AppConfig{
		Screens:    screens,
		Onboarding: needsOnboarding,
	})
	application.SetQuickLogForm(&quickLogForm)

	p := tea.NewProgram(application, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
