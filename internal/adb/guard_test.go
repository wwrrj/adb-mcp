package adb

import "testing"

func TestValidateShellCommandAllowsSafeCommands(t *testing.T) {
	cases := []string{
		"getprop ro.build.version.release",
		"wm size",
		"pm list packages -3",
		"settings get secure android_id",
		"top -n 1",
	}
	for _, tc := range cases {
		if err := ValidateShellCommand(tc); err != nil {
			t.Fatalf("ValidateShellCommand(%q) returned error: %v", tc, err)
		}
	}
}

func TestValidateShellCommandRejectsDangerousCommands(t *testing.T) {
	cases := []string{
		"rm -rf /sdcard/test",
		"pm uninstall com.example.app",
		"pm clear com.example.app",
		"am force-stop com.example.app",
		"settings put secure enabled_accessibility_services x",
		"getprop ro.build.version.release; id",
	}
	for _, tc := range cases {
		if err := ValidateShellCommand(tc); err == nil {
			t.Fatalf("ValidateShellCommand(%q) succeeded, want rejection", tc)
		}
	}
}

func TestValidateRemotePath(t *testing.T) {
	allowed := []string{
		"/sdcard/Download/a.txt",
		"/storage/emulated/0/Download/a.txt",
		"/data/local/tmp/a.txt",
	}
	for _, p := range allowed {
		if err := ValidateRemotePath(p, "test"); err != nil {
			t.Fatalf("ValidateRemotePath(%q) returned error: %v", p, err)
		}
	}

	blocked := []string{
		"/system/build.prop",
		"/vendor/etc/file",
		"/data/data/com.example.app/file",
		"/proc/version",
		"/dev/null",
	}
	for _, p := range blocked {
		if err := ValidateRemotePath(p, "test"); err == nil {
			t.Fatalf("ValidateRemotePath(%q) succeeded, want rejection", p)
		}
	}
}

func TestValidatePackageName(t *testing.T) {
	if err := ValidatePackageName("com.example.app"); err != nil {
		t.Fatalf("valid package rejected: %v", err)
	}
	for _, pkg := range []string{"", "com", "1.bad.name", "com.example-app", "com.example;id"} {
		if err := ValidatePackageName(pkg); err == nil {
			t.Fatalf("invalid package %q accepted", pkg)
		}
	}
}

func TestValidateInputText(t *testing.T) {
	if err := ValidateInputText("hello world"); err != nil {
		t.Fatalf("safe text rejected: %v", err)
	}
	for _, text := range []string{"hello;id", "hello|id", "hello$USER", "hello\nworld"} {
		if err := ValidateInputText(text); err == nil {
			t.Fatalf("unsafe text %q accepted", text)
		}
	}
}
