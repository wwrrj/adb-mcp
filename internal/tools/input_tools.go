package tools

import (
	"context"
	"strconv"
	"strings"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"
)

type inputToolInput struct {
	DeviceID   string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	Type       string `json:"type" jsonschema:"tap, swipe, text, or keyevent"`
	X          int    `json:"x,omitempty" jsonschema:"x coordinate"`
	Y          int    `json:"y,omitempty" jsonschema:"y coordinate"`
	X2         int    `json:"x2,omitempty" jsonschema:"second x coordinate for swipe"`
	Y2         int    `json:"y2,omitempty" jsonschema:"second y coordinate for swipe"`
	DurationMs int    `json:"durationMs,omitempty" jsonschema:"swipe duration, 0 to 10000"`
	Text       string `json:"text,omitempty" jsonschema:"text for input text"`
	Keycode    string `json:"keycode,omitempty" jsonschema:"BACK, HOME, ENTER, MENU, APP_SWITCH, POWER, DEL, TAB, SPACE, or numeric code"`
}

func (r *registry) registerInputTools() {
	addTool[inputToolInput](r, "adb_input", "Send guarded input events: tap, swipe, text, or keyevent.", func(ctx context.Context, in inputToolInput) map[string]any {
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		args, err := buildInputArgs(in)
		if err != nil {
			return util.Fail(err)
		}
		if _, err := r.adb.RunShell(ctx, deviceID, args...); err != nil {
			return util.Fail(err)
		}
		return util.OK(nil)
	})
}

func buildInputArgs(in inputToolInput) ([]string, error) {
	switch in.Type {
	case "tap":
		if err := validateCoord(in.X, in.Y); err != nil {
			return nil, err
		}
		return []string{"input", "tap", strconv.Itoa(in.X), strconv.Itoa(in.Y)}, nil
	case "swipe":
		if err := validateCoord(in.X, in.Y); err != nil {
			return nil, err
		}
		if err := validateCoord(in.X2, in.Y2); err != nil {
			return nil, err
		}
		if in.DurationMs < 0 || in.DurationMs > 10000 {
			return nil, util.NewError(util.CodeInvalidArgument, "durationMs must be between 0 and 10000", nil)
		}
		return []string{"input", "swipe", strconv.Itoa(in.X), strconv.Itoa(in.Y), strconv.Itoa(in.X2), strconv.Itoa(in.Y2), strconv.Itoa(in.DurationMs)}, nil
	case "text":
		if err := adb.ValidateInputText(in.Text); err != nil {
			return nil, err
		}
		return []string{"input", "text", strings.ReplaceAll(in.Text, " ", "%s")}, nil
	case "keyevent":
		keycode, err := adb.NormalizeKeycode(in.Keycode)
		if err != nil {
			return nil, err
		}
		return []string{"input", "keyevent", keycode}, nil
	default:
		return nil, util.NewError(util.CodeInvalidArgument, "type must be tap, swipe, text, or keyevent", map[string]any{"type": in.Type})
	}
}

func validateCoord(x, y int) error {
	if x < 0 || y < 0 || x > 20000 || y > 20000 {
		return util.NewError(util.CodeInvalidArgument, "coordinates must be between 0 and 20000", map[string]any{"x": x, "y": y})
	}
	return nil
}
