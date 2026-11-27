package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"prime-generator/cli"
	"prime-generator/config"
	"prime-generator/db"
	"prime-generator/handler"
	"prime-generator/view"

	"github.com/gin-gonic/gin"
)

func main() {
	// Check if invoked in CLI mode (explicit "cli" subcommand or flags like -start, -s, -h, --help)
	isServerCommand := false
	isCLICommand := false

	if len(os.Args) > 1 {
		firstArg := os.Args[1]
		if firstArg == "server" || firstArg == "--server" || firstArg == "-server" {
			isServerCommand = true
		} else if firstArg == "cli" || firstArg == "--cli" || strings.HasPrefix(firstArg, "-") {
			isCLICommand = true
		}
	}

	if isCLICommand && !isServerCommand {
		cliArgs := os.Args[1:]
		if len(cliArgs) > 0 && (cliArgs[0] == "cli" || cliArgs[0] == "--cli") {
			cliArgs = cliArgs[1:]
		}

		h := handler.NewHandler()
		defer func() {
			if h.GetDB() != nil {
				_ = h.GetDB().Close()
			}
		}()
		c := cli.NewCLI(h)
		if err := c.Run(cliArgs); err != nil {
			os.Exit(1)
		}
		return
	}

	// Server mode
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("error while loading config", "error", err.Error())
		os.Exit(-1)
	}

	sqliteDB, err := db.InitSQLite(cfg.SqliteDBPath)
	if err != nil {
		slog.Error("error while initializing sqlite database", "error", err.Error())
		os.Exit(-1)
	}
	defer sqliteDB.Close()

	h := handler.NewHandler(sqliteDB)
	v := view.NewView(h)
	server := gin.Default()
	defineRoutes(server, v)

	slog.Info("Starting server", "port", cfg.Port)
	httpServer := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", cfg.Port),
		Handler: server,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("error while starting server", "error", err.Error())
			os.Exit(-1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	slog.Info("Shutting down server gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}
	slog.Info("Server shutdown successfully.")
}
