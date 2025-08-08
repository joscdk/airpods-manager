package magicpods

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// parseBatteryOutput parses the JSON output from MagicPodsCore battery command
func parseBatteryOutput(output string) (*BatteryInfo, error) {
	var battery BatteryInfo
	if err := json.Unmarshal([]byte(output), &battery); err != nil {
		return nil, fmt.Errorf("failed to parse battery output: %w", err)
	}
	return &battery, nil
}

// parseDeviceOutput parses the JSON output from MagicPodsCore info command
func parseDeviceOutput(output string) (*DeviceInfo, error) {
	var device DeviceInfo
	if err := json.Unmarshal([]byte(output), &device); err != nil {
		return nil, fmt.Errorf("failed to parse device output: %w", err)
	}
	return &device, nil
}

// parseModeOutput parses the output from MagicPodsCore mode command
func parseModeOutput(output string) (AudioMode, error) {
	mode := strings.TrimSpace(strings.ToLower(output))
	
	// Handle JSON format
	if strings.HasPrefix(mode, "{") {
		var modeData struct {
			Mode string `json:"mode"`
		}
		if err := json.Unmarshal([]byte(output), &modeData); err == nil {
			mode = strings.ToLower(modeData.Mode)
		}
	}
	
	return ParseAudioMode(mode), nil
}

// parseBatteryLevel parses individual battery level from string
func parseBatteryLevel(level string) (int, error) {
	level = strings.TrimSpace(level)
	level = strings.TrimSuffix(level, "%")
	
	if level == "unknown" || level == "-" || level == "" {
		return -1, nil
	}
	
	return strconv.Atoi(level)
}