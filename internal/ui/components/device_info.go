package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"airpods-manager/internal/magicpods"
)

// DeviceInfoWidget displays AirPods device information
type DeviceInfoWidget struct {
	widget.BaseWidget
	
	modelLabel     *widget.Label
	firmwareLabel  *widget.Label
	serialLabel    *widget.Label
	statusLabel    *widget.Label
	statusIcon     *widget.Icon
	
	container *fyne.Container
}

// NewDeviceInfoWidget creates a new device info widget
func NewDeviceInfoWidget() *DeviceInfoWidget {
	w := &DeviceInfoWidget{}
	w.ExtendBaseWidget(w)
	w.createUI()
	return w
}

func (w *DeviceInfoWidget) createUI() {
	// Create labels with modern styling
	w.modelLabel = widget.NewLabel("🎧 Model: --")
	w.firmwareLabel = widget.NewLabel("🔄 Firmware: --")
	w.serialLabel = widget.NewLabel("🏷️ Serial: --")
	w.statusLabel = widget.NewLabel("Not Connected")
	
	// Add better text styling
	w.modelLabel.TextStyle = fyne.TextStyle{Monospace: false}
	w.firmwareLabel.TextStyle = fyne.TextStyle{Monospace: false}
	w.serialLabel.TextStyle = fyne.TextStyle{Monospace: true}
	w.statusLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	// Status icon
	w.statusIcon = widget.NewIcon(theme.ErrorIcon())
	
	// Status container with icon and label - better spacing
	statusContainer := container.NewBorder(
		nil, nil, w.statusIcon, nil,
		container.NewPadded(w.statusLabel),
	)
	
	// Info container with better spacing
	infoContainer := container.NewVBox(
		container.NewPadded(w.modelLabel),
		container.NewPadded(w.firmwareLabel),
		container.NewPadded(w.serialLabel),
	)
	
	w.container = container.NewVBox(
		statusContainer,
		widget.NewSeparator(),
		infoContainer,
	)
}

// CreateRenderer creates the renderer for the device info widget
func (w *DeviceInfoWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// UpdateDeviceInfo updates the device information display
func (w *DeviceInfoWidget) UpdateDeviceInfo(device *magicpods.DeviceInfo) {
	if device == nil {
		w.setDisconnectedState()
		return
	}
	
	// Update connection status
	if device.Connected {
		w.statusLabel.SetText("Connected")
		w.statusIcon.SetResource(theme.ConfirmIcon())
	} else {
		w.statusLabel.SetText("Disconnected")
		w.statusIcon.SetResource(theme.ErrorIcon())
	}
	
	// Update device information with icons
	if device.Model != "" {
		w.modelLabel.SetText("🎧 Model: " + device.Model)
	} else {
		w.modelLabel.SetText("🎧 Model: Unknown")
	}
	
	if device.FirmwareVersion != "" {
		w.firmwareLabel.SetText("🔄 Firmware: " + device.FirmwareVersion)
	} else {
		w.firmwareLabel.SetText("🔄 Firmware: Unknown")
	}
	
	if device.SerialNumber != "" {
		// Mask part of serial number for privacy
		masked := maskSerialNumber(device.SerialNumber)
		w.serialLabel.SetText("🏷️ Serial: " + masked)
	} else {
		w.serialLabel.SetText("🏷️ Serial: Unknown")
	}
}

func (w *DeviceInfoWidget) setDisconnectedState() {
	w.statusLabel.SetText("Not Connected")
	w.statusIcon.SetResource(theme.ErrorIcon())
	w.modelLabel.SetText("🎧 Model: --")
	w.firmwareLabel.SetText("🔄 Firmware: --")
	w.serialLabel.SetText("🏷️ Serial: --")
}

// GetConnectionStatus returns the current connection status
func (w *DeviceInfoWidget) GetConnectionStatus() string {
	return w.statusLabel.Text
}

// maskSerialNumber masks part of the serial number for privacy
func maskSerialNumber(serial string) string {
	if len(serial) <= 4 {
		return serial
	}
	
	// Show first 2 and last 2 characters, mask the rest
	if len(serial) <= 8 {
		return serial[:2] + "****" + serial[len(serial)-2:]
	}
	
	return serial[:3] + "****" + serial[len(serial)-3:]
}

// UpdateConnectionStatus updates only the connection status
func (w *DeviceInfoWidget) UpdateConnectionStatus(connected bool) {
	if connected {
		w.statusLabel.SetText("Connected")
		w.statusIcon.SetResource(theme.ConfirmIcon())
	} else {
		w.statusLabel.SetText("Disconnected")
		w.statusIcon.SetResource(theme.ErrorIcon())
	}
}