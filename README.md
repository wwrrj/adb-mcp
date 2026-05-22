# adb-mcp

`adb-mcp` is a local MCP server for Android Debug Bridge. It lets MCP clients such as Claude Desktop, Cursor, and Codex safely inspect and operate Android devices through the local `adb` executable.

The server runs over MCP stdio. It is a single Go binary, not an HTTP service.

## Highlights

- Single-file Go binary for Windows, macOS, and Linux
- Official MCP Go SDK: `github.com/modelcontextprotocol/go-sdk`
- Safe `os/exec` usage with argument arrays, no shell command string execution
- Multi-device support through `deviceId`
- Conservative `adb shell` allowlist and destructive-command blocking
- Device info, logcat, screenshots, screen recording, file transfer, app management, and input events
- MCP tools, read-only resources, and reusable prompt templates
- JSON-shaped success and error responses for predictable AI usage

## Status

This project is usable as a first public release candidate. The main tool set is implemented and covered by smoke tests plus unit tests for parsers, guard rules, and logcat filtering.

Known device-dependent behavior:

- Some Android builds block `adb shell input` with `INJECT_EVENTS` permission errors.
- Some devices or display states may reject `screenrecord` with platform-specific errors such as `INVALID_LAYER_STACK`.
- These are device policy/runtime limitations rather than MCP protocol failures.

## Requirements

- Go 1.25 or newer
- Android Platform Tools
- `adb` in `PATH`, or `adbPath` configured in `adb-mcp.config.json`
- An Android device or emulator with USB debugging enabled

Install Android Platform Tools:

<https://developer.android.com/tools/releases/platform-tools>

Verify adb:

```powershell
adb version
adb devices -l
```

For physical devices:

1. Enable Developer Options.
2. Enable USB debugging.
3. Connect the device.
4. Accept the USB debugging authorization prompt on the device.

## Build

Windows:

```powershell
go mod tidy
go build -o bin/adb-mcp.exe ./cmd/adb-mcp
```

macOS / Linux:

```bash
go mod tidy
go build -o bin/adb-mcp ./cmd/adb-mcp
```

## Run

Run directly as an MCP stdio server:

```powershell
bin/adb-mcp.exe
```

The server writes operational logs to stderr. Stdout is reserved for the MCP protocol.

## MCP Client Configuration

Claude Desktop, Cursor, and Codex-style configuration:

```json
{
  "mcpServers": {
    "adb-mcp": {
      "command": "D:/Prjs/adb-mcp/bin/adb-mcp.exe",
      "args": []
    }
  }
}
```

If `adb` is not in `PATH`, create `adb-mcp.config.json` in one of these locations:

- Current working directory
- Same directory as the executable
- `~/.adb-mcp/config.json`

You can start from [adb-mcp.config.example.json](./adb-mcp.config.example.json). Example:

```json
{
  "adbPath": "D:/Android/platform-tools/adb.exe",
  "outputDir": ".adb-mcp",
  "defaultTimeoutMs": 10000,
  "maxLogcatLines": 5000,
  "maxInlineLogcatBytes": 131072,
  "maxScreenrecordDurationSec": 180,
  "allowDangerousCommands": false,
  "allowSystemPackageActions": false
}
```

Relative `outputDir` values are resolved from the config file directory. If no config file exists, they are resolved from the executable directory; when the executable is inside `bin/`, the project directory is used.

## Quick Start

After configuring the MCP client, try:

```json
{ "name": "adb_check", "arguments": {} }
```

```json
{ "name": "adb_devices", "arguments": {} }
```

```json
{
  "name": "adb_shell",
  "arguments": {
    "command": "getprop ro.build.version.release"
  }
}
```

```json
{
  "name": "adb_screenshot",
  "arguments": {}
}
```

## Tools

