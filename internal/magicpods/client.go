package magicpods

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

const (
	DefaultMagicPodsCoreePath = "/usr/local/bin/MagicPodsCore"
	DefaultTimeout            = 30 * time.Second
	DefaultHTTPPort           = 2020
)

// Client handles communication with MagicPodsCore
type Client struct {
	executablePath string
	timeout        time.Duration
	httpPort       int
	useHTTP        bool
	btDetector     *BluetoothDetector
	httpClient     *HTTPClient
	wsClient       *WebSocketClient
}

// NewClient creates a new MagicPodsCore client
func NewClient() *Client {
	return &Client{
		executablePath: DefaultMagicPodsCoreePath,
		timeout:        DefaultTimeout,
		httpPort:       DefaultHTTPPort,
		useHTTP:        false, // Auto-detect
		btDetector:     NewBluetoothDetector(),
		httpClient:     NewHTTPClient(DefaultHTTPPort),
		wsClient:       NewWebSocketClient(DefaultHTTPPort),
	}
}

// NewClientWithPath creates a new client with custom executable path
func NewClientWithPath(path string) *Client {
	return &Client{
		executablePath: path,
		timeout:        DefaultTimeout,
		httpPort:       DefaultHTTPPort,
		useHTTP:        false, // Auto-detect
		btDetector:     NewBluetoothDetector(),
		httpClient:     NewHTTPClient(DefaultHTTPPort),
		wsClient:       NewWebSocketClient(DefaultHTTPPort),
	}
}

// SetTimeout sets the command execution timeout
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// execCommand executes a MagicPodsCore command with timeout and better error handling
func (c *Client) execCommand(ctx context.Context, args ...string) (string, error) {
	// Use much shorter timeout for faster response
	cmdTimeout := 2 * time.Second
	if len(args) > 0 && args[0] == "--version" {
		cmdTimeout = 1 * time.Second // Version check should be fast
	}
	
	ctx, cancel := context.WithTimeout(ctx, cmdTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.executablePath, args...)
	
	// Capture both stdout and stderr
	output, err := cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(output))
	
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("command timed out after %v (this may indicate MagicPodsCore is running in server mode)", cmdTimeout)
		}
		
		// If command failed but we got output, include it in error
		if len(outputStr) > 0 {
			return "", fmt.Errorf("command failed: %w, output: %s", err, outputStr)
		}
		return "", fmt.Errorf("command failed: %w", err)
	}

	return outputStr, nil
}

// GetBatteryInfo retrieves battery information for AirPods
func (c *Client) GetBatteryInfo(ctx context.Context) (*BatteryInfo, error) {
	output, err := c.execCommand(ctx, "battery")
	if err != nil {
		// Check if this looks like a server mode timeout
		if strings.Contains(err.Error(), "timed out") && strings.Contains(err.Error(), "server mode") {
			log.Printf("MagicPodsCore appears to be running in server mode, trying WebSocket API")
			
			// Try WebSocket API first
			if device, wsErr := c.wsClient.GetActiveDeviceInfo(ctx); wsErr == nil {
				log.Printf("Successfully got battery info via WebSocket API")
				return device.ConvertToBatteryInfo(), nil
			} else {
				log.Printf("WebSocket API failed: %v, trying HTTP fallback", wsErr)
			}
			
			// Try HTTP API as fallback
			if battery, httpErr := c.httpClient.GetBatteryViaHTTP(ctx); httpErr == nil {
				log.Printf("Successfully got battery info via HTTP API")
				return battery, nil
			} else {
				log.Printf("HTTP API also failed: %v, returning unavailable data", httpErr)
			}
			
			// Return unavailable data if both APIs fail
			return &BatteryInfo{
				Left:  -1, // -1 indicates unknown/unavailable
				Right: -1,
				Case:  -1,
			}, nil
		}
		return nil, fmt.Errorf("failed to get battery info: %w", err)
	}

	return parseBatteryOutput(output)
}

// GetDeviceInfo retrieves device information for AirPods
func (c *Client) GetDeviceInfo(ctx context.Context) (*DeviceInfo, error) {
	output, err := c.execCommand(ctx, "info")
	if err != nil {
		// Check if this looks like a server mode timeout
		if strings.Contains(err.Error(), "timed out") && strings.Contains(err.Error(), "server mode") {
			log.Printf("MagicPodsCore appears to be running in server mode, trying WebSocket API for device info")
			
			// Try WebSocket API first
			if device, wsErr := c.wsClient.GetActiveDeviceInfo(ctx); wsErr == nil {
				log.Printf("Successfully got device info via WebSocket API")
				return device.ConvertToDeviceInfo(), nil
			} else {
				log.Printf("WebSocket API failed for device info: %v, falling back to Bluetooth detection", wsErr)
			}
			
			// Fall back to Bluetooth detection
			var connected bool
			var deviceName string = "AirPods"
			
			if IsBluetoothAvailable() {
				if btDevice, btErr := c.btDetector.FindAirPods(ctx); btErr == nil {
					connected = btDevice.Connected
					if btDevice.Name != "" {
						deviceName = btDevice.Name
					}
					log.Printf("Bluetooth detection: %s connected=%v", deviceName, connected)
				} else {
					log.Printf("Bluetooth detection failed: %v", btErr)
				}
			} else {
				log.Printf("Bluetooth detection not available")
			}
			
			return &DeviceInfo{
				Model:           deviceName + " (Server Mode)",
				FirmwareVersion: "Unknown",
				SerialNumber:    "Unknown",
				Connected:       connected,
			}, nil
		}
		return nil, fmt.Errorf("failed to get device info: %w", err)
	}

	return parseDeviceOutput(output)
}

