package components

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"airpods-manager/internal/magicpods"
)

// BatteryWidget displays battery information for AirPods
type BatteryWidget struct {
	widget.BaseWidget
	
	leftProgress  *widget.ProgressBar
	rightProgress *widget.ProgressBar
	caseProgress  *widget.ProgressBar
	
	leftLabel  *widget.Label
	rightLabel *widget.Label
	caseLabel  *widget.Label
	
	container *fyne.Container
}

// NewBatteryWidget creates a new battery widget
func NewBatteryWidget() *BatteryWidget {
	w := &BatteryWidget{}
	w.ExtendBaseWidget(w)
	w.createUI()
	return w
}

func (w *BatteryWidget) createUI() {
	// Create progress bars with improved styling
	w.leftProgress = widget.NewProgressBar()
	w.rightProgress = widget.NewProgressBar()
	w.caseProgress = widget.NewProgressBar()
	
	// Set minimum height for better visibility
	w.leftProgress.Resize(fyne.NewSize(0, 20))
	w.rightProgress.Resize(fyne.NewSize(0, 20))
	w.caseProgress.Resize(fyne.NewSize(0, 20))
	
	// Create labels with better formatting
	w.leftLabel = widget.NewLabel("🎧 Left: --")
	w.rightLabel = widget.NewLabel("🎧 Right: --")
	w.caseLabel = widget.NewLabel("📦 Case: --")
	
	// Style labels with better alignment
	w.leftLabel.TextStyle = fyne.TextStyle{Bold: false}
	w.rightLabel.TextStyle = fyne.TextStyle{Bold: false}
	w.caseLabel.TextStyle = fyne.TextStyle{Bold: false}
	w.leftLabel.Alignment = fyne.TextAlignCenter
	w.rightLabel.Alignment = fyne.TextAlignCenter
	w.caseLabel.Alignment = fyne.TextAlignCenter
	
	// Create layout
	leftContainer := container.NewVBox(
		w.leftLabel,
		w.leftProgress,
	)
	
	rightContainer := container.NewVBox(
		w.rightLabel,
		w.rightProgress,
	)
	
	caseContainer := container.NewVBox(
		w.caseLabel,
		w.caseProgress,
	)
	
	// Create a more spacious grid layout
	batteryGrid := container.NewGridWithColumns(3,
		container.NewPadded(leftContainer),
		container.NewPadded(rightContainer),
		container.NewPadded(caseContainer),
	)
	
	w.container = container.NewVBox(
		batteryGrid,
	)
}

// CreateRenderer creates the renderer for the battery widget
func (w *BatteryWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// UpdateBattery updates the battery display with new information
func (w *BatteryWidget) UpdateBattery(battery *magicpods.BatteryInfo) {
	if battery == nil {
		w.setBatteryLevel(w.leftProgress, w.leftLabel, "Left", -1)
		w.setBatteryLevel(w.rightProgress, w.rightLabel, "Right", -1)
		w.setBatteryLevel(w.caseProgress, w.caseLabel, "Case", -1)
		return
	}
	
	w.setBatteryLevel(w.leftProgress, w.leftLabel, "Left", battery.Left)
	w.setBatteryLevel(w.rightProgress, w.rightLabel, "Right", battery.Right)
	w.setBatteryLevel(w.caseProgress, w.caseLabel, "Case", battery.Case)
}

func (w *BatteryWidget) setBatteryLevel(progress *widget.ProgressBar, label *widget.Label, name string, level int) {
	var icon string
	switch name {
	case "Left", "Right":
		icon = "🎧"
	case "Case":
		icon = "📦"
	default:
		icon = "🔋"
	}
	
	if level < 0 {
		progress.SetValue(0)
		label.SetText(fmt.Sprintf("%s %s: --", icon, name))
		return
	}
	
	progress.SetValue(float64(level) / 100.0)
	label.SetText(fmt.Sprintf("%s %s: %d%%", icon, name, level))
	
	// Color coding based on battery level
	if level <= 20 {
		// Low battery - red
		progress.Refresh()
	} else if level <= 50 {
		// Medium battery - yellow/orange
		progress.Refresh()
	} else {
		// Good battery - default/green
		progress.Refresh()
	}
}

// GetLowBatteryComponents returns components with low battery
func (w *BatteryWidget) GetLowBatteryComponents(battery *magicpods.BatteryInfo, threshold int) []string {
	var lowBattery []string
	
	if battery == nil {
		return lowBattery
	}
	
	if battery.Left <= threshold && battery.Left >= 0 {
		lowBattery = append(lowBattery, "Left AirPod")
	}
	if battery.Right <= threshold && battery.Right >= 0 {
		lowBattery = append(lowBattery, "Right AirPod")
	}
	if battery.Case <= threshold && battery.Case >= 0 {
		lowBattery = append(lowBattery, "Case")
	}
	
	return lowBattery
}