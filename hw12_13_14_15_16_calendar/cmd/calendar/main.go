package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/app"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/logger"
	server "github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/server/http"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage/factory"
)

var configFile string

func init() {
	flag.StringVar(&configFile, "config", "/etc/calendar/config.toml", "Path to configuration file")
}

func main() {

	flag.Parse()

	if flag.Arg(0) == "version" {
		printVersion()
		return
	}

	config, err := config.NewConfig(configFile)
	if err != nil {
		os.Exit(1)
	}
	fmt.Printf("Loaded config: %+v\n", config)
	logg := logger.New(&config.Logger)

	rootCtx := context.Background()

	st, err := factory.NewStorage(&config.DB, logg)
	if err != nil {
		os.Exit(1)
	}

	if err := st.Connect(rootCtx); err != nil {
		logg.Error(rootCtx, fmt.Sprintf("failed to start db conn: %v", err))
		os.Exit(1)
	}
	defer st.Close(rootCtx)

	calendar := app.New(logg, st)

	server := server.NewServer(config.Server, logg, calendar)

	ctx, cancel := signal.NotifyContext(rootCtx,
		syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()

	go func() {
		<-ctx.Done()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
		defer cancel()

		if err := server.Stop(ctx); err != nil {
			logg.Error(ctx, "failed to stop http server: "+err.Error())
		}
	}()

	logg.Info(rootCtx, "calendar is running...")

	if err := server.Start(rootCtx); err != nil {
		logg.Error(rootCtx, fmt.Sprintf("server error: %v", err))
		cancel()
		os.Exit(1) //nolint:gocritic
	}
}
