package adb

import (
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"adb-mcp/internal/util"
)

var packageRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

var blockedPackages = map[string]bool{
	"android":                             true,
	"com.android.systemui":                true,
	"com.android.settings":                true,
	"com.android.packageinstaller":        true,
	"com.google.android.gms":              true,
	"com.google.android.gsf":              true,
	"com.google.android.packageinstaller": true,
	"com.android.launcher":                true,
	"com.miui.home":                       true,
	"com.huawei.android.launcher":         true,
}

func ValidateShellCommand(command string) error {
	if err := ValidateShellCommandSyntax(command); err != nil {
		return err
	}
	args := strings.Fields(command)
	if isDangerousShell(args) || !isAllowedShell(args) {
		return util.NewError(util.CodeCommandRejected, "command is not in the adb_shell safe allowlist; use a dedicated tool when available", map[string]any{"command": command})
	}
	return nil
}

func ValidateShellCommandSyntax(command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return util.NewError(util.CodeInvalidArgument, "command is required", nil)
	}
	blockedTokens := []string{";", "&&", "||", "|", ">>", ">", "<", "`", "$(", "${"}
	for _, t := range blockedTokens {
		if strings.Contains(command, t) {
			return util.NewError(util.CodeCommandRejected, "shell metacharacters are not allowed in adb_shell", map[string]any{"token": t})
		}
	}
	args := strings.Fields(command)
	if len(args) == 0 {
		return util.NewError(util.CodeInvalidArgument, "command is required", nil)
	}
	return nil
}

func SplitShellCommand(command string) ([]string, error) {
	if strings.ContainsAny(command, `"'`) {
		return nil, util.NewError(util.CodeInvalidArgument, "adb_shell only supports simple space-separated arguments; use a dedicated tool for complex values", nil)
	}
	args := strings.Fields(command)
	if len(args) == 0 {
		return nil, util.NewError(util.CodeInvalidArgument, "command is required", nil)
	}
	return args, nil
}

func ValidatePackageName(packageName string) error {
	if !packageRe.MatchString(packageName) {
		return util.NewError(util.CodeInvalidArgument, "invalid Android package name", map[string]any{"packageName": packageName})
	}
	return nil
}

func ValidateRemotePath(p string, mode string) error {
	if strings.TrimSpace(p) == "" {
		return util.NewError(util.CodeInvalidArgument, "remotePath is required", nil)
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(p, "/"))
	blocked := []string{"/system", "/vendor", "/data/data", "/data/system", "/proc", "/dev"}
	for _, b := range blocked {
		if cleaned == b || strings.HasPrefix(cleaned, b+"/") {
			return util.NewError(util.CodeCommandRejected, "remote path is blocked", map[string]any{"remotePath": p, "mode": mode})
		}
	}
	allowed := []string{"/sdcard/", "/storage/emulated/0/", "/data/local/tmp/"}
	for _, a := range allowed {
		base := strings.TrimSuffix(a, "/")
		if cleaned == base || strings.HasPrefix(cleaned, a) {
			return nil
		}
	}
	return util.NewError(util.CodeCommandRejected, "remote path must be under /sdcard/, /storage/emulated/0/, or /data/local/tmp/", map[string]any{"remotePath": p, "mode": mode})
}

func IsBlockedSystemPackage(packageName string) bool {
	return blockedPackages[packageName]
}

func ValidateInputText(text string) error {
	if text == "" {
		return util.NewError(util.CodeInvalidArgument, "text is required", nil)
	}
	if len(text) > 1000 {
		return util.NewError(util.CodeInvalidArgument, "text is too long", map[string]any{"max": 1000})
	}
	for _, r := range text {
		if strings.ContainsRune(";|&`$<>", r) || unicode.IsControl(r) {
			return util.NewError(util.CodeCommandRejected, "input text contains blocked characters", nil)
		}
	}
	return nil
}

func ValidateActivity(activity string) error {
	if activity == "" {
		return nil
	}
	if strings.ContainsAny(activity, ";|&`$<> \t\r\n") {
		return util.NewError(util.CodeInvalidArgument, "activity contains invalid characters", nil)
	}
	return nil
}

func NormalizeKeycode(keycode string) (string, error) {
	keycode = strings.TrimSpace(strings.ToUpper(keycode))
	if keycode == "" {
		return "", util.NewError(util.CodeInvalidArgument, "keycode is required", nil)
	}
	if _, err := strconv.Atoi(keycode); err == nil {
		return keycode, nil
	}
	allowed := map[string]string{
		"BACK": "KEYCODE_BACK", "HOME": "KEYCODE_HOME", "ENTER": "KEYCODE_ENTER",
		"MENU": "KEYCODE_MENU", "APP_SWITCH": "KEYCODE_APP_SWITCH", "POWER": "KEYCODE_POWER",
		"DEL": "KEYCODE_DEL", "TAB": "KEYCODE_TAB", "SPACE": "KEYCODE_SPACE",
	}
	if v, ok := allowed[keycode]; ok {
		return v, nil
	}
	if strings.HasPrefix(keycode, "KEYCODE_") {
		for _, v := range allowed {
			if keycode == v {
				return keycode, nil
			}
		}
	}
	return "", util.NewError(util.CodeInvalidArgument, "unsupported keycode", map[string]any{"keycode": keycode})
}

func isDangerousShell(args []string) bool {
	cmd := args[0]
	dangerous := map[string]bool{
		"rm": true, "rmdir": true, "mv": true, "chmod": true, "chown": true, "su": true,
		"reboot": true, "setprop": true, "stop": true, "start": true, "kill": true,
		"pkill": true, "dd": true, "mkfs": true, "mount": true, "umount": true,
		"service": true, "content": true, "appops": true, "ime": true, "svc": true,
	}
	if dangerous[cmd] {
		return true
	}
	joined := strings.Join(args, " ")
	for _, prefix := range []string{"settings put", "pm uninstall", "pm clear", "am force-stop", "cmd package compile"} {
		if strings.HasPrefix(joined, prefix) {
			return true
		}
	}
	return false
}

func isAllowedShell(args []string) bool {
	cmd := args[0]
	switch cmd {
	case "getprop", "dumpsys", "screencap", "screenrecord", "ls", "cat", "ps", "df", "du", "date", "id", "whoami":
		return true
	case "wm":
		return len(args) >= 2 && (args[1] == "size" || args[1] == "density")
	case "pm":
		return len(args) >= 3 && args[1] == "list" && args[2] == "packages" || len(args) >= 2 && args[1] == "path"
	case "logcat":
		return len(args) >= 2 && (args[1] == "-d" || args[1] == "-t")
	case "settings":
		return len(args) >= 2 && args[1] == "get"
	case "input":
		return len(args) >= 2 && (args[1] == "tap" || args[1] == "swipe" || args[1] == "text" || args[1] == "keyevent")
	case "top":
		return len(args) == 3 && args[1] == "-n" && args[2] == "1"
	default:
		return false
	}
}
