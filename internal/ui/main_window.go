package ui

import (
	"context"
	"log"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"airpods-manager/internal/magicpods"
	"airpods-manager/internal/ui/components"
)

const (
	UpdateInterval        = 5 * time.Second
	WindowWidth          = 520
	WindowHeight         = 650
	WindowTitle          = "AirPods Manager"
)

// MainWindow represents the main application window
type MainWindow struct {
	app    fyne.App
	window fyne.Window
	client magicpods.AirPodsClient
	
	// UI Components
	batteryWidget    *components.BatteryWidget
	modeSelectorWidget *components.ModeSelectorWidget
	deviceInfoWidget *components.DeviceInfoWidget
	
	// Status
	statusLabel      *widget.Label
	lastUpdateLabel  *widget.Label
	refreshButton    *widget.Button
	
	// Update management
	updateTicker *time.Ticker
	stopChan     chan bool
	
	// Callbacks
	onStatusUpdate func(*magicpods.AirPodsStatus)
}

// NewMainWindow creates a new main window
func NewMainWindow(client magicpods.AirPodsClient) *MainWindow {
	a := app.NewWithID("com.airpods.manager")
	a.SetIcon(theme.ComputerIcon()) // TODO: Replace with AirPods icon
	
	w := &MainWindow{
		app:      a,
		window:   a.NewWindow(WindowTitle),
		client:   client,
		stopChan: make(chan bool),
	}
	
	w.setupWindow()
	w.createUI()
	w.startPeriodicUpdates()
	
	return w
}

func (w *MainWindow) setupWindow() {
	w.window.Resize(fyne.NewSize(WindowWidth, WindowHeight))
	w.window.SetFixedSize(true)
	w.window.CenterOnScreen()
	
	// Handle window close
	w.window.SetCloseIntercept(func() {
		w.Hide()
	})
}

func (w *MainWindow) createUI() {
	// Create components
	w.batteryWidget = components.NewBatteryWidget()
	w.modeSelectorWidget = components.NewModeSelectorWidget(w.client)
	w.deviceInfoWidget = components.NewDeviceInfoWidget()
	
	// Set mode change callback
	w.modeSelectorWidget.SetOnModeChange(func(mode magicpods.AudioMode) {
		log.Printf("Audio mode changed to: %s", mode.String())
		w.updateStatus()
	})
	
	// Create status section
	w.statusLabel = widget.NewLabel("Status: Checking...")
	w.statusLabel.Alignment = fyne.TextAlignCenter
	
	w.lastUpdateLabel = widget.NewLabel("Last update: Never")
	w.lastUpdateLabel.Alignment = fyne.TextAlignCenter
	
	w.refreshButton = widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), func() {
		w.updateStatus()
	})
	
	statusContainer := container.NewVBox(
		w.statusLabel,
		w.lastUpdateLabel,
		w.refreshButton,
	)
	
	// Create main layout with better spacing and styling
	content := container.NewVBox(
		// Header with modern styling
		widget.NewCard("Status", "Connection and update information", statusContainer),
		
		// Device info with icon and title
		widget.NewCard("Device Information", "Details about your AirPods", w.deviceInfoWidget),
		
		// Battery info with enhanced styling
		widget.NewCard("Battery Levels", "Current charge status", w.batteryWidget),
		
		// Mode selector with description
		widget.NewCard("Audio Modes", "Noise cancellation and transparency controls", w.modeSelectorWidget),
	)
	
	// Create scroll container with better padding and spacing
	scroll := container.NewScroll(content)
	scroll.SetMinSize(fyne.NewSize(WindowWidth-30, WindowHeight-50))
	
	// Add more padding for a cleaner look
	mainContainer := container.NewBorder(
		nil, nil, nil, nil,
		container.NewPadded(scroll),
	)
	
	w.window.SetContent(mainContainer)
	
	// Initial update
	w.updateStatus()
}

// Show displays the main window
func (w *MainWindow) Show() {
	w.window.Show()
}

// Hide hides the main window
func (w *MainWindow) Hide() {
	w.window.Hide()
}

