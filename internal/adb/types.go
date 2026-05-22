package adb

type CommandResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
}

type ADBVersion struct {
	Version string `json:"version"`
	Raw     string `json:"raw"`
}

type Device struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Description string `json:"description,omitempty"`
	Model       string `json:"model,omitempty"`
	Product     string `json:"product,omitempty"`
	TransportID string `json:"transportId,omitempty"`
}

type DeviceInfo struct {
	Manufacturer    string `json:"manufacturer,omitempty"`
	Brand           string `json:"brand,omitempty"`
	Model           string `json:"model,omitempty"`
	Device          string `json:"device,omitempty"`
	AndroidVersion  string `json:"androidVersion,omitempty"`
	SDK             string `json:"sdk,omitempty"`
	ABI             string `json:"abi,omitempty"`
	Serial          string `json:"serial,omitempty"`
	ScreenSize      string `json:"screenSize,omitempty"`
	Density         string `json:"density,omitempty"`
	Battery         any    `json:"battery,omitempty"`
	Storage         any    `json:"storage,omitempty"`
	CurrentPackage  string `json:"currentPackage,omitempty"`
	CurrentActivity string `json:"currentActivity,omitempty"`
}

type CurrentApp struct {
	PackageName string `json:"packageName,omitempty"`
	Activity    string `json:"activity,omitempty"`
	Raw         string `json:"raw,omitempty"`
}
