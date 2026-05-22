package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/config"
	"adb-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()
	cfg, cfgPath, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}
	if cfgPath != "" {
		fmt.Fprintf(os.Stderr, "loaded config: %s\n", cfgPath)
	}
	client := adb.NewClient(cfg)
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "adb-mcp",
		Title:   "ADB MCP Server",
		Version: "0.1.0",
	}, nil)
	if err := tools.RegisterAll(server, client, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "failed to register tools: %v\n", err)
		os.Exit(1)
	}
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		if strings.Contains(err.Error(), "EOF") || strings.Contains(err.Error(), "server is closing") {
			return
		}
		fmt.Fprintf(os.Stderr, "mcp server stopped: %v\n", err)
		os.Exit(1)
	}
}
