package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Jessbess228/Sync-Consulting/internal/cms"
	"github.com/Jessbess228/Sync-Consulting/internal/static"
)

// This is the whole app: load settings, attach the CMS and the website files,
// then listen until Cloud Run (or Ctrl-C) asks us to stop.
func main() {
	appRoot := getenv("APP_ROOT", ".")
	distDir := getenv("STATIC_ROOT", filepath.Join(appRoot, "website-builder"))
	port := getenv("PORT", "8080")

	config := cms.Load(appRoot)

	router := http.NewServeMux()
	cms.Mount(router, config)
	static.Mount(router, distDir)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s  layout=%s  files=%s", port, config.LayoutPath, distDir)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}

// Look up an environment variable. If it isn't set, use the fallback so the
// app still starts on a laptop without Cloud Run config.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
