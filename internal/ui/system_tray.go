package ui

import (
	"context"
	"fmt"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"

	"airpods-manager/internal/magicpods"
)

// SystemTray manages the system tray functionality
type SystemTray struct {
	app        fyne.App
	mainWindow *MainWindow
	client     magicpods.AirPodsClient
	
	// Tray menu items
	statusItem     *fyne.MenuItem
	batteryItem    *fyne.MenuItem
	modeItem       *fyne.MenuItem
	showHideItem   *fyne.MenuItem
	quitItem       *fyne.MenuItem
	
	// Current status for tray updates
	lastStatus *magicpods.AirPodsStatus
}

// NewSystemTray creates a new system tray manager
func NewSystemTray(app fyne.App, mainWindow *MainWindow, client magicpods.AirPodsClient) *SystemTray {
	st := &SystemTray{
		app:        app,
		mainWindow: mainWindow,
		client:     client,
	}
	
	st.setupTray()
	return st
}

func (st *SystemTray) setupTray() {
	// Check if system tray is supported
	if desk, ok := st.app.(desktop.App); ok {
		// Create menu items
		st.statusItem = fyne.NewMenuItem("Status: Checking...", nil)
		st.statusItem.Disabled = true
		
		st.batteryItem = fyne.NewMenuItem("Battery: --", nil)
		st.batteryItem.Disabled = true
		
		st.modeItem = fyne.NewMenuItem("Mode: --", nil)
		st.modeItem.Disabled = true
		
		st.showHideItem = fyne.NewMenuItem("Show Window", func() {
			st.toggleMainWindow()
		})
		
		// Mode menu items
		modeOffItem := fyne.NewMenuItem("Off", func() {
			st.setAudioMode(magicpods.ModeOff)
		})
		modeANCItem := fyne.NewMenuItem("ANC", func() {
			st.setAudioMode(magicpods.ModeANC)
		})
		modeTransparencyItem := fyne.NewMenuItem("Transparency", func() {
			st.setAudioMode(magicpods.ModeTransparency)
		})
		
		st.quitItem = fyne.NewMenuItem("Quit", func() {
			st.mainWindow.Close()
		})
		
		// Create main menu
		menu := fyne.NewMenu("AirPods Manager",
			st.statusItem,
			fyne.NewMenuItemSeparator(),
			st.batteryItem,
			st.modeItem,
			fyne.NewMenuItemSeparator(),
			modeOffItem,
			modeANCItem,
			modeTransparencyItem,
			fyne.NewMenuItemSeparator(),
			st.showHideItem,
			st.quitItem,
		)
		
		// Set system tray with headphones icon and menu
		icon := st.getHeadphonesIcon()
		desk.SetSystemTrayIcon(icon)
		desk.SetSystemTrayMenu(menu)
		
		// Force initial tray update
		go func() {
			// Give the tray time to initialize
			time.Sleep(500 * time.Millisecond)
			st.refreshTrayMenu()
		}()
		
		// Set tooltip
		st.updateTrayTooltip("AirPods Manager")
		
		log.Println("System tray initialized")
	} else {
		log.Println("System tray not supported on this platform")
	}
}

// UpdateStatus updates the system tray with new AirPods status
func (st *SystemTray) UpdateStatus(status *magicpods.AirPodsStatus) {
	if status == nil {
		st.setDisconnectedState()
		return
	}
	
	st.lastStatus = status
	
	// Update menu items with battery info
	batteryText := st.formatBatteryText(&status.Battery)
	st.batteryItem.Label = batteryText
	st.modeItem.Label = "Mode: " + status.AudioMode.String()
	
	// Update status item
	var connectionIcon string
	var statusText string
	if status.Device.Connected {
		connectionIcon = "🟢"
		statusText = connectionIcon + " Connected"
	} else {
		connectionIcon = "🔴"
		statusText = connectionIcon + " Disconnected"
	}
	st.statusItem.Label = statusText
	
	// Update tooltip with battery info
	batteryTooltip := fmt.Sprintf("Battery: L:%d%% R:%d%% C:%d%%",
		status.Battery.Left,
		status.Battery.Right,
		status.Battery.Case,
	)
	
	tooltip := fmt.Sprintf("AirPods Manager\n%s\n%s",
		statusText,
		batteryTooltip,
	)
	st.updateTrayTooltip(tooltip)
	
	st.refreshTrayMenu()
}

func (st *SystemTray) setDisconnectedState() {
	st.statusItem.Label = "🔴 Disconnected"
	st.batteryItem.Label = "Battery: --"
	st.modeItem.Label = "Mode: --"
	st.updateTrayTooltip("AirPods Manager\nNot Connected")
	st.refreshTrayMenu()
}

func (st *SystemTray) toggleMainWindow() {
	if st.mainWindow.IsVisible() {
		st.mainWindow.Hide()
	} else {
		st.mainWindow.Show()
	}
	st.refreshTrayMenu()
}

func (st *SystemTray) setAudioMode(mode magicpods.AudioMode) {
	go func() {
		ctx := context.Background()
		err := st.client.SetAudioMode(ctx, mode)
		if err != nil {
			log.Printf("Failed to set audio mode from system tray: %v", err)
			return
		}
		
		log.Printf("Audio mode changed to %s from system tray", mode.String())
	}()
}

func (st *SystemTray) updateTrayTooltip(tooltip string) {
	if desk, ok := st.app.(desktop.App); ok {
		// Note: Fyne doesn't currently support setting system tray tooltips directly
		// This is a placeholder for when the feature becomes available
		_ = desk
		_ = tooltip
	}
}

func (st *SystemTray) refreshTrayMenu() {
	// Force refresh of the system tray menu
	if desk, ok := st.app.(desktop.App); ok {
		// Re-create the menu to force update
		modeOffItem := fyne.NewMenuItem("Off", func() {
			st.setAudioMode(magicpods.ModeOff)
		})
		modeANCItem := fyne.NewMenuItem("ANC", func() {
			st.setAudioMode(magicpods.ModeANC)
		})
		modeTransparencyItem := fyne.NewMenuItem("Transparency", func() {
			st.setAudioMode(magicpods.ModeTransparency)
		})
		
		// Create updated menu
		menu := fyne.NewMenu("AirPods Manager",
			st.statusItem,
			fyne.NewMenuItemSeparator(),
			st.batteryItem,
			st.modeItem,
			fyne.NewMenuItemSeparator(),
			modeOffItem,
			modeANCItem,
			modeTransparencyItem,
			fyne.NewMenuItemSeparator(),
			st.showHideItem,
			st.quitItem,
		)
		
		desk.SetSystemTrayMenu(menu)
	}
}

// SetMainWindowVisibilityCallback sets up a callback to update the show/hide menu item
func (st *SystemTray) SetMainWindowVisibilityCallback() {
	// This would be called when the main window visibility changes
	// For now, we update it in the UpdateStatus method
}

// GetLastStatus returns the last known status
func (st *SystemTray) GetLastStatus() *magicpods.AirPodsStatus {
	return st.lastStatus
}

// IsSystemTraySupported returns whether system tray is supported
func IsSystemTraySupported(app fyne.App) bool {
	_, ok := app.(desktop.App)
	return ok
}

// getHeadphonesIcon returns the custom headphones icon resource
func (st *SystemTray) getHeadphonesIcon() fyne.Resource {
	// For now, use built-in icon that works reliably
	// Custom icon loading in Fyne system tray has issues
	return theme.MediaMusicIcon() // More appropriate than ComputerIcon
}

// formatBatteryText formats battery levels with icons and colors
func (st *SystemTray) formatBatteryText(battery *magicpods.BatteryInfo) string {
	if battery == nil {
		return "Battery: --"
	}
	
	// Format with emojis for visual appeal
	leftIcon := st.getBatteryIcon(battery.Left)
	rightIcon := st.getBatteryIcon(battery.Right)
	caseIcon := st.getBatteryIcon(battery.Case)
	
	return fmt.Sprintf("%s L:%d%% %s R:%d%% %s C:%d%%",
		leftIcon, battery.Left,
		rightIcon, battery.Right,
		caseIcon, battery.Case)
}

// getBatteryIcon returns appropriate battery icon based on level
func (st *SystemTray) getBatteryIcon(level int) string {
	if level < 0 {
		return "❓" // Question mark for unknown
	} else if level <= 10 {
		return "🔴" // Red circle for very low
	} else if level <= 30 {
		return "🟠" // Orange circle for low
	} else if level <= 60 {
		return "🟡" // Yellow circle for medium
	} else {
		return "🟢" // Green circle for good
	}
}

func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	if len(s) == 1 {
		return string(s[0] - 32)
	}
	return string(s[0]-32) + s[1:]
}