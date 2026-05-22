package adb

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	"adb-mcp/internal/config"
	"adb-mcp/internal/util"
)

type Client struct {
	ADBPath string
	Config  config.Config
}

func NewClient(cfg config.Config) *Client {
	return &Client{ADBPath: cfg.ADBPath, Config: cfg}
}

func (c *Client) CheckADB(ctx context.Context) (*ADBVersion, error) {
	res, err := c.RunADBNoDevice(ctx, "version")
	if err != nil {
		return nil, err
	}
	raw := strings.TrimSpace(res.Stdout)
	line := raw
	if idx := strings.Index(raw, "\n"); idx >= 0 {
		line = strings.TrimSpace(raw[:idx])
	}
	return &ADBVersion{Version: line, Raw: raw}, nil
}

func (c *Client) RunADB(ctx context.Context, deviceID string, args ...string) (*CommandResult, error) {
	full := make([]string, 0, len(args)+2)
	if deviceID != "" {
		full = append(full, "-s", deviceID)
	}
	full = append(full, args...)
	return c.run(ctx, c.timeout(ctx), full...)
}

func (c *Client) RunADBWithTimeout(ctx context.Context, timeout time.Duration, deviceID string, args ...string) (*CommandResult, error) {
	full := make([]string, 0, len(args)+2)
	if deviceID != "" {
		full = append(full, "-s", deviceID)
	}
	full = append(full, args...)
	return c.run(ctx, timeout, full...)
}

func (c *Client) RunADBNoDevice(ctx context.Context, args ...string) (*CommandResult, error) {
	return c.run(ctx, c.timeout(ctx), args...)
}

func (c *Client) RunShell(ctx context.Context, deviceID string, shellArgs ...string) (*CommandResult, error) {
	args := append([]string{"shell"}, shellArgs...)
	return c.RunADB(ctx, deviceID, args...)
}

func (c *Client) RunShellWithTimeout(ctx context.Context, timeout time.Duration, deviceID string, shellArgs ...string) (*CommandResult, error) {
	args := append([]string{"shell"}, shellArgs...)
	return c.RunADBWithTimeout(ctx, timeout, deviceID, args...)
}

func (c *Client) ExecOut(ctx context.Context, deviceID string, args ...string) ([]byte, error) {
	full := append([]string{"exec-out"}, args...)
	cmdArgs := make([]string, 0, len(full)+2)
	if deviceID != "" {
		cmdArgs = append(cmdArgs, "-s", deviceID)
	}
	cmdArgs = append(cmdArgs, full...)
	timeout := c.timeout(ctx)
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, c.ADBPath, cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return nil, util.NewError(util.CodeTimeout, "adb command timed out", map[string]any{"timeoutMs": timeout.Milliseconds(), "stderr": stderr.String()})
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, util.Wrap(util.CodeADBNotFound, "adb executable not found", err)
		}
		return nil, util.NewError(util.CodeADBFailed, "adb exec-out failed", map[string]any{"stderr": stderr.String(), "cause": err.Error()})
	}
	return stdout.Bytes(), nil
}

func (c *Client) Devices(ctx context.Context) ([]Device, string, error) {
	res, err := c.RunADBNoDevice(ctx, "devices", "-l")
	if err != nil {
		return nil, "", err
	}
	return ParseDevices(res.Stdout), res.Stdout, nil
}

func (c *Client) ResolveDevice(ctx context.Context, deviceID string) (string, error) {
	devices, _, err := c.Devices(ctx)
	if err != nil {
		return "", err
	}
	var ready []Device
	for _, d := range devices {
		if deviceID != "" && d.ID == deviceID {
			switch d.State {
			case "device":
				return d.ID, nil
			case "unauthorized":
				return "", util.NewError(util.CodeDeviceUnauthorized, "device is unauthorized; confirm USB debugging authorization on the Android device", map[string]any{"deviceId": d.ID})
			case "offline":
				return "", util.NewError(util.CodeDeviceOffline, "device is offline; reconnect it or restart adb server", map[string]any{"deviceId": d.ID})
			default:
				return "", util.NewError(util.CodeNoDevice, "device is not ready", map[string]any{"deviceId": d.ID, "state": d.State})
			}
		}
		if d.State == "device" {
			ready = append(ready, d)
		}
	}
	if deviceID != "" {
		return "", util.NewError(util.CodeNoDevice, "specified device was not found", map[string]any{"deviceId": deviceID})
	}
	if len(ready) == 1 {
		return ready[0].ID, nil
	}
	if len(ready) > 1 {
		ids := make([]string, 0, len(ready))
		for _, d := range ready {
			ids = append(ids, d.ID)
		}
		return "", util.NewError(util.CodeMultipleDevices, "multiple devices are connected; specify deviceId", map[string]any{"devices": ids})
	}
	for _, d := range devices {
		if d.State == "unauthorized" {
			return "", util.NewError(util.CodeDeviceUnauthorized, "device is unauthorized; confirm USB debugging authorization on the Android device", map[string]any{"deviceId": d.ID})
		}
		if d.State == "offline" {
			return "", util.NewError(util.CodeDeviceOffline, "device is offline; reconnect it or restart adb server", map[string]any{"deviceId": d.ID})
		}
	}
	return "", util.NewError(util.CodeNoDevice, "no ready Android device found", nil)
}

func (c *Client) run(ctx context.Context, timeout time.Duration, args ...string) (*CommandResult, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, c.ADBPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := &CommandResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: 0}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return result, util.NewError(util.CodeTimeout, "adb command timed out", map[string]any{"timeoutMs": timeout.Milliseconds(), "args": args, "stderr": result.Stderr})
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return result, util.Wrap(util.CodeADBNotFound, "adb executable not found", err)
		}
		return result, util.NewError(util.CodeADBFailed, "adb command failed", map[string]any{"exitCode": result.ExitCode, "stderr": result.Stderr, "args": args})
	}
	return result, nil
}

func (c *Client) timeout(_ context.Context) time.Duration {
	ms := c.Config.DefaultTimeoutMs
	if ms <= 0 {
		ms = 10000
	}
	return time.Duration(ms) * time.Millisecond
}
