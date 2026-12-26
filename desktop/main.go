package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/amirali4602/ACDownloader/desktop/acquisition"
	"github.com/amirali4602/ACDownloader/desktop/history"
	"github.com/amirali4602/ACDownloader/desktop/processing"
	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/jobs"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var frontend embed.FS

func main() {
	storeDir, err := jobs.DefaultStoreDir()
	if err != nil {
		log.Fatal("initialize job history: ", err)
	}
	store, err := jobs.NewStore(storeDir)
	if err != nil {
		log.Fatal("initialize job history: ", err)
	}
	historyReader, err := app.NewJobHistoryService(store)
	if err != nil {
		log.Fatal("initialize job history: ", err)
	}
	historyService := history.NewService(historyReader)

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("resolve user home directory: ", err)
	}
	outputDir := filepath.Join(home, "Downloads", "ACDownloader")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		log.Fatal("initialize download output directory: ", err)
	}

	transport := &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: transport}
	recordingDownloader := downloader.New(client)
	downloadService, err := app.NewTrackedDownloadService(recordingDownloader, store, nil)
	if err != nil {
		log.Fatal("initialize download service: ", err)
	}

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
	acquisitionService, err := acquisition.NewService(
		downloadService, store, historyService, applicationInstance.Event, outputDir,
	)
	if err != nil {
		log.Fatal("initialize desktop acquisition: ", err)
	}
	applicationInstance.RegisterService(application.NewService(acquisitionService))

	processingService, err := processing.NewService(
		store, app.NewInspectService(), app.NewValidateService(), app.NewPublishService(),
		outputDir, nil,
	)
	if err != nil {
		log.Fatal("initialize desktop processing: ", err)
	}
	applicationInstance.RegisterService(application.NewService(processingService))

	applicationInstance.OnShutdown(func() {
		processingService.Shutdown()
		acquisitionService.Shutdown()
		transport.CloseIdleConnections()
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
