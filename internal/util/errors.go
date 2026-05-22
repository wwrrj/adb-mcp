package util

import (
	"encoding/json"
	"errors"
)

const (
	CodeADBNotFound          = "ADB_NOT_FOUND"
	CodeNoDevice             = "NO_DEVICE"
	CodeMultipleDevices      = "MULTIPLE_DEVICES"
	CodeDeviceUnauthorized   = "DEVICE_UNAUTHORIZED"
	CodeDeviceOffline        = "DEVICE_OFFLINE"
	CodeCommandRejected      = "COMMAND_REJECTED"
	CodeTimeout              = "TIMEOUT"
	CodeADBFailed            = "ADB_FAILED"
	CodeInvalidArgument      = "INVALID_ARGUMENT"
	CodeFileNotFound         = "FILE_NOT_FOUND"
	CodeSystemPackageBlocked = "SYSTEM_PACKAGE_BLOCKED"
)

type AppError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	b, _ := json.Marshal(e)
	return string(b)
}

func NewError(code, message string, details map[string]any) *AppError {
	return &AppError{Code: code, Message: message, Details: details}
}

func Wrap(code, message string, err error) *AppError {
	details := map[string]any{}
	if err != nil {
		details["cause"] = err.Error()
	}
	return NewError(code, message, details)
}

func AsAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return Wrap(CodeADBFailed, "adb operation failed", err)
}

func OK(data map[string]any) map[string]any {
	if data == nil {
		data = map[string]any{}
	}
	data["ok"] = true
	return data
}

func Fail(err error) map[string]any {
	appErr := AsAppError(err)
	return map[string]any{"ok": false, "error": appErr}
}
