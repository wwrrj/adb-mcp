package adb

import (
	"regexp"
	"strconv"
	"strings"
)

func ParseDevices(raw string) []Device {
	devices := []Device{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		d := Device{ID: fields[0], State: fields[1]}
		if len(fields) > 2 {
			d.Description = strings.Join(fields[2:], " ")
		}
		for _, f := range fields[2:] {
			if k, v, ok := strings.Cut(f, ":"); ok {
				switch k {
				case "model":
					d.Model = v
				case "product":
					d.Product = v
				case "transport_id":
					d.TransportID = v
				}
			}
		}
		devices = append(devices, d)
	}
	return devices
}

func ParseWmSize(raw string) string {
	return parseLastColonLine(raw, []string{"Override size:", "Physical size:"})
}

func ParseWmDensity(raw string) string {
	return parseLastColonLine(raw, []string{"Override density:", "Physical density:"})
}

func ParseBattery(raw string) map[string]any {
	out := map[string]any{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "level", "scale", "status", "health", "plugged", "voltage", "temperature":
			if i, err := strconv.Atoi(val); err == nil {
				out[key] = i
			} else {
				out[key] = val
			}
		case "present":
			out[key] = val == "true"
		case "technology":
			out[key] = val
		}
	}
	return out
}

func ParseStorage(raw string) map[string]any {
	lines := nonEmptyLines(raw)
	if len(lines) < 2 {
		return map[string]any{"raw": raw}
	}
	headers := strings.Fields(lines[0])
	values := strings.Fields(lines[len(lines)-1])
	out := map[string]any{"raw": raw}
	for i := 0; i < len(headers) && i < len(values); i++ {
		out[normalizeKey(headers[i])] = values[i]
	}
	return out
}

func ParsePackages(raw string) []string {
	packages := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "package:")
		if line != "" {
			packages = append(packages, line)
		}
	}
	return packages
}

func ParseCurrentApp(raw string) CurrentApp {
	app := CurrentApp{Raw: raw}
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`u\d+\s+([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)/([A-Za-z0-9_.$]+)`),
		regexp.MustCompile(`([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)/([A-Za-z0-9_.$]+)`),
	}
	for _, re := range patterns {
		m := re.FindStringSubmatch(raw)
		if len(m) == 3 {
			app.PackageName = m[1]
			if strings.HasPrefix(m[2], ".") {
				app.Activity = m[1] + m[2]
			} else {
				app.Activity = m[2]
			}
			return app
		}
	}
	return app
}

func parseLastColonLine(raw string, prefixes []string) string {
	found := ""
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		for _, p := range prefixes {
			if strings.HasPrefix(line, p) {
				found = strings.TrimSpace(strings.TrimPrefix(line, p))
			}
		}
	}
	return found
}

func nonEmptyLines(raw string) []string {
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

func normalizeKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(s, ":")
	s = strings.ReplaceAll(s, "%", "pct")
	return s
}