// GetAudioMode retrieves the current audio mode
func (c *Client) GetAudioMode(ctx context.Context) (AudioMode, error) {
	output, err := c.execCommand(ctx, "mode")
	if err != nil {
		// Check if this looks like a server mode timeout
		if strings.Contains(err.Error(), "timed out") && strings.Contains(err.Error(), "server mode") {
			log.Printf("MagicPodsCore appears to be running in server mode, returning default mode")
			return ModeOff, nil // Default to Off mode when we can't determine
		}
		return ModeOff, fmt.Errorf("failed to get audio mode: %w", err)
	}

	return parseModeOutput(output)
}

// SetAudioMode sets the audio mode for AirPods
func (c *Client) SetAudioMode(ctx context.Context, mode AudioMode) error {
	_, err := c.execCommand(ctx, "set-mode", mode.String())
	if err != nil {
		// Check if this looks like a server mode timeout
		if strings.Contains(err.Error(), "timed out") && strings.Contains(err.Error(), "server mode") {
			log.Printf("MagicPodsCore appears to be running in server mode, trying WebSocket API")
			
			// Try WebSocket API first
			wsErr := c.setModeViaWebSocket(ctx, mode)
			if wsErr == nil {
				log.Printf("Successfully set audio mode to %s via WebSocket API", mode.String())
				return nil
			} else {
				log.Printf("WebSocket API failed to set mode: %v, trying HTTP fallback", wsErr)
			}
			
			// Try HTTP API as fallback
			httpErr := c.httpClient.SetModeViaHTTP(ctx, mode)
			if httpErr == nil {
				log.Printf("Successfully set audio mode to %s via HTTP API", mode.String())
				return nil
			} else {
				log.Printf("Both WebSocket and HTTP APIs failed to set mode")
				return fmt.Errorf("cannot set audio mode: WebSocket error: %v, HTTP error: %v", wsErr, httpErr)
			}
		}
		return fmt.Errorf("failed to set audio mode to %s: %w", mode.String(), err)
	}

	return nil
}

// setModeViaWebSocket sets audio mode using WebSocket API
func (c *Client) setModeViaWebSocket(ctx context.Context, mode AudioMode) error {
	// First get device info to get the address
	device, err := c.wsClient.GetActiveDeviceInfo(ctx)
	if err != nil {
		return fmt.Errorf("failed to get device info: %w", err)
	}

	if device.Address == "" {
		return fmt.Errorf("device address not available")
	}

	// Map our AudioMode to MagicPodsCore capability
	var ancValue string
	switch mode {
	case ModeOff:
		ancValue = "off"
	case ModeANC:
		ancValue = "anc"
	case ModeTransparency:
		ancValue = "transparency"
	default:
		return fmt.Errorf("unsupported audio mode: %v", mode)
	}

	// Try different possible capability names for ANC control
	capabilityNames := []string{"anc", "noise_control", "noise_cancellation", "active_noise_control"}
	
	for _, capName := range capabilityNames {
		capabilities := map[string]interface{}{
			capName: map[string]interface{}{
				"selected": ancValue,
			},
		}

		err := c.wsClient.SetCapabilities(ctx, device.Address, capabilities)
		if err == nil {
			log.Printf("Successfully set %s capability to %s", capName, ancValue)
			return nil
		}
		log.Printf("Failed to set %s capability: %v", capName, err)
	}

	return fmt.Errorf("failed to set audio mode using any known capability name")
}

// GetStatus retrieves complete AirPods status
func (c *Client) GetStatus(ctx context.Context) (*AirPodsStatus, error) {
	battery, err := c.GetBatteryInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get battery info: %w", err)
	}

	device, err := c.GetDeviceInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get device info: %w", err)
	}

	mode, err := c.GetAudioMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get audio mode: %w", err)
	}

	return &AirPodsStatus{
		Battery:     *battery,
		Device:      *device,
		AudioMode:   mode,
		LastUpdated: time.Now(),
	}, nil
}

// IsAvailable checks if MagicPodsCore is available and working
func (c *Client) IsAvailable(ctx context.Context) bool {
	_, err := c.execCommand(ctx, "--version")
	return err == nil
}