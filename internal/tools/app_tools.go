package tools

import (
	"context"
	"os"
	"sort"
	"strings"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"
)

type installInput struct {
	DeviceID         string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	APKPath          string `json:"apkPath" jsonschema:"local APK file path"`
	Replace          bool   `json:"replace,omitempty" jsonschema:"install with -r"`
	GrantPermissions bool   `json:"grantPermissions,omitempty" jsonschema:"install with -g"`
}

type packageInput struct {
	DeviceID    string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	PackageName string `json:"packageName" jsonschema:"Android package name"`
	KeepData    bool   `json:"keepData,omitempty" jsonschema:"uninstall only: keep data and cache with -k"`
}

type listPackagesInput struct {
	DeviceID string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	Type     string `json:"type,omitempty" jsonschema:"all, third_party, or system"`
	Keyword  string `json:"keyword,omitempty" jsonschema:"local case-insensitive package filter"`
}

type startAppInput struct {
	DeviceID    string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	PackageName string `json:"packageName" jsonschema:"Android package name"`
	Activity    string `json:"activity,omitempty" jsonschema:"optional activity class"`
}

func (r *registry) registerAppTools() {
	addTool[installInput](r, "adb_install_apk", "Install a local APK with adb install, optionally using -r and -g.", func(ctx context.Context, in installInput) map[string]any {
		apk, err := util.AbsClean(in.APKPath)
		if err != nil {
			return util.Fail(err)
		}
		if st, err := os.Stat(apk); err != nil || st.IsDir() {
			return util.Fail(util.NewError(util.CodeFileNotFound, "APK file was not found", map[string]any{"apkPath": apk}))
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		args := []string{"install"}
		if in.Replace {
			args = append(args, "-r")
		}
		if in.GrantPermissions {
			args = append(args, "-g")
		}
		args = append(args, apk)
		res, err := r.adb.RunADB(ctx, deviceID, args...)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"stdout": res.Stdout, "stderr": res.Stderr})
	})

	addTool[packageInput](r, "adb_uninstall_package", "Uninstall an app package. System-critical packages are blocked unless config explicitly allows them.", func(ctx context.Context, in packageInput) map[string]any {
		if err := validatePackageAction(in.PackageName, r.cfg.AllowSystemPackageActions); err != nil {
			return util.Fail(err)
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		args := []string{"uninstall"}
		if in.KeepData {
			args = append(args, "-k")
		}
		args = append(args, in.PackageName)
		res, err := r.adb.RunADB(ctx, deviceID, args...)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"stdout": res.Stdout, "stderr": res.Stderr})
	})

	addTool[listPackagesInput](r, "adb_list_packages", "List installed packages. Optional keyword filtering happens locally in Go.", func(ctx context.Context, in listPackagesInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		args := []string{"pm", "list", "packages"}
		switch in.Type {
		case "", "all":
		case "third_party":
			args = append(args, "-3")
		case "system":
			args = append(args, "-s")
		default:
			return util.Fail(util.NewError(util.CodeInvalidArgument, "type must be all, third_party, or system", map[string]any{"type": in.Type}))
		}
		res, err := r.adb.RunShell(ctx, deviceID, args...)
		if err != nil {
			return util.Fail(err)
		}
		packages := adb.ParsePackages(res.Stdout)
		if in.Keyword != "" {
			kw := strings.ToLower(in.Keyword)
			filtered := packages[:0]
			for _, p := range packages {
				if strings.Contains(strings.ToLower(p), kw) {
					filtered = append(filtered, p)
				}
			}
			packages = filtered
		}
		sort.Strings(packages)
		return util.OK(map[string]any{"packages": packages, "count": len(packages)})
	})

	addTool[startAppInput](r, "adb_start_app", "Start an app by explicit activity or launcher intent via monkey.", func(ctx context.Context, in startAppInput) map[string]any {
		if err := adb.ValidatePackageName(in.PackageName); err != nil {
			return util.Fail(err)
		}
		if err := adb.ValidateActivity(in.Activity); err != nil {
			return util.Fail(err)
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		var res *adb.CommandResult
		if in.Activity != "" {
			component := in.PackageName + "/" + in.Activity
			res, err = r.adb.RunShell(ctx, deviceID, "am", "start", "-n", component)
		} else {
			res, err = r.adb.RunShell(ctx, deviceID, "monkey", "-p", in.PackageName, "-c", "android.intent.category.LAUNCHER", "1")
		}
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"stdout": res.Stdout, "stderr": res.Stderr})
	})

	addTool[packageInput](r, "adb_stop_app", "Force-stop an app package through a dedicated guarded tool.", func(ctx context.Context, in packageInput) map[string]any {
		if err := validatePackageAction(in.PackageName, r.cfg.AllowSystemPackageActions); err != nil {
			return util.Fail(err)
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		if _, err := r.adb.RunShell(ctx, deviceID, "am", "force-stop", in.PackageName); err != nil {
			return util.Fail(err)
		}
		return util.OK(nil)
	})

	addTool[packageInput](r, "adb_clear_app_data", "Clear app data through a dedicated guarded tool.", func(ctx context.Context, in packageInput) map[string]any {
		if err := validatePackageAction(in.PackageName, r.cfg.AllowSystemPackageActions); err != nil {
			return util.Fail(err)
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		res, err := r.adb.RunShell(ctx, deviceID, "pm", "clear", in.PackageName)
		if err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"stdout": res.Stdout, "stderr": res.Stderr})
	})
}

func validatePackageAction(packageName string, allowSystem bool) error {
	if err := adb.ValidatePackageName(packageName); err != nil {
		return err
	}
	if !allowSystem && adb.IsBlockedSystemPackage(packageName) {
		return util.NewError(util.CodeSystemPackageBlocked, "system-critical package action is blocked by default", map[string]any{"packageName": packageName})
	}
	return nil
}
