package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sentinelforge/edr-agent/internal/agent"
	"github.com/sentinelforge/edr-agent/internal/config"
	"github.com/sentinelforge/edr-agent/internal/logging"
	"github.com/sentinelforge/edr-agent/internal/service"
)

var (
	version = "0.1.0"
	commit  = "dev"
)

func main() {
	configPath := flag.String("config", config.DefaultPath(), "path to agent configuration file")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("SentinelForge EDR Agent %s (%s)\n", version, commit)
		return
	}

	if service.IsWindowsService() {
		if err := service.Run("SentinelForgeAgent", *configPath, version); err != nil {
			log.Fatalf("service failed: %v", err)
		}
		return
	}

	if err := runConsole(*configPath, version); err != nil {
		log.Fatalf("agent failed: %v", err)
	}
}

func runConsole(configPath, agentVersion string) error {
	cfg, err := config.LoadOrCreate(configPath)
	if err != nil {
		return err
	}

	logger, closeLog, err := logging.New(cfg.LogPath(), cfg.LogLevel)
	if err != nil {
		return err
	}
	defer closeLog()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runner, err := agent.New(cfg, configPath, agentVersion, logger)
	if err != nil {
		return err
	}
	return runner.Run(ctx)
}
