package tools

import (
	"strings"
	"testing"
)

func TestApplyLogcatExclude(t *testing.T) {
	text := "keep one\nremove chatty\nremove by regex\nkeep two\n"
	got, original, excluded, err := applyLogcatExclude(text, "chatty", "by regex")
	if err != nil {
		t.Fatalf("applyLogcatExclude returned error: %v", err)
	}
	if original != 4 || excluded != 2 {
		t.Fatalf("counts original=%d excluded=%d", original, excluded)
	}
	if got != "keep one\nkeep two\n" {
		t.Fatalf("unexpected filtered text: %q", got)
	}
}

func TestApplyLogcatExcludeInvalidRegex(t *testing.T) {
	_, _, _, err := applyLogcatExclude("x\n", "", "[")
	if err == nil {
		t.Fatal("invalid regex accepted")
	}
}

func TestPreviewText(t *testing.T) {
	text := strings.Repeat("a", 100)
	preview := previewText(text, 10)
	if !strings.Contains(preview, "[truncated") {
		t.Fatalf("preview did not mark truncation: %q", preview)
	}
}
