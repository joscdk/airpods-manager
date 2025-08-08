package airstatus

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Client provides AirStatus integration for reliable AirPods battery monitoring
type Client struct {
	pythonPath string
	scriptPath string
	timeout    time.Duration
}

// AirStatusResponse represents the JSON response from AirStatus
type AirStatusResponse struct {
	Status      string `json:"status"`
	Model       string `json:"model"`
	BatteryLeft int    `json:"battery_left"`
	BatteryRight int   `json:"battery_right"`
	BatteryCase int    `json:"battery_case"`
	ChargeLeft  bool   `json:"charge_left"`
	ChargeRight bool   `json:"charge_right"`
	ChargeCase  bool   `json:"charge_case"`
}

// NewClient creates a new AirStatus client
func NewClient() *Client {
	return &Client{
		pythonPath: "python3",
		timeout:    5 * time.Second,
	}
}

// NewClientWithScript creates a new AirStatus client with custom script path
func NewClientWithScript(scriptPath string) *Client {
	return &Client{
		pythonPath: "python3",
		scriptPath: scriptPath,
		timeout:    5 * time.Second,
	}
}

// SetTimeout sets the execution timeout
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// IsAvailable checks if AirStatus is available
func (c *Client) IsAvailable(ctx context.Context) bool {
	// Check if python3 is available
	if _, err := exec.LookPath(c.pythonPath); err != nil {
		return false
	}

	// If no custom script path, check for AirStatus installation
	if c.scriptPath == "" {
		// Try to run airstatus directly
		ctx, cancel := context.WithTimeout(ctx, c.timeout)
		defer cancel()
		
		cmd := exec.CommandContext(ctx, "airstatus", "--help")
		return cmd.Run() == nil
	}

	// Check if custom script exists and is executable
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	
	cmd := exec.CommandContext(ctx, c.pythonPath, c.scriptPath, "--help")
	return cmd.Run() == nil
}

// BatteryInfo represents battery information
type BatteryInfo struct {
	Left  int `json:"left"`
	Right int `json:"right"`
	Case  int `json:"case"`
}

// DeviceInfo represents device information  
type DeviceInfo struct {
	Model           string `json:"model"`
	FirmwareVersion string `json:"firmware_version"`
	SerialNumber    string `json:"serial_number"`
	Connected       bool   `json:"connected"`
}

// GetBatteryInfo retrieves battery information using AirStatus
func (c *Client) GetBatteryInfo(ctx context.Context) (*BatteryInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var cmd *exec.Cmd
	if c.scriptPath != "" {
		cmd = exec.CommandContext(ctx, c.pythonPath, c.scriptPath, "--json")
	} else {
		cmd = exec.CommandContext(ctx, "airstatus", "--json")
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute AirStatus: %w", err)
	}

	var response AirStatusResponse
	if err := json.Unmarshal(output, &response); err != nil {
		return nil, fmt.Errorf("failed to parse AirStatus response: %w", err)
	}

	// Convert to our battery info format
	battery := &BatteryInfo{
		Left:  response.BatteryLeft,
		Right: response.BatteryRight,
		Case:  response.BatteryCase,
	}

	// Handle unavailable readings (AirStatus returns -1 for unavailable)
	if battery.Left < 0 {
		battery.Left = -1
	}
	if battery.Right < 0 {
		battery.Right = -1
	}
	if battery.Case < 0 {
		battery.Case = -1
	}

	return battery, nil
}

// GetDeviceInfo retrieves device information
func (c *Client) GetDeviceInfo(ctx context.Context) (*DeviceInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var cmd *exec.Cmd
	if c.scriptPath != "" {
		cmd = exec.CommandContext(ctx, c.pythonPath, c.scriptPath, "--json")
	} else {
		cmd = exec.CommandContext(ctx, "airstatus", "--json")
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute AirStatus: %w", err)
	}

	var response AirStatusResponse
	if err := json.Unmarshal(output, &response); err != nil {
		return nil, fmt.Errorf("failed to parse AirStatus response: %w", err)
	}

	// Determine connection status
	connected := response.Status == "connected" || 
		(response.BatteryLeft >= 0 || response.BatteryRight >= 0 || response.BatteryCase >= 0)

	device := &DeviceInfo{
		Model:           response.Model,
		FirmwareVersion: "Unknown", // AirStatus doesn't provide firmware info
		SerialNumber:    "Unknown", // AirStatus doesn't provide serial
		Connected:       connected,
	}

	if device.Model == "" {
		device.Model = "AirPods"
	}

	return device, nil
}

// Note: Audio mode control is not supported by AirStatus
// These features require MagicPodsCore or similar advanced integration

// InstallAirStatus provides instructions for installing AirStatus
func InstallAirStatus() string {
	return `To install AirStatus for reliable AirPods monitoring:

1. Install Python dependencies:
   pip install bleak

2. Download AirStatus:
   wget https://raw.githubusercontent.com/delphiki/AirStatus/main/airstatus.py
   chmod +x airstatus.py

3. Or install via package manager (if available):
   # On some distributions
   pip install airstatus

4. Test installation:
   python3 airstatus.py --json

AirStatus is much more reliable than MagicPodsCore for battery monitoring.`
}

// CheckBluetoothConnection performs a quick Bluetooth check
func (c *Client) CheckBluetoothConnection(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Try to scan for AirPods using bluetoothctl
	cmd := exec.CommandContext(ctx, "bluetoothctl", "info")
	output, err := cmd.Output()
	if err != nil {
		return false, nil // Bluetooth might not be available
	}

	// Look for connected AirPods-like devices
	outputStr := strings.ToLower(string(output))
	connected := strings.Contains(outputStr, "connected: yes") &&
		(strings.Contains(outputStr, "airpods") || strings.Contains(outputStr, "headphones"))

	return connected, nil
}