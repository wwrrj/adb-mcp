package tools

import (
	"context"
	"strings"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"
)

type deviceIDInput struct {
	DeviceID string `json:"deviceId,omitempty" jsonschema:"optional device serial; required when multiple devices are connected"`
}

func (r *registry) registerDeviceTools() {
	addTool[struct{}](r, "adb_check", "Check whether adb is available and return adb version information.", func(ctx context.Context, _ struct{}) map[string]any {
		v, err := r.adb.CheckADB(ctx)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"adbPath": r.adb.ADBPath, "version": v.Version, "raw": v.Raw})
	})

	addTool[struct{}](r, "adb_devices", "List connected Android devices, including offline and unauthorized states.", func(ctx context.Context, _ struct{}) map[string]any {
		devices, raw, err := r.adb.Devices(ctx)
		if err != nil {
			return util.Fail(err)
		}
		out := map[string]any{"devices": devices, "raw": raw}
		if messages := deviceStateMessages(devices); len(messages) > 0 {
			out["messages"] = messages
		}
		return util.OK(out)
	})

	addTool[deviceIDInput](r, "adb_device_info", "Read basic device information from a selected Android device.", func(ctx context.Context, in deviceIDInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		info := adb.DeviceInfo{}
		var partial []string
		read := func(args ...string) string {
			res, err := r.adb.RunShell(ctx, deviceID, args...)
			if err != nil {
				partial = append(partial, strings.Join(args, " ")+": "+err.Error())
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
		current := currentApp(ctx, r.adb, deviceID)
		info.CurrentPackage = current.PackageName
		info.CurrentActivity = current.Activity
		out := map[string]any{
			"manufacturer": info.Manufacturer, "brand": info.Brand, "model": info.Model, "device": info.Device,
			"androidVersion": info.AndroidVersion, "sdk": info.SDK, "abi": info.ABI, "serial": info.Serial,
			"screenSize": info.ScreenSize, "density": info.Density, "battery": info.Battery, "storage": info.Storage,
			"currentPackage": info.CurrentPackage, "currentActivity": info.CurrentActivity,
		}
		if len(partial) > 0 {
			out["partialErrors"] = partial
		}
		return util.OK(out)
	})

	addTool[deviceIDInput](r, "adb_current_app", "Resolve the current foreground Android package and activity from dumpsys output.", func(ctx context.Context, in deviceIDInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		app := currentApp(ctx, r.adb, deviceID)
		return util.OK(map[string]any{"packageName": app.PackageName, "activity": app.Activity, "raw": app.Raw})
	})
}

func deviceStateMessages(devices []adb.Device) []string {
	var messages []string
	for _, d := range devices {
		switch d.State {
		case "unauthorized":
			messages = append(messages, "Device "+d.ID+" is unauthorized; unlock the phone and confirm the USB debugging authorization prompt.")
		case "offline":
			messages = append(messages, "Device "+d.ID+" is offline; reconnect it or restart the adb server.")
		case "no permissions":
			messages = append(messages, "Device "+d.ID+" has no permissions; check USB permissions and reconnect the device.")
		}
	}
	return messages
}

func currentApp(ctx context.Context, client *adb.Client, deviceID string) adb.CurrentApp {
	commands := [][]string{
		{"dumpsys", "window", "windows"},
		{"dumpsys", "activity", "activities"},
		{"cmd", "window", "dump"},
	}
	var rawAll strings.Builder
	for _, args := range commands {
		res, err := client.RunShell(ctx, deviceID, args...)
		if err != nil {
			continue
		}
		rawAll.WriteString(res.Stdout)
		app := adb.ParseCurrentApp(res.Stdout)
		if app.PackageName != "" {
			return app
		}
	}
	return adb.ParseCurrentApp(rawAll.String())
}
