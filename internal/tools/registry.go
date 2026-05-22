package tools

import (
	"context"
	"fmt"
	"os"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/config"
	"adb-mcp/internal/util"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type registry struct {
	server *mcp.Server
	adb    *adb.Client
	cfg    config.Config
}

func RegisterAll(server *mcp.Server, adbClient *adb.Client, cfg config.Config) error {
	r := &registry{server: server, adb: adbClient, cfg: cfg}
	r.registerDeviceTools()
	r.registerShellTools()
	r.registerLogcatTools()
	r.registerFileTools()
	r.registerAppTools()
	r.registerMediaTools()
	r.registerInputTools()
	r.registerResources()
	r.registerPrompts()
	return nil
}

func addTool[In any](r *registry, name, description string, handler func(context.Context, In) map[string]any) {
	mcp.AddTool[In, map[string]any](r.server, &mcp.Tool{Name: name, Description: description}, func(ctx context.Context, _ *mcp.CallToolRequest, input In) (result *mcp.CallToolResult, output map[string]any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				fmt.Fprintf(os.Stderr, "panic in tool %s: %v\n", name, rec)
				output = util.Fail(util.NewError(util.CodeADBFailed, "tool handler panicked", map[string]any{"tool": name, "panic": fmt.Sprint(rec)}))
			}
		}()
		return nil, handler(ctx, input), nil
	})
}
