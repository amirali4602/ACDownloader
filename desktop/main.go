package main

import (
	"embed"
	"log"

	"github.com/amirali4602/ACDownloader/desktop/history"
	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/jobs"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var frontend embed.FS

func main() {
	historyService := newJobHistoryService()
	applicationInstance := application.New(application.Options{
		Name:        "ACDownloader",
		Description: "Adobe Connect recording downloader",
		Services: []application.Service{
			application.NewService(historyService),
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontend),
		},
	})
	applicationInstance.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "ACDownloader",
		Width:  1180,
		Height: 760,
	})
	if err := applicationInstance.Run(); err != nil {
		log.Fatal(err)
	}
}

func newJobHistoryService() *history.JobHistoryService {
	dir, err := jobs.DefaultStoreDir()
	if err != nil {
		return history.NewService(nil)
	}
	store, err := jobs.NewStore(dir)
	if err != nil {
		return history.NewService(nil)
	}
	service, err := app.NewJobHistoryService(store)
	if err != nil {
		return history.NewService(nil)
	}
	return history.NewService(service)
}
