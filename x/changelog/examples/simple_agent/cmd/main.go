package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	agent "github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent"
	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/config"
	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/server"
	"github.com/fatih/color"
)

func main() {
	// Parse command line flags
	cfg := parseFlags()

	// Set up logging
	setupLogging(cfg.LogLevel)

	// Display banner
	displayBanner()

	// Run the agent
	if err := runAgent(cfg); err != nil {
		color.Red("Error running agent: %v", err)
		os.Exit(1)
	}
}

func parseFlags() *config.Config {
	cfg := &config.Config{}

	// Define command line flags
	flag.StringVar(&cfg.Address, "address", ":50051", "The server address in the format of host:port")
	flag.StringVar(&cfg.LogLevel, "log-level", "info", "Log level: debug, info, warn, or error")
	flag.StringVar(&cfg.AIModel, "ai-model", "gpt-4o-mini", "AI model to use")
	flag.BoolVar(&cfg.MockAI, "mock-ai", false, "Use mock AI client instead of real API")

	p2pListen := flag.String("p2p-listen", "/ip4/0.0.0.0/tcp/0", "Multiaddresses to listen on for P2P, comma-separated")
	connect := flag.String("connect", "", "Multiaddresses to connect to, comma-separated")

	flag.Parse()

	// Parse P2P listen addresses
	if p2pListen != nil && *p2pListen != "" {
		cfg.P2PListenAddrs = strings.Split(*p2pListen, ",")
	}

	// Parse connection addresses
	if connect != nil && *connect != "" {
		cfg.ConnectAddrs = strings.Split(*connect, ",")
	}

	return cfg
}

func setupLogging(level string) {
	var logLevel slog.Level
	switch strings.ToLower(level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

func displayBanner() {
	fmt.Println()
	color.Magenta("Simple Changelog Agent - A demo implementation")
	color.Yellow("WARNING: This is a simple example and should not be used in production")
	fmt.Println()
}

func runAgent(cfg *config.Config) error {
	ctx := context.Background()

	// Create a new server with the provided configuration
	srv, err := server.NewServer(ctx, &server.ServerOptions{
		AIModel:        cfg.AIModel,
		MockAI:         cfg.MockAI,
		P2PListenAddrs: cfg.P2PListenAddrs,
	})
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}

	// Run the server
	return agent.RunServer(cfg.Address, cfg.P2PListenAddrs, cfg.ConnectAddrs, srv)
}
