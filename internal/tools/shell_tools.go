package tools

import (
	"context"
	"time"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"
)

type shellInput struct {
	DeviceID  string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	Command   string `json:"command" jsonschema:"safe shell command, simple space-separated arguments only"`
	TimeoutMs int    `json:"timeoutMs,omitempty" jsonschema:"optional timeout in milliseconds"`
}

func (r *registry) registerShellTools() {
	addTool[shellInput](r, "adb_shell", "Run a conservative allowlisted adb shell command. Dangerous commands and shell metacharacters are rejected.", func(ctx context.Context, in shellInput) map[string]any {
		var err error
		if r.cfg.AllowDangerousCommands {
			err = adb.ValidateShellCommandSyntax(in.Command)
		} else {
			err = adb.ValidateShellCommand(in.Command)
		}
		if err != nil {
			return util.Fail(err)
		}
		args, err := adb.SplitShellCommand(in.Command)
		if err != nil {
			return util.Fail(err)
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		timeout := time.Duration(r.cfg.DefaultTimeoutMs) * time.Millisecond
		if in.TimeoutMs > 0 {
			timeout = time.Duration(in.TimeoutMs) * time.Millisecond
		}
		res, err := r.adb.RunShellWithTimeout(ctx, timeout, deviceID, args...)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"stdout": res.Stdout, "stderr": res.Stderr, "exitCode": res.ExitCode})
	})
}