// Close closes the application
func (w *MainWindow) Close() {
	w.stopPeriodicUpdates()
	w.app.Quit()
}

// IsVisible returns whether the window is currently visible
func (w *MainWindow) IsVisible() bool {
	return w.window.Content().Visible()
}

// SetOnStatusUpdate sets the callback for status updates
func (w *MainWindow) SetOnStatusUpdate(callback func(*magicpods.AirPodsStatus)) {
	w.onStatusUpdate = callback
}

func (w *MainWindow) startPeriodicUpdates() {
	w.updateTicker = time.NewTicker(UpdateInterval)
	
	go func() {
		for {
			select {
			case <-w.updateTicker.C:
				w.updateStatus()
			case <-w.stopChan:
				return
			}
		}
	}()
}

func (w *MainWindow) stopPeriodicUpdates() {
	if w.updateTicker != nil {
		w.updateTicker.Stop()
	}
	
	select {
	case w.stopChan <- true:
	default:
	}
}

func (w *MainWindow) updateStatus() {
	go func() {
		ctx := context.Background()
		
		// Update status label on UI thread
		fyne.Do(func() {
			w.statusLabel.SetText("Status: Updating...")
		})
		
		// Check if MagicPodsCore is available
		if !w.client.IsAvailable(ctx) {
			w.handleUpdateError("MagicPodsCore not available or not responding")
			return
		}
		
		// Get full status
		status, err := w.client.GetStatus(ctx)
		if err != nil {
			w.handleUpdateError("Failed to get AirPods status: " + err.Error())
			return
		}
		
		// Update UI components on UI thread
		fyne.Do(func() {
			w.batteryWidget.UpdateBattery(&status.Battery)
			w.modeSelectorWidget.UpdateMode(status.AudioMode)
			w.deviceInfoWidget.UpdateDeviceInfo(&status.Device)
			
			// Update status labels
			if status.Device.Connected {
				w.statusLabel.SetText("Status: Connected")
			} else {
				w.statusLabel.SetText("Status: Disconnected")
			}
			
			w.lastUpdateLabel.SetText("Last update: " + time.Now().Format("15:04:05"))
		})
		
		// Call status update callback
		if w.onStatusUpdate != nil {
			w.onStatusUpdate(status)
		}
		
		log.Printf("Status updated: Connected=%v, Mode=%s, Battery=(L:%d%%, R:%d%%, C:%d%%)",
			status.Device.Connected,
			status.AudioMode.String(),
			status.Battery.Left,
			status.Battery.Right,
			status.Battery.Case,
		)
	}()
}

func (w *MainWindow) handleUpdateError(errMsg string) {
	// All UI updates must be on the UI thread
	fyne.Do(func() {
		// Check if this is a server mode issue
		if strings.Contains(errMsg, "server mode") {
			w.statusLabel.SetText("Status: Server Mode - Limited Info")
			w.lastUpdateLabel.SetText("Using Bluetooth detection for connection status")
			
			// The device info should come from the actual GetStatus call,
			// so we don't need to create mock data here anymore
			// Just show empty battery info since that's not available
			w.batteryWidget.UpdateBattery(nil)
		} else {
			w.statusLabel.SetText("Status: Error")
			w.lastUpdateLabel.SetText("Error: " + errMsg)
			
			// Reset UI components to show disconnected state
			w.batteryWidget.UpdateBattery(nil)
			w.deviceInfoWidget.UpdateDeviceInfo(nil)
		}
	})
	
	log.Printf("Update error: %s", errMsg)
}

// GetApp returns the Fyne application instance
func (w *MainWindow) GetApp() fyne.App {
	return w.app
}

// GetWindow returns the main window
func (w *MainWindow) GetWindow() fyne.Window {
	return w.window
}

// GetCurrentStatus returns the last known status
func (w *MainWindow) GetCurrentStatus() *magicpods.AirPodsStatus {
	// This would require storing the last status
	// For now, we'll get fresh status
	ctx := context.Background()
	status, err := w.client.GetStatus(ctx)
	if err != nil {
		return nil
	}
	return status
}