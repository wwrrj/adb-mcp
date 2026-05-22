package tools

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (r *registry) registerResources() {
	r.server.AddResource(&mcp.Resource{
		Name:        "adb_devices",
		Title:       "ADB Devices",
		URI:         "adb://devices",
		MIMEType:    "application/json",
		Description: "Connected Android devices from adb devices -l.",
	}, r.readResource)

	r.server.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:        "adb_device_info",
		Title:       "ADB Device Info",
		URITemplate: "adb://device/{deviceId}/info",
		MIMEType:    "application/json",
		Description: "Basic Android device information for a selected device.",
	}, r.readResource)

	r.server.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:        "adb_device_logcat",
		Title:       "ADB Device Logcat",
		URITemplate: "adb://device/{deviceId}/logcat",
		MIMEType:    "application/json",
		Description: "Recent logcat lines for a selected device.",
	}, r.readResource)
}

func (r *registry) readResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	var data map[string]any
	var err error
	switch {
	case uri == "adb://devices":
		data, err = r.devicesResource(ctx)
	case strings.HasPrefix(uri, "adb://device/") && strings.HasSuffix(uri, "/info"):
		data, err = r.deviceInfoResource(ctx, deviceIDFromResourceURI(uri, "/info"))
	case strings.HasPrefix(uri, "adb://device/") && strings.HasSuffix(uri, "/logcat"):
		data, err = r.logcatResource(ctx, deviceIDFromResourceURI(uri, "/logcat"))
	default:
		return nil, mcp.ResourceNotFoundError(uri)
	}
	if err != nil {
		data = util.Fail(err)
	}
	text, marshalErr := json.MarshalIndent(data, "", "  ")
	if marshalErr != nil {
		return nil, marshalErr
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
		URI:      uri,
		MIMEType: "application/json",
		Text:     string(text),
	}}}, nil
}

func (r *registry) devicesResource(ctx context.Context) (map[string]any, error) {
	devices, raw, err := r.adb.Devices(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"ok": true, "devices": devices, "raw": raw}
	if messages := deviceStateMessages(devices); len(messages) > 0 {
		out["messages"] = messages
	}
	return out, nil
}

func (r *registry) deviceInfoResource(ctx context.Context, deviceID string) (map[string]any, error) {
	resolved, err := r.adb.ResolveDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	info := adb.DeviceInfo{}
	read := func(args ...string) string {
		res, err := r.adb.RunShell(ctx, resolved, args...)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(res.Stdout)
	}
	info.Manufacturer = read("getprop", "ro.product.manufacturer")
	info.Brand = read("getprop", "ro.product.brand")
	info.Model = read("getprop", "ro.product.model")
	info.Device = read("getprop", "ro.product.device")
	info.AndroidVersion = read("getprop", "ro.build.version.release")
	info.SDK = read("getprop", "ro.build.version.sdk")
	info.ABI = read("getprop", "ro.product.cpu.abi")
	info.Serial = read("getprop", "ro.serialno")
	info.ScreenSize = adb.ParseWmSize(read("wm", "size"))
	info.Density = adb.ParseWmDensity(read("wm", "density"))
	info.Battery = adb.ParseBattery(read("dumpsys", "battery"))
	info.Storage = adb.ParseStorage(read("df", "-h", "/data"))
	current := currentApp(ctx, r.adb, resolved)
	info.CurrentPackage = current.PackageName
	info.CurrentActivity = current.Activity
	return map[string]any{"ok": true, "deviceId": resolved, "info": info}, nil
}

func (r *registry) logcatResource(ctx context.Context, deviceID string) (map[string]any, error) {
	resolved, err := r.adb.ResolveDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	res, err := r.adb.RunADBWithTimeout(ctx, time.Duration(r.cfg.DefaultTimeoutMs)*time.Millisecond, resolved, "logcat", "-d", "-t", "300")
	if err != nil {
		return nil, err
	}
	text, originalCount, excludedCount, err := applyLogcatExclude(res.Stdout, "", "")
	if err != nil {
		return nil, err
	}
	out, err := r.logcatOutput(text, countLines(text), originalCount, excludedCount)
	if err != nil {
		return nil, err
	}
	out["ok"] = true
	out["deviceId"] = resolved
	return out, nil
}

func deviceIDFromResourceURI(uri, suffix string) string {
	trimmed := strings.TrimSuffix(strings.TrimPrefix(uri, "adb://device/"), suffix)
	id, err := url.PathUnescape(trimmed)
	if err != nil {
		return trimmed
	}
	return id
}

func resourceURIForDevice(deviceID, kind string) string {
	return "adb://device/" + url.PathEscape(deviceID) + "/" + strings.TrimPrefix(kind, "/")
}

func logcatResourceURI(deviceID string, lines int) string {
	if lines <= 0 {
		lines = 300
	}
	return resourceURIForDevice(deviceID, "logcat") + "?lines=" + strconv.Itoa(lines)
}
