package gui

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"

	"github.com/bragemusic/bragemusic/internal/app"
	"github.com/bragemusic/bragemusic/internal/assethandler"
	"github.com/bragemusic/bragemusic/pkg/client"
	"github.com/bragemusic/bragemusic/pkg/config"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

func Run(ctx context.Context, logger *slog.Logger, cfg config.ClientConfig, assets embed.FS) {
	logger.Info("Starting Brage Music GUI")

	// FIXME: Sync Daemon needs to use wails app context to be able to finish a sync if user quits
	aC := client.NewAuthClient(ctx, cfg.ClientConfig(), logger.Handler())

	app := app.New(aC, cfg, logger.Handler())

	assetHandler := assethandler.New(cfg, aC.ServerClient())

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", cfg.General.AssetsPort))
	if err != nil {
		log.Fatal(err)
	}

	go http.Serve(ln, &assetHandler)

	lo := linux.Options{
		WebviewGpuPolicy: linux.WebviewGpuPolicyAlways,
	}
	// Create application with options
	err = wails.Run(&options.App{
		Title: "Brage Music",
		// Width:  1024,
		// Height: 768,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: &assetHandler,
		},
		// BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
		Linux: &lo,
	})
	if err != nil {
		logger.Error("could not run main app", "error", err.Error())
		return
	}
}
