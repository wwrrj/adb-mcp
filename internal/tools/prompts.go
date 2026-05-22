package tools

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (r *registry) registerPrompts() {
	r.server.AddPrompt(&mcp.Prompt{
		Name:        "analyze_android_crash",
		Title:       "Analyze Android Crash",
		Description: "Analyze recent Android crash logs with adb-mcp context.",
		Arguments: []*mcp.PromptArgument{
			{Name: "deviceId", Description: "Optional adb device serial.", Required: false},
			{Name: "packageName", Description: "Optional package name to focus on.", Required: false},
		},
	}, r.getPrompt)

	r.server.AddPrompt(&mcp.Prompt{
		Name:        "inspect_current_app",
		Title:       "Inspect Current App",
		Description: "Inspect the current foreground app using adb-mcp tools and resources.",
		Arguments: []*mcp.PromptArgument{
			{Name: "deviceId", Description: "Optional adb device serial.", Required: false},
		},
	}, r.getPrompt)

	r.server.AddPrompt(&mcp.Prompt{
		Name:        "collect_bug_report_context",
		Title:       "Collect Bug Report Context",
		Description: "Collect a compact Android bug report context with device info, current app, logcat, and screenshot.",
		Arguments: []*mcp.PromptArgument{
			{Name: "deviceId", Description: "Optional adb device serial.", Required: false},
			{Name: "packageName", Description: "Optional package name to focus on.", Required: false},
		},
	}, r.getPrompt)
}

func (r *registry) getPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	args := req.Params.Arguments
	deviceID := strings.TrimSpace(args["deviceId"])
	packageName := strings.TrimSpace(args["packageName"])

	var text string
	var desc string
	switch req.Params.Name {
	case "analyze_android_crash":
		desc = "Analyze recent Android crash logs."
		text = crashPrompt(deviceID, packageName)
	case "inspect_current_app":
		desc = "Inspect the current foreground Android app."
		text = inspectCurrentAppPrompt(deviceID)
	case "collect_bug_report_context":
		desc = "Collect Android bug report context."
		text = bugReportPrompt(deviceID, packageName)
	default:
		return nil, mcp.ResourceNotFoundError(req.Params.Name)
	}
	return &mcp.GetPromptResult{
		Description: desc,
		Messages: []*mcp.PromptMessage{{
			Role:    mcp.Role("user"),
			Content: &mcp.TextContent{Text: text},
		}},
	}, nil
}

func crashPrompt(deviceID, packageName string) string {
	return strings.TrimSpace(`Use adb-mcp to analyze the recent Android crash.

Steps:
1. Call adb_devices and resolve the target device.` + deviceHint(deviceID) + `
2. Read adb_device_info and adb_current_app.
3. Call adb_logcat with filter "AndroidRuntime:E *:S" and exclude noisy framework lines if needed.
4. If packageName is provided, focus on matching process, package, stack frames, and fatal exception blocks.` + packageHint(packageName) + `
5. Report the likely crashing component, exception type, top app frames, trigger context, and next debugging action.

Keep the answer evidence-first. Quote short log snippets only when they identify the failing class, method, or exception.`)
}

func inspectCurrentAppPrompt(deviceID string) string {
	return strings.TrimSpace(`Use adb-mcp to inspect the current foreground Android app.

Steps:
1. Call adb_devices and resolve the target device.` + deviceHint(deviceID) + `
2. Call adb_current_app.
3. Call adb_device_info for device/build context.
4. Call adb_screenshot to capture the current UI.
5. Optionally call adb_logcat with a small line count if runtime context is needed.

Summarize the foreground package/activity, visible screen state, relevant device/build details, and any suspicious runtime clues.`)
}

func bugReportPrompt(deviceID, packageName string) string {
	return strings.TrimSpace(`Use adb-mcp to collect a compact Android bug report context.

Collect:
1. adb_devices.` + deviceHint(deviceID) + `
2. adb_device_info.
3. adb_current_app.
4. adb_logcat with 500 recent lines, using exclude/excludeRegex to remove noise when needed.
5. adb_screenshot.
6. adb_list_packages with keyword if a packageName is provided.` + packageHint(packageName) + `

Return a concise report with device/build, current app, screenshot path, log highlights, and recommended next commands. Do not run destructive app actions.`)
}

func deviceHint(deviceID string) string {
	if deviceID == "" {
		return ""
	}
	return "\nTarget deviceId: " + deviceID + "."
}

func packageHint(packageName string) string {
	if packageName == "" {
		return ""
	}
	return "\nTarget packageName: " + packageName + "."
}
