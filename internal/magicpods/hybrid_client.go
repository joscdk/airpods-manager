package magicpods

import (
	"context"
	"fmt"
	"log"
	"time"

	"airpods-manager/internal/airstatus"
)

// HybridClient combines MagicPodsCore and AirStatus for optimal reliability
type HybridClient struct {
	magicPodsClient *Client
	airStatusClient *airstatus.Client
	btDetector      *BluetoothDetector
	
	// Configuration
	preferAirStatus     bool
	magicPodsAvailable  bool
	airStatusAvailable  bool
	lastCheckTime       time.Time
	availabilityCheckInterval time.Duration
}

// NewHybridClient creates a new hybrid client with both backends
func NewHybridClient() *HybridClient {
	return &HybridClient{
		magicPodsClient: NewClient(),
		airStatusClient: airstatus.NewClient(),
		btDetector:      NewBluetoothDetector(),
		preferAirStatus: true, // AirStatus is more reliable for battery monitoring
		availabilityCheckInterval: 30 * time.Second, // Check backend availability every 30s
	}
}

// checkBackendAvailability checks which backends are available
func (hc *HybridClient) checkBackendAvailability(ctx context.Context) {
	// Only check periodically to avoid overhead
	if time.Since(hc.lastCheckTime) < hc.availabilityCheckInterval {
		return
	}
	
	hc.lastCheckTime = time.Now()
	
	// Check AirStatus availability (quick check)
	hc.airStatusAvailable = hc.airStatusClient.IsAvailable(ctx)
	
	// Check MagicPodsCore availability (may be slower)
	hc.magicPodsAvailable = hc.magicPodsClient.IsAvailable(ctx)
	
	log.Printf("Backend availability - AirStatus: %v, MagicPodsCore: %v", 
		hc.airStatusAvailable, hc.magicPodsAvailable)
}

// GetBatteryInfo retrieves battery information using the best available backend
func (hc *HybridClient) GetBatteryInfo(ctx context.Context) (*BatteryInfo, error) {
	hc.checkBackendAvailability(ctx)
	
	// Try AirStatus first (faster and more reliable for battery)
	if hc.airStatusAvailable {
		airBattery, err := hc.airStatusClient.GetBatteryInfo(ctx)
		if err == nil {
			// Convert AirStatus battery info to our format
			battery := &BatteryInfo{
				Left:  airBattery.Left,
				Right: airBattery.Right,
				Case:  airBattery.Case,
			}
			log.Printf("Got battery info from AirStatus: L:%d%% R:%d%% C:%d%%", 
				battery.Left, battery.Right, battery.Case)
			return battery, nil
		}
		log.Printf("AirStatus battery request failed: %v", err)
	}
	
	// Fallback to MagicPodsCore
	if hc.magicPodsAvailable {
		battery, err := hc.magicPodsClient.GetBatteryInfo(ctx)
		if err == nil {
			log.Printf("Got battery info from MagicPodsCore: L:%d%% R:%d%% C:%d%%", 
				battery.Left, battery.Right, battery.Case)
			return battery, nil
		}
		log.Printf("MagicPodsCore battery request failed: %v", err)
	}
	
	// Both backends failed, return unavailable data
	log.Printf("Both backends failed, returning unavailable battery data")
	return &BatteryInfo{Left: -1, Right: -1, Case: -1}, nil
}

// GetDeviceInfo retrieves device information using the best available backend
func (hc *HybridClient) GetDeviceInfo(ctx context.Context) (*DeviceInfo, error) {
	hc.checkBackendAvailability(ctx)
	
	// Try AirStatus first for basic device info
	if hc.airStatusAvailable {
		airDevice, err := hc.airStatusClient.GetDeviceInfo(ctx)
		if err == nil {
			// Convert AirStatus device info to our format
			device := &DeviceInfo{
				Model:           airDevice.Model,
				FirmwareVersion: airDevice.FirmwareVersion,
				SerialNumber:    airDevice.SerialNumber,
				Connected:       airDevice.Connected,
			}
			return device, nil
		}
		log.Printf("AirStatus device request failed: %v", err)
	}
	
	// Fallback to MagicPodsCore for more detailed device info
	if hc.magicPodsAvailable {
		device, err := hc.magicPodsClient.GetDeviceInfo(ctx)
		if err == nil {
			return device, nil
		}
		log.Printf("MagicPodsCore device request failed: %v", err)
	}
	
	// Final fallback: Bluetooth detection
	if IsBluetoothAvailable() {
		if btDevice, err := hc.btDetector.FindAirPods(ctx); err == nil {
			return &DeviceInfo{
				Model:           btDevice.Name + " (Bluetooth)",
				FirmwareVersion: "Unknown",
				SerialNumber:    btDevice.MAC,
				Connected:       btDevice.Connected,
			}, nil
		}
	}
	
	// All methods failed
	return &DeviceInfo{
		Model:           "AirPods (Unavailable)",
		FirmwareVersion: "Unknown",
		SerialNumber:    "Unknown",
		Connected:       false,
	}, nil
}

// GetAudioMode retrieves audio mode (only available via MagicPodsCore)
func (hc *HybridClient) GetAudioMode(ctx context.Context) (AudioMode, error) {
	hc.checkBackendAvailability(ctx)
	
	// Audio mode is only available via MagicPodsCore
	if hc.magicPodsAvailable {
		return hc.magicPodsClient.GetAudioMode(ctx)
	}
	
	// Default to Off mode if MagicPodsCore is not available
	return ModeOff, fmt.Errorf("audio mode control requires MagicPodsCore")
}

// SetAudioMode sets audio mode (only available via MagicPodsCore)
func (hc *HybridClient) SetAudioMode(ctx context.Context, mode AudioMode) error {
	hc.checkBackendAvailability(ctx)
	
	// Audio mode control is only available via MagicPodsCore
	if hc.magicPodsAvailable {
		return hc.magicPodsClient.SetAudioMode(ctx, mode)
	}
	
	return fmt.Errorf("audio mode control requires MagicPodsCore - install and configure MagicPodsCore for ANC/Transparency control")
}

// GetStatus retrieves complete AirPods status using hybrid approach
func (hc *HybridClient) GetStatus(ctx context.Context) (*AirPodsStatus, error) {
	// Use separate contexts with shorter timeouts for different operations
	batteryCtx, batteryCancel := context.WithTimeout(ctx, 3*time.Second)
	defer batteryCancel()
	
	deviceCtx, deviceCancel := context.WithTimeout(ctx, 3*time.Second)
	defer deviceCancel()
	
	modeCtx, modeCancel := context.WithTimeout(ctx, 2*time.Second)
	defer modeCancel()
	
	// Get battery info (priority: AirStatus > MagicPodsCore)
	battery, batteryErr := hc.GetBatteryInfo(batteryCtx)
	if batteryErr != nil {
		return nil, fmt.Errorf("failed to get battery info: %w", batteryErr)
	}
	
	// Get device info (priority: AirStatus > MagicPodsCore > Bluetooth)
	device, deviceErr := hc.GetDeviceInfo(deviceCtx)
	if deviceErr != nil {
		return nil, fmt.Errorf("failed to get device info: %w", deviceErr)
	}
	
	// Get audio mode (only from MagicPodsCore, don't fail if unavailable)
	mode, _ := hc.GetAudioMode(modeCtx) // Ignore error
	
	return &AirPodsStatus{
		Battery:     *battery,
		Device:      *device,
		AudioMode:   mode,
		LastUpdated: time.Now(),
	}, nil
}

// IsAvailable checks if any backend is available
func (hc *HybridClient) IsAvailable(ctx context.Context) bool {
	hc.checkBackendAvailability(ctx)
	return hc.airStatusAvailable || hc.magicPodsAvailable
}

// GetBackendStatus returns status of available backends
func (hc *HybridClient) GetBackendStatus() map[string]bool {
	return map[string]bool{
		"AirStatus":      hc.airStatusAvailable,
		"MagicPodsCore":  hc.magicPodsAvailable,
		"Bluetooth":      IsBluetoothAvailable(),
	}
}

// SetTimeout sets timeout for both backends
func (hc *HybridClient) SetTimeout(timeout time.Duration) {
	hc.magicPodsClient.SetTimeout(timeout)
	hc.airStatusClient.SetTimeout(timeout)
}

// GetRecommendation returns setup recommendations based on available backends
func (hc *HybridClient) GetRecommendation() string {
	backends := hc.GetBackendStatus()
	
	if !backends["AirStatus"] && !backends["MagicPodsCore"] {
		return `❌ No AirPods backends available!

Recommended setup:
1. Install AirStatus (fast, reliable battery monitoring):
   ./scripts/install_airstatus.sh

2. Optionally install MagicPodsCore (for ANC/Transparency control):
   - Download from: https://github.com/steam3d/MagicPodsCore
   - Run as: MagicPodsCore --server --port 2020

AirStatus alone provides excellent battery monitoring with much better reliability than MagicPodsCore.`
	}
	
	if backends["AirStatus"] && !backends["MagicPodsCore"] {
		return `✅ AirStatus detected - excellent for battery monitoring!

Current setup: ✓ Fast and reliable battery monitoring via AirStatus

Optional enhancement:
- Install MagicPodsCore for ANC/Transparency control
- Download from: https://github.com/steam3d/MagicPodsCore`
	}
	
	if !backends["AirStatus"] && backends["MagicPodsCore"] {
		return `⚠️  Only MagicPodsCore detected - consider adding AirStatus for better reliability

Recommendation:
1. Install AirStatus for faster battery monitoring:
   ./scripts/install_airstatus.sh

2. Keep MagicPodsCore for ANC/Transparency control

This hybrid setup provides the best of both worlds.`
	}
	
	// Both available
	return `🎉 Optimal setup detected!

✓ AirStatus: Fast, reliable battery monitoring  
✓ MagicPodsCore: ANC/Transparency control
✓ Hybrid client: Automatic fallback between backends

Your setup provides the best balance of speed, reliability, and features.`
}