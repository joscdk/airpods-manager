package magicpods

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// BluetoothDevice represents a Bluetooth device
type BluetoothDevice struct {
	MAC       string
	Name      string
	Connected bool
	Paired    bool
}

// BluetoothDetector handles Bluetooth device detection
type BluetoothDetector struct {
	timeout time.Duration
}

// NewBluetoothDetector creates a new Bluetooth detector
func NewBluetoothDetector() *BluetoothDetector {
	return &BluetoothDetector{
		timeout: 10 * time.Second,
	}
}

// FindAirPods searches for connected AirPods via Bluetooth
func (bd *BluetoothDetector) FindAirPods(ctx context.Context) (*BluetoothDevice, error) {
	ctx, cancel := context.WithTimeout(ctx, bd.timeout)
	defer cancel()

	// First, get list of devices
	devices, err := bd.getBluetoothDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get bluetooth devices: %w", err)
	}

	// Look for AirPods
	for _, device := range devices {
		if bd.isAirPodsDevice(device.Name) {
			// Get detailed info for this device
			detailed, err := bd.getDeviceInfo(ctx, device.MAC)
			if err != nil {
				// If we can't get details, return what we have
				return &device, nil
			}
			return detailed, nil
		}
	}

	return nil, fmt.Errorf("no AirPods found in Bluetooth devices")
}

// getBluetoothDevices gets list of Bluetooth devices
func (bd *BluetoothDetector) getBluetoothDevices(ctx context.Context) ([]BluetoothDevice, error) {
	cmd := exec.CommandContext(ctx, "bluetoothctl", "devices")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run bluetoothctl devices: %w", err)
	}

	return bd.parseDevicesList(string(output)), nil
}

// parseDevicesList parses the output of "bluetoothctl devices"
func (bd *BluetoothDetector) parseDevicesList(output string) []BluetoothDevice {
	var devices []BluetoothDevice
	
	// Parse lines like: "Device 30:D8:75:1E:A1:96 Jonas's AirPods Pro"
	deviceRegex := regexp.MustCompile(`Device\s+([A-Fa-f0-9:]{17})\s+(.+)`)
	
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if matches := deviceRegex.FindStringSubmatch(line); matches != nil {
			devices = append(devices, BluetoothDevice{
				MAC:  matches[1],
				Name: matches[2],
			})
		}
	}
	
	return devices
}

// getDeviceInfo gets detailed info for a specific device
func (bd *BluetoothDetector) getDeviceInfo(ctx context.Context, mac string) (*BluetoothDevice, error) {
	cmd := exec.CommandContext(ctx, "bluetoothctl", "info", mac)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get device info for %s: %w", mac, err)
	}

	return bd.parseDeviceInfo(mac, string(output)), nil
}

// parseDeviceInfo parses the output of "bluetoothctl info"
func (bd *BluetoothDetector) parseDeviceInfo(mac, output string) *BluetoothDevice {
	device := &BluetoothDevice{
		MAC: mac,
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "Name: ") {
			device.Name = strings.TrimPrefix(line, "Name: ")
		} else if strings.HasPrefix(line, "Alias: ") && device.Name == "" {
			device.Name = strings.TrimPrefix(line, "Alias: ")
		} else if strings.HasPrefix(line, "Connected: ") {
			device.Connected = strings.TrimPrefix(line, "Connected: ") == "yes"
		} else if strings.HasPrefix(line, "Paired: ") {
			device.Paired = strings.TrimPrefix(line, "Paired: ") == "yes"
		}
	}

	return device
}

// isAirPodsDevice checks if a device name indicates AirPods
func (bd *BluetoothDetector) isAirPodsDevice(name string) bool {
	name = strings.ToLower(name)
	
	// Common AirPods patterns
	airpodsPatterns := []string{
		"airpods",
		"air pods",
		"airpod",
	}
	
	for _, pattern := range airpodsPatterns {
		if strings.Contains(name, pattern) {
			return true
		}
	}
	
	return false
}

// isBluetoothAvailable checks if bluetoothctl is available
func IsBluetoothAvailable() bool {
	_, err := exec.LookPath("bluetoothctl")
	return err == nil
}