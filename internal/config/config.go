package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	ADBPath                    string `json:"adbPath"`
	OutputDir                  string `json:"outputDir"`
	DefaultTimeoutMs           int    `json:"defaultTimeoutMs"`
	MaxLogcatLines             int    `json:"maxLogcatLines"`
	MaxInlineLogcatBytes       int    `json:"maxInlineLogcatBytes"`
	MaxScreenrecordDurationSec int    `json:"maxScreenrecordDurationSec"`
	AllowDangerousCommands     bool   `json:"allowDangerousCommands"`
	AllowSystemPackageActions  bool   `json:"allowSystemPackageActions"`
}

func Default() Config {
	return Config{
		ADBPath:                    "adb",
		OutputDir:                  ".adb-mcp",
		DefaultTimeoutMs:           10000,
		MaxLogcatLines:             5000,
		MaxInlineLogcatBytes:       128 * 1024,
		MaxScreenrecordDurationSec: 180,
		AllowDangerousCommands:     false,
		AllowSystemPackageActions:  false,
	}
}

func Load() (Config, string, error) {
	cfg := Default()
	paths := candidatePaths()
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return cfg, p, err
		}
		var fileCfg Config
		if err := json.Unmarshal(data, &fileCfg); err != nil {
			return cfg, p, err
		}
		merge(&cfg, fileCfg)
		cfg.OutputDir = resolveOutputDir(cfg.OutputDir, filepath.Dir(p))
		return cfg, p, nil
	}
	cfg.OutputDir = resolveOutputDir(cfg.OutputDir, defaultBaseDir())
	return cfg, "", nil
}

func candidatePaths() []string {
	var paths []string
	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths, filepath.Join(cwd, "adb-mcp.config.json"))
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "adb-mcp.config.json"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".adb-mcp", "config.json"))
	}
	return paths
}

func merge(dst *Config, src Config) {
	if src.ADBPath != "" {
		dst.ADBPath = src.ADBPath
	}
	if src.OutputDir != "" {
		dst.OutputDir = src.OutputDir
	}
	if src.DefaultTimeoutMs > 0 {
		dst.DefaultTimeoutMs = src.DefaultTimeoutMs
	}
	if src.MaxLogcatLines > 0 {
		dst.MaxLogcatLines = src.MaxLogcatLines
	}
	if src.MaxInlineLogcatBytes > 0 {
		dst.MaxInlineLogcatBytes = src.MaxInlineLogcatBytes
	}
	if src.MaxScreenrecordDurationSec > 0 {
		dst.MaxScreenrecordDurationSec = src.MaxScreenrecordDurationSec
	}
	dst.AllowDangerousCommands = src.AllowDangerousCommands
	dst.AllowSystemPackageActions = src.AllowSystemPackageActions
}

func resolveOutputDir(outputDir, baseDir string) string {
	if outputDir == "" {
		outputDir = Default().OutputDir
	}
	if filepath.IsAbs(outputDir) {
		abs, err := filepath.Abs(filepath.Clean(outputDir))
		if err == nil {
			return abs
		}
		return filepath.Clean(outputDir)
	}
	if baseDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			baseDir = cwd
		}
	}
	abs, err := filepath.Abs(filepath.Join(baseDir, outputDir))
	if err != nil {
		return filepath.Clean(filepath.Join(baseDir, outputDir))
	}
	return abs
}

func defaultBaseDir() string {
	exe, err := os.Executable()
	if err != nil {
		if cwd, err := os.Getwd(); err == nil {
			return cwd
		}
		return "."
	}
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	return dir
}
