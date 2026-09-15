package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pingdotgg/t3code-vango/app/routes"
	"github.com/vango-go/vango"
)

func main() {
	devMode := os.Getenv("VANGO_DEV") == "1"

	app, err := vango.New(vango.Config{
		Session: vango.SessionConfig{
			ResumeWindow: vango.ResumeWindow(30 * time.Second),
		},
		Static: vango.StaticConfig{
			Dir:    "public",
			Prefix: "/",
		},
		DevMode: devMode,
	})
	if err != nil {
		slog.Error("failed to create app", "error", err)
		os.Exit(1)
	}

	routes.Register(app)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	addr := ":" + port

	slog.Info("starting server", "addr", addr)
	if err := app.Run(ctx, addr); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
