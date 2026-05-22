package tools

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"adb-mcp/internal/util"
)

type logcatInput struct {
	DeviceID     string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	Lines        int    `json:"lines,omitempty" jsonschema:"number of lines to read; defaults to 300"`
	Filter       string `json:"filter,omitempty" jsonschema:"optional logcat filter args such as AndroidRuntime:E *:S"`
	Exclude      string `json:"exclude,omitempty" jsonschema:"drop lines containing this substring, like grep -v"`
	ExcludeRegex string `json:"excludeRegex,omitempty" jsonschema:"drop lines matching this regular expression, like grep -v -E"`
	TimeoutMs    int    `json:"timeoutMs,omitempty" jsonschema:"optional timeout in milliseconds"`
}

func (r *registry) registerLogcatTools() {
	addTool[logcatInput](r, "adb_logcat", "Read recent logcat output with adb logcat -d -t. Filter args are split safely without shell. exclude/excludeRegex remove matching lines locally like grep -v.", func(ctx context.Context, in logcatInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		lines := in.Lines
		if lines <= 0 {
			lines = 300
		}
		if lines > r.cfg.MaxLogcatLines {
			lines = r.cfg.MaxLogcatLines
		}
		args := []string{"logcat", "-d", "-t", strconv.Itoa(lines)}
		if strings.TrimSpace(in.Filter) != "" {
			args = append(args, strings.Fields(in.Filter)...)
		}
		timeout := time.Duration(r.cfg.DefaultTimeoutMs) * time.Millisecond
		if in.TimeoutMs > 0 {
			timeout = time.Duration(in.TimeoutMs) * time.Millisecond
		}
		res, err := r.adb.RunADBWithTimeout(ctx, timeout, deviceID, args...)
		if err != nil {
			return util.Fail(err)
		}
		text, originalCount, excludedCount, err := applyLogcatExclude(res.Stdout, in.Exclude, in.ExcludeRegex)
		if err != nil {
			return util.Fail(err)
		}
		count := countLines(text)
		out, err := r.logcatOutput(text, count, originalCount, excludedCount)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(out)
	})

	addTool[deviceIDInput](r, "adb_logcat_clear", "Clear device logcat buffer with adb logcat -c.", func(ctx context.Context, in deviceIDInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		if _, err := r.adb.RunADB(ctx, deviceID, "logcat", "-c"); err != nil {
			return util.Fail(err)
		}
		return util.OK(nil)
	})
}

func (r *registry) logcatOutput(text string, lineCount, originalCount, excludedCount int) (map[string]any, error) {
	out := map[string]any{
		"lineCount":         lineCount,
		"originalLineCount": originalCount,
		"excludedLineCount": excludedCount,
		"byteCount":         len([]byte(text)),
	}
	maxInline := r.cfg.MaxInlineLogcatBytes
	if maxInline <= 0 {
		maxInline = 128 * 1024
	}
	if len([]byte(text)) <= maxInline {
		out["logs"] = text
		out["truncated"] = false
		return out, nil
	}
	localPath := filepath.Join(r.cfg.OutputDir, "logcat", util.TimestampName(".txt"))
	if err := util.EnsureParent(localPath); err != nil {
		return nil, util.Wrap(util.CodeADBFailed, "failed to create logcat output directory", err)
	}
	if err := os.WriteFile(localPath, []byte(text), 0644); err != nil {
		return nil, util.Wrap(util.CodeADBFailed, "failed to write logcat output file", err)
	}
	out["logs"] = previewText(text, 16*1024)
	out["localPath"] = localPath
	out["truncated"] = true
	out["message"] = "logcat output exceeded maxInlineLogcatBytes; full logs were written to localPath"
	return out, nil
}

func applyLogcatExclude(text, exclude, excludeRegex string) (string, int, int, error) {
	exclude = strings.TrimSpace(exclude)
	excludeRegex = strings.TrimSpace(excludeRegex)
	if strings.TrimSpace(text) == "" {
		return text, 0, 0, nil
	}
	var re *regexp.Regexp
	if excludeRegex != "" {
		compiled, err := regexp.Compile(excludeRegex)
		if err != nil {
			return "", 0, 0, util.NewError(util.CodeInvalidArgument, "excludeRegex is invalid", map[string]any{"excludeRegex": excludeRegex, "cause": err.Error()})
		}
		re = compiled
	}
	lines := strings.Split(strings.TrimRight(text, "\r\n"), "\n")
	if exclude == "" && re == nil {
		return text, len(lines), 0, nil
	}
	kept := make([]string, 0, len(lines))
	excluded := 0
	for _, line := range lines {
		if exclude != "" && strings.Contains(line, exclude) {
			excluded++
			continue
		}
		if re != nil && re.MatchString(line) {
			excluded++
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return "", len(lines), excluded, nil
	}
	return strings.Join(kept, "\n") + "\n", len(lines), excluded, nil
}

func countLines(text string) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	return len(strings.Split(strings.TrimRight(text, "\r\n"), "\n"))
}

func previewText(text string, maxBytes int) string {
	if len([]byte(text)) <= maxBytes {
		return text
	}
	data := []byte(text)
	return string(data[:maxBytes]) + "\n...[truncated; see localPath for full logcat output]\n"
}