| Tool | Purpose |
| --- | --- |
| `adb_check` | Check adb availability and version. |
| `adb_devices` | List connected devices and their states. |
| `adb_device_info` | Read manufacturer, model, Android version, SDK, ABI, screen, battery, storage, and current app. |
| `adb_shell` | Run a conservative allowlisted shell command. |
| `adb_logcat` | Read recent logcat output with optional include filter and local exclude filters. |
| `adb_logcat_clear` | Clear logcat buffer. |
| `adb_screenshot` | Capture the screen to a local PNG. |
| `adb_screenrecord` | Record the screen to a local MP4. |
| `adb_pull` | Pull files from allowed Android storage roots. |
| `adb_push` | Push files to allowed Android storage roots. |
| `adb_install_apk` | Install a local APK. |
| `adb_uninstall_package` | Uninstall an app package with system package protection. |
| `adb_list_packages` | List installed packages with optional local keyword filtering. |
| `adb_current_app` | Parse the current foreground package and activity. |
| `adb_start_app` | Start an app by explicit activity or launcher intent. |
| `adb_stop_app` | Force-stop an app through a dedicated guarded tool. |
| `adb_clear_app_data` | Clear app data through a dedicated guarded tool. |
| `adb_input` | Send guarded tap, swipe, text, or keyevent input. |

## Tool Examples

### `adb_shell`

```json
{
  "deviceId": "emulator-5554",
  "command": "getprop ro.build.version.release",
  "timeoutMs": 10000
}
```

Rejected example:

```json
{
  "command": "rm -rf /sdcard/test"
}
```

### `adb_logcat`

```json
{
  "lines": 300,
  "filter": "AndroidRuntime:E *:S",
  "exclude": "chatty",
  "excludeRegex": "^(?:--------- beginning of|.* spam_tag )",
  "timeoutMs": 10000
}
```

`exclude` behaves like substring-based `grep -v`. `excludeRegex` behaves like `grep -v -E`. Both run locally in Go after adb returns output, so no shell pipe is used.

If filtered logcat output exceeds `maxInlineLogcatBytes`, the full output is written to `.adb-mcp/logcat/*.txt`; the MCP response includes a preview, `localPath`, `byteCount`, and `truncated: true`.

### `adb_screenshot`

```json
{
  "deviceId": "emulator-5554",
  "outputPath": "D:/tmp/screen.png"
}
```

When `outputPath` is omitted, the file is written to `.adb-mcp/screenshots/`.

### `adb_pull`

```json
{
  "remotePath": "/sdcard/Download/a.txt",
  "localPath": "D:/tmp/a.txt"
}
```

### `adb_push`

```json
{
  "localPath": "D:/tmp/a.txt",
  "remotePath": "/sdcard/Download/a.txt"
}
```

### `adb_install_apk`

```json
{
  "apkPath": "D:/apps/demo.apk",
  "replace": true,
  "grantPermissions": false
}
```

### `adb_start_app`

```json
{
  "packageName": "com.example.app",
  "activity": ".MainActivity"
}
```

If `activity` is omitted, the tool uses:

```text
adb shell monkey -p package -c android.intent.category.LAUNCHER 1
```

### `adb_input`

```json
{ "type": "tap", "x": 100, "y": 100 }
```

```json
{ "type": "swipe", "x": 100, "y": 100, "x2": 300, "y2": 300, "durationMs": 300 }
```

```json
{ "type": "text", "text": "hello world" }
```

```json
{ "type": "keyevent", "keycode": "BACK" }
```

Supported named keycodes: `BACK`, `HOME`, `ENTER`, `MENU`, `APP_SWITCH`, `POWER`, `DEL`, `TAB`, `SPACE`. Numeric keycodes are also accepted.

## Resources

The server exposes read-only MCP resources:

| Resource | Description |
| --- | --- |
| `adb://devices` | Connected devices from `adb devices -l`. |
| `adb://device/{deviceId}/info` | Basic device information. |
| `adb://device/{deviceId}/logcat` | Recent logcat context. |

Resources return JSON text and are useful when an MCP client wants context without making a tool call manually.

## Prompts

The server provides reusable MCP prompt templates:

| Prompt | Description |
| --- | --- |
| `analyze_android_crash` | Guide crash-log analysis with adb context. |
| `inspect_current_app` | Inspect the current foreground app, device info, and screenshot. |
| `collect_bug_report_context` | Collect a compact bug-report context. |

