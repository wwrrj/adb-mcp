package util

import (
	"os"
	"path/filepath"
	"time"
)

func AbsClean(path string) (string, error) {
	if path == "" {
		return "", NewError(CodeInvalidArgument, "path is required", nil)
	}
	cleaned := filepath.Clean(path)
	return filepath.Abs(cleaned)
}

func EnsureParent(path string) error {
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0755)
}

func TimestampName(ext string) string {
	return time.Now().Format("20060102_150405_000") + ext
}
