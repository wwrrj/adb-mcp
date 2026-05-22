package tools

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"adb-mcp/internal/util"
)

type screenshotInput struct {
	DeviceID   string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	OutputPath string `json:"outputPath,omitempty" jsonschema:"optional local PNG output path"`
}

type screenrecordInput struct {
	DeviceID    string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	DurationSec int    `json:"durationSec,omitempty" jsonschema:"recording duration in seconds"`
	OutputPath  string `json:"outputPath,omitempty" jsonschema:"optional local MP4 output path"`
}

func (r *registry) registerMediaTools() {
	addTool[screenshotInput](r, "adb_screenshot", "Capture the Android screen to a local PNG file using exec-out, with a controlled fallback.", func(ctx context.Context, in screenshotInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		localPath, err := mediaPath(in.OutputPath, r.cfg.OutputDir, "screenshots", ".png")
		if err != nil {
			return util.Fail(err)
		}
		if err := util.EnsureParent(localPath); err != nil {
			return util.Fail(util.Wrap(util.CodeADBFailed, "failed to create screenshot directory", err))
		}
		data, err := r.adb.ExecOut(ctx, deviceID, "screencap", "-p")
		if err == nil && len(data) > 0 {
			if err := os.WriteFile(localPath, data, 0644); err != nil {
				return util.Fail(util.Wrap(util.CodeADBFailed, "failed to write screenshot file", err))
			}
			return util.OK(map[string]any{"localPath": localPath, "mimeType": "image/png"})
		}
		remote := "/sdcard/mcp_screenshot_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".png"
		if _, e := r.adb.RunShell(ctx, deviceID, "screencap", "-p", remote); e != nil {
			if err != nil {
				return util.Fail(err)
			}
			return util.Fail(e)
		}
		defer r.adb.RunShell(ctx, deviceID, "rm", remote)
		if _, e := r.adb.RunADB(ctx, deviceID, "pull", remote, localPath); e != nil {
			return util.Fail(e)
		}
		return util.OK(map[string]any{"localPath": localPath, "mimeType": "image/png"})
	})

	addTool[screenrecordInput](r, "adb_screenrecord", "Record the Android screen and pull the MP4 to a local file.", func(ctx context.Context, in screenrecordInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		duration := in.DurationSec
		if duration <= 0 {
			duration = 10
		}
		if duration > r.cfg.MaxScreenrecordDurationSec {
			duration = r.cfg.MaxScreenrecordDurationSec
		}
		localPath, err := mediaPath(in.OutputPath, r.cfg.OutputDir, "recordings", ".mp4")
		if err != nil {
			return util.Fail(err)
		}
		if err := util.EnsureParent(localPath); err != nil {
			return util.Fail(util.Wrap(util.CodeADBFailed, "failed to create recording directory", err))
		}
		remote := "/sdcard/mcp_record_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".mp4"
		timeout := time.Duration(duration+10) * time.Second
		if _, err := r.adb.RunShellWithTimeout(ctx, timeout, deviceID, "screenrecord", "--time-limit", strconv.Itoa(duration), remote); err != nil {
			return util.Fail(err)
		}
		defer r.adb.RunShell(ctx, deviceID, "rm", remote)
		if _, err := r.adb.RunADB(ctx, deviceID, "pull", remote, localPath); err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"localPath": localPath, "durationSec": duration, "mimeType": "video/mp4"})
	})
}

func mediaPath(inputPath, outputDir, subdir, ext string) (string, error) {
	if inputPath != "" {
		return util.AbsClean(inputPath)
	}
	base := filepath.Join(outputDir, subdir, util.TimestampName(ext))
	return filepath.Abs(filepath.Clean(base))
}