Prompt arguments:

- `deviceId`: optional adb serial
- `packageName`: optional package name for crash or bug-report focus

## Multi-Device Behavior

If no `deviceId` is supplied:

- 0 ready devices: returns `NO_DEVICE`
- 1 ready device: uses it automatically
- Multiple ready devices: returns `MULTIPLE_DEVICES`
- Unauthorized device: returns `DEVICE_UNAUTHORIZED`
- Offline device: returns `DEVICE_OFFLINE`

Use `adb_devices` to find the target ID, then pass it as `deviceId`.

## Safety Model

`adb_shell` is intentionally conservative. It is not meant to be a general remote shell.

Blocked shell metacharacters include:

```text
; && || | > >> < ` $( ${
```

Dangerous commands are rejected, including:

```text
rm rmdir mv chmod chown su reboot setprop stop start kill pkill dd mkfs mount umount service content appops ime svc
```

These compound operations are also rejected:

```text
settings put
pm uninstall
pm clear
am force-stop
cmd package compile
```

App uninstall, stop, and data clear must use dedicated tools.

Remote file operations are allowed only under:

```text
/sdcard/
/storage/emulated/0/
/data/local/tmp/
```

Blocked remote roots include:

```text
/system
/vendor
/data/data
/data/system
/proc
/dev
```

System-critical packages are protected by default:

```text
android
com.android.systemui
com.android.settings
com.android.packageinstaller
com.google.android.gms
com.google.android.gsf
com.google.android.packageinstaller
com.android.launcher
com.miui.home
com.huawei.android.launcher
```

## Error Format

Tool errors are returned as structured JSON:

```json
{
  "ok": false,
  "error": {
    "code": "NO_DEVICE",
    "message": "no ready Android device found",
    "details": {}
  }
}
```

Common codes include:

```text
ADB_NOT_FOUND
NO_DEVICE
MULTIPLE_DEVICES
DEVICE_UNAUTHORIZED
DEVICE_OFFLINE
COMMAND_REJECTED
TIMEOUT
ADB_FAILED
INVALID_ARGUMENT
FILE_NOT_FOUND
SYSTEM_PACKAGE_BLOCKED
```

## Development

Project layout:

```text
cmd/adb-mcp/        main package
internal/adb/       adb client, parsers, safety guard, types
internal/config/    configuration loading
internal/tools/     MCP tools, resources, and prompts
internal/util/      shared errors, JSON helpers, path helpers
```

Run checks:

```powershell
go test ./...
go build -o bin/adb-mcp.exe ./cmd/adb-mcp
```

For local protocol smoke testing, configure an MCP client and call `adb_check` and `adb_devices` first.

## Troubleshooting

### `ADB_NOT_FOUND`

Install Android Platform Tools or set `adbPath` in `adb-mcp.config.json`.

### `DEVICE_UNAUTHORIZED`

Unlock the phone and accept the USB debugging authorization prompt.

### `DEVICE_OFFLINE`

Reconnect the cable, restart the emulator, or run:

```powershell
adb kill-server
adb start-server
```

### `MULTIPLE_DEVICES`

Run `adb_devices`, choose a device ID, and pass `deviceId`.

### Screenshot Is Black

The device may be locked, the screen may be off, or the active display may be protected. Unlock the device and retry `adb_screenshot`.

### Logcat Is Too Long

Lower `lines`, set `maxLogcatLines`, use `exclude` / `excludeRegex`, or lower `maxInlineLogcatBytes` to force file output.

### Windows Path Problems

Use forward slashes in JSON, such as `D:/tmp/file.png`, or escape backslashes as `D:\\tmp\\file.png`.

## Roadmap

- `adb_bugreport_context` tool for one-shot context collection
- `adb_start_activity` with strict intent argument validation
- `adb_grant_permission` and `adb_revoke_permission`
- More unit tests for MCP handlers
- CI builds for Windows, macOS, and Linux

## License

MIT License. See [LICENSE](./LICENSE).
