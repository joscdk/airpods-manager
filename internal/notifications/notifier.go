package notifications

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"airpods-manager/internal/magicpods"
)

// NotificationLevel represents the importance of a notification
type NotificationLevel int

const (
	NotificationLevelInfo NotificationLevel = iota
	NotificationLevelWarning
	NotificationLevelError
)

// Notifier handles desktop notifications
type Notifier struct {
	appName              string
	lowBatteryThreshold  int
	lastLowBatteryNotify time.Time
	lastStatusNotify     time.Time
	notificationCooldown time.Duration
}

// NewNotifier creates a new notification manager
func NewNotifier(appName string) *Notifier {
	return &Notifier{
		appName:              appName,
		lowBatteryThreshold:  20, // Default 20%
		notificationCooldown: 5 * time.Minute,
	}
}

// SetLowBatteryThreshold sets the battery level threshold for notifications
func (n *Notifier) SetLowBatteryThreshold(threshold int) {
	n.lowBatteryThreshold = threshold
}

// SendNotification sends a desktop notification
func (n *Notifier) SendNotification(title, message string, level NotificationLevel) error {
	switch runtime.GOOS {
	case "linux":
		return n.sendLinuxNotification(title, message, level)
	case "darwin":
		return n.sendMacOSNotification(title, message, level)
	case "windows":
		return n.sendWindowsNotification(title, message, level)
	default:
		log.Printf("Notifications not supported on %s", runtime.GOOS)
		return fmt.Errorf("notifications not supported on %s", runtime.GOOS)
	}
}

// CheckAndNotifyBatteryStatus checks battery levels and sends notifications if needed
func (n *Notifier) CheckAndNotifyBatteryStatus(battery *magicpods.BatteryInfo) {
	if battery == nil {
		return
	}
	
	// Check if enough time has passed since last notification
	if time.Since(n.lastLowBatteryNotify) < n.notificationCooldown {
		return
	}
	
	var lowBatteryComponents []string
	
	// Only warn about batteries that are actually connected and low
	// 0% usually means disconnected/not available, so we need a higher threshold
	if battery.Left <= n.lowBatteryThreshold && battery.Left > 5 {
		lowBatteryComponents = append(lowBatteryComponents, fmt.Sprintf("Left AirPod (%d%%)", battery.Left))
	}
	if battery.Right <= n.lowBatteryThreshold && battery.Right > 5 {
		lowBatteryComponents = append(lowBatteryComponents, fmt.Sprintf("Right AirPod (%d%%)", battery.Right))
	}
	if battery.Case <= n.lowBatteryThreshold && battery.Case > 5 {
		lowBatteryComponents = append(lowBatteryComponents, fmt.Sprintf("Case (%d%%)", battery.Case))
	}
	
	if len(lowBatteryComponents) > 0 {
		title := "AirPods Low Battery"
		message := "Low battery: " + strings.Join(lowBatteryComponents, ", ")
		
		err := n.SendNotification(title, message, NotificationLevelWarning)
		if err != nil {
			log.Printf("Failed to send low battery notification: %v", err)
		} else {
			n.lastLowBatteryNotify = time.Now()
		}
	}
}

// NotifyConnectionStatus sends a notification about connection status changes
func (n *Notifier) NotifyConnectionStatus(connected bool, deviceModel string) {
	// Check cooldown
	if time.Since(n.lastStatusNotify) < time.Minute {
		return
	}
	
	var title, message string
	var level NotificationLevel
	
	if connected {
		title = "AirPods Connected"
		if deviceModel != "" {
			message = fmt.Sprintf("%s connected successfully", deviceModel)
		} else {
			message = "AirPods connected successfully"
		}
		level = NotificationLevelInfo
	} else {
		title = "AirPods Disconnected"
		message = "AirPods have been disconnected"
		level = NotificationLevelInfo
	}
	
	err := n.SendNotification(title, message, level)
	if err != nil {
		log.Printf("Failed to send connection status notification: %v", err)
	} else {
		n.lastStatusNotify = time.Now()
	}
}

// NotifyModeChange sends a notification about audio mode changes
func (n *Notifier) NotifyModeChange(mode magicpods.AudioMode) {
	title := "AirPods Mode Changed"
	message := fmt.Sprintf("Audio mode changed to %s", capitalizeFirst(mode.String()))
	
	err := n.SendNotification(title, message, NotificationLevelInfo)
	if err != nil {
		log.Printf("Failed to send mode change notification: %v", err)
	}
}

// sendLinuxNotification sends a notification on Linux using notify-send
func (n *Notifier) sendLinuxNotification(title, message string, level NotificationLevel) error {
	args := []string{
		"--app-name=" + n.appName,
		"--expire-time=5000", // 5 seconds
	}
	
	// Set urgency based on level
	switch level {
	case NotificationLevelWarning:
		args = append(args, "--urgency=normal")
	case NotificationLevelError:
		args = append(args, "--urgency=critical")
	default:
		args = append(args, "--urgency=low")
	}
	
	// Add icon based on level
	switch level {
	case NotificationLevelWarning:
		args = append(args, "--icon=dialog-warning")
	case NotificationLevelError:
		args = append(args, "--icon=dialog-error")
	default:
		args = append(args, "--icon=dialog-information")
	}
	
	args = append(args, title, message)
	
	cmd := exec.Command("notify-send", args...)
	return cmd.Run()
}

// sendMacOSNotification sends a notification on macOS using osascript
func (n *Notifier) sendMacOSNotification(title, message string, level NotificationLevel) error {
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, message, title)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

// sendWindowsNotification sends a notification on Windows (placeholder)
func (n *Notifier) sendWindowsNotification(title, message string, level NotificationLevel) error {
	// Windows notifications would require more complex implementation
	// For now, just log the notification
	log.Printf("Windows notification: %s: %s", title, message)
	return nil
}

// IsNotificationSupported checks if desktop notifications are supported
func IsNotificationSupported() bool {
	switch runtime.GOOS {
	case "linux":
		_, err := exec.LookPath("notify-send")
		return err == nil
	case "darwin":
		_, err := exec.LookPath("osascript")
		return err == nil
	case "windows":
		return false // Not implemented yet
	default:
		return false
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