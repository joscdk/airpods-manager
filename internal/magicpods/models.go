package magicpods

import "time"

// AudioMode represents the active noise control mode
type AudioMode int

const (
	ModeOff AudioMode = iota
	ModeANC
	ModeTransparency
)

func (m AudioMode) String() string {
	switch m {
	case ModeOff:
		return "off"
	case ModeANC:
		return "anc"
	case ModeTransparency:
		return "transparency"
	default:
		return "unknown"
	}
}

func ParseAudioMode(mode string) AudioMode {
	switch mode {
	case "off":
		return ModeOff
	case "anc":
		return ModeANC
	case "transparency":
		return ModeTransparency
	default:
		return ModeOff
	}
}

// BatteryInfo represents battery levels for AirPods components
type BatteryInfo struct {
	Left  int `json:"left"`
	Right int `json:"right"`
	Case  int `json:"case"`
}

// DeviceInfo represents AirPods device information
type DeviceInfo struct {
	Model           string `json:"model"`
	FirmwareVersion string `json:"firmware_version"`
	SerialNumber    string `json:"serial_number"`
	Connected       bool   `json:"connected"`
}

// AirPodsStatus represents the complete status of AirPods
type AirPodsStatus struct {
	Battery     BatteryInfo `json:"battery"`
	Device      DeviceInfo  `json:"device"`
	AudioMode   AudioMode   `json:"audio_mode"`
	LastUpdated time.Time   `json:"last_updated"`
}

// IsLowBattery checks if any component has low battery
func (b *BatteryInfo) IsLowBattery(threshold int) bool {
	return b.Left <= threshold || b.Right <= threshold || b.Case <= threshold
}

// GetLowestBattery returns the lowest battery level among all components
func (b *BatteryInfo) GetLowestBattery() int {
	min := b.Left
	if b.Right < min {
		min = b.Right
	}
	if b.Case < min {
		min = b.Case
	}
	return min
}