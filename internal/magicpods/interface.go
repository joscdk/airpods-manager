package magicpods

import (
	"context"
	"time"
)

// AirPodsClient defines the interface for AirPods clients
type AirPodsClient interface {
	GetBatteryInfo(context.Context) (*BatteryInfo, error)
	GetDeviceInfo(context.Context) (*DeviceInfo, error)
	GetAudioMode(context.Context) (AudioMode, error)
	SetAudioMode(context.Context, AudioMode) error
	GetStatus(context.Context) (*AirPodsStatus, error)
	IsAvailable(context.Context) bool
	SetTimeout(time.Duration)
}

// Ensure our clients implement the interface
var _ AirPodsClient = (*Client)(nil)
var _ AirPodsClient = (*HybridClient)(nil)