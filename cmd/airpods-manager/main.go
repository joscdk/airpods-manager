package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fyne.io/fyne/v2"

	"airpods-manager/internal/config"
	"airpods-manager/internal/magicpods"
	"airpods-manager/internal/notifications"
	"airpods-manager/internal/ui"
)

const (
	AppName    = "AirPods Manager"
	AppVersion = "1.0.0"
	AppID      = "com.airpods.manager"
)

type App struct {
	settings       *config.Settings
	client         magicpods.AirPodsClient
	mainWindow     *ui.MainWindow
	systemTray     *ui.SystemTray
	notifier       *notifications.Notifier
	
	// State tracking
	lastStatus          *magicpods.AirPodsStatus
	lastConnectionState bool
}

func main() {
	// Parse command line flags
	var (
		version = flag.Bool("version", false, "Show version information")
		debug   = flag.Bool("debug", false, "Enable debug logging")
		hidden  = flag.Bool("hidden", false, "Start with window hidden")
	)
	flag.Parse()

	if *version {
		log.Printf("%s version %s", AppName, AppVersion)
		os.Exit(0)
	}

	// Set up logging
	if *debug {
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	} else {
		log.SetFlags(log.LstdFlags)
	}

	log.Printf("Starting %s version %s", AppName, AppVersion)

	// Load settings
	settings, err := config.LoadSettings()
	if err != nil {
		log.Printf("Failed to load settings, using defaults: %v", err)
		settings = config.DefaultSettings()
	}
	settings.Validate()

	// Create application instance
	app := &App{
		settings: settings,
	}

	// Initialize Hybrid client (MagicPodsCore + AirStatus)
	hybridClient := magicpods.NewHybridClient()
	hybridClient.SetTimeout(time.Duration(settings.UpdateInterval) * time.Second)
	app.client = hybridClient // Type assertion will work due to interface compatibility

	// Check backend availability and show recommendations
	ctx := context.Background()
	if !hybridClient.IsAvailable(ctx) {
		log.Println("⚠️  No AirPods backends detected!")
		log.Println(hybridClient.GetRecommendation())
	} else {
		log.Println("✅ AirPods backends detected:")
		backends := hybridClient.GetBackendStatus()
		for name, available := range backends {
			if available {
				log.Printf("  ✓ %s: Available", name)
			} else {
				log.Printf("  ✗ %s: Not available", name)
			}
		}
		log.Println("")
		log.Println(hybridClient.GetRecommendation())
	}

	// Initialize notification system
	app.notifier = notifications.NewNotifier(AppName)
	app.notifier.SetLowBatteryThreshold(settings.LowBatteryThreshold)

	if !notifications.IsNotificationSupported() {
		log.Println("Desktop notifications are not supported on this system")
	}

	// Create main window
	app.mainWindow = ui.NewMainWindow(app.client)
	
	// Configure window from settings
	app.mainWindow.GetWindow().Resize(fyne.NewSize(float32(settings.WindowWidth), float32(settings.WindowHeight)))

	// Set up status update callback
	app.mainWindow.SetOnStatusUpdate(app.handleStatusUpdate)

	// Initialize system tray if supported
	if ui.IsSystemTraySupported(app.mainWindow.GetApp()) {
		app.systemTray = ui.NewSystemTray(app.mainWindow.GetApp(), app.mainWindow, app.client)
		log.Println("System tray initialized")
	} else {
		log.Println("System tray not supported on this platform")
	}

	// Handle window close to save settings
	app.mainWindow.GetWindow().SetCloseIntercept(func() {
		app.saveWindowSettings()
		if app.systemTray != nil {
			// Hide to system tray instead of closing if tray is available
			app.mainWindow.Hide()
		} else {
			// No system tray, actually quit
			app.shutdown()
		}
	})

	// Set up graceful shutdown
	app.setupGracefulShutdown()

	// Show window unless hidden flag is set
	if !*hidden && !settings.StartMinimized {
		app.mainWindow.Show()
	}

	// Start the application
	log.Println("Application started successfully")
	app.mainWindow.GetApp().Run()
}

// handleStatusUpdate processes status updates from the main window
func (app *App) handleStatusUpdate(status *magicpods.AirPodsStatus) {
	if status == nil {
		return
	}

	// Check for connection state changes
	if app.lastStatus == nil || app.lastStatus.Device.Connected != status.Device.Connected {
		if app.settings.ConnectionNotifications && app.settings.NotificationsEnabled {
			app.notifier.NotifyConnectionStatus(status.Device.Connected, status.Device.Model)
		}
		app.lastConnectionState = status.Device.Connected
	}

	// Check for low battery
	if app.settings.NotificationsEnabled {
		app.notifier.CheckAndNotifyBatteryStatus(&status.Battery)
	}

	// Update system tray
	if app.systemTray != nil {
		app.systemTray.UpdateStatus(status)
	}

	app.lastStatus = status
}

// saveWindowSettings saves the current window position and size
func (app *App) saveWindowSettings() {
	window := app.mainWindow.GetWindow()
	
	// Get window size
	size := window.Canvas().Size()
	
	// Update settings
	app.settings.SetWindowSize(int(size.Width), int(size.Height))
	
	// Save settings
	if err := app.settings.Save(); err != nil {
		log.Printf("Failed to save settings: %v", err)
	}
}

// setupGracefulShutdown sets up signal handling for graceful shutdown
func (app *App) setupGracefulShutdown() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-c
		log.Println("Received shutdown signal, shutting down gracefully...")
		app.shutdown()
	}()
}

// shutdown performs cleanup and exits the application
func (app *App) shutdown() {
	log.Println("Shutting down application...")
	
	// Save window settings
	app.saveWindowSettings()
	
	// Close main window
	if app.mainWindow != nil {
		app.mainWindow.Close()
	}
	
	log.Println("Application shutdown complete")
	os.Exit(0)
}

// Version information
func init() {
	log.SetPrefix("[AirPods Manager] ")
}