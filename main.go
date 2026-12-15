// Command elms menjalankan server HTTP ELMS.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Aisyah988/elms_backend/config"
	"github.com/Aisyah988/elms_backend/routes"
	"github.com/Aisyah988/elms_backend/utils"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		utils.Log("error", "Config", err.Error())
		os.Exit(1)
	}
	utils.InitLogger(cfg.LogLevel)

	db, err := config.InitDatabase(cfg)
	if err != nil {
		utils.Log("error", "Database", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes.Setup(cfg, db),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		utils.Log("info", "Server", "berjalan di "+cfg.HTTPAddr+" env="+cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			utils.Log("error", "Server", err.Error())
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		utils.Log("error", "Shutdown", err.Error())
	}
	utils.Log("info", "Server", "berhenti")
}
