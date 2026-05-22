package adb

import "testing"

func TestParseDevices(t *testing.T) {
	raw := `List of devices attached
emulator-5554 device product:sdk_gphone64_x86_64 model:sdk_gphone64_x86_64 device:emu64x transport_id:1
R58M1234567 unauthorized usb:1-1 transport_id:2
ABC offline transport_id:3
`
	devices := ParseDevices(raw)
	if len(devices) != 3 {
		t.Fatalf("len(devices)=%d, want 3", len(devices))
	}
	if devices[0].ID != "emulator-5554" || devices[0].State != "device" || devices[0].Model != "sdk_gphone64_x86_64" || devices[0].TransportID != "1" {
		t.Fatalf("unexpected first device: %+v", devices[0])
	}
	if devices[1].State != "unauthorized" {
		t.Fatalf("second state=%q, want unauthorized", devices[1].State)
	}
	if devices[2].State != "offline" {
		t.Fatalf("third state=%q, want offline", devices[2].State)
	}
}

func TestParseWmSizeAndDensity(t *testing.T) {
	if got := ParseWmSize("Physical size: 1080x2400\nOverride size: 720x1600\n"); got != "720x1600" {
		t.Fatalf("ParseWmSize got %q", got)
	}
	if got := ParseWmDensity("Physical density: 440\nOverride density: 320\n"); got != "320" {
		t.Fatalf("ParseWmDensity got %q", got)
	}
}

func TestParseBattery(t *testing.T) {
	raw := `Current Battery Service state:
  AC powered: false
  level: 99
  scale: 100
  present: true
  technology: Li-poly
`
	battery := ParseBattery(raw)
	if battery["level"] != 99 || battery["scale"] != 100 || battery["present"] != true || battery["technology"] != "Li-poly" {
		t.Fatalf("unexpected battery parse: %#v", battery)
	}
}

func TestParsePackages(t *testing.T) {
	packages := ParsePackages("package:com.example.app\npackage:cn.test.demo\n")
	if len(packages) != 2 || packages[0] != "com.example.app" || packages[1] != "cn.test.demo" {
		t.Fatalf("unexpected packages: %#v", packages)
	}
}

func TestParseCurrentApp(t *testing.T) {
	raw := "mCurrentFocus=Window{abc u0 com.example/.MainActivity}"
	app := ParseCurrentApp(raw)
	if app.PackageName != "com.example" || app.Activity != "com.example.MainActivity" {
		t.Fatalf("unexpected app: %+v", app)
	}

	raw = "topResumedActivity=ActivityRecord{abc u0 com.example/com.example.MainActivity t1}"
	app = ParseCurrentApp(raw)
	if app.PackageName != "com.example" || app.Activity != "com.example.MainActivity" {
		t.Fatalf("unexpected full activity app: %+v", app)
	}
}
