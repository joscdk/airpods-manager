package components

import (
	"context"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"airpods-manager/internal/magicpods"
)

// ModeSelectorWidget provides UI for changing audio modes
type ModeSelectorWidget struct {
	widget.BaseWidget
	
	client       magicpods.AirPodsClient
	currentMode  magicpods.AudioMode
	onModeChange func(magicpods.AudioMode)
	
	offButton          *widget.Button
	ancButton          *widget.Button
	transparencyButton *widget.Button
	
	statusLabel *widget.Label
	container   *fyne.Container
}

// NewModeSelectorWidget creates a new mode selector widget
func NewModeSelectorWidget(client magicpods.AirPodsClient) *ModeSelectorWidget {
	w := &ModeSelectorWidget{
		client:      client,
		currentMode: magicpods.ModeOff,
	}
	w.ExtendBaseWidget(w)
	w.createUI()
	return w
}

func (w *ModeSelectorWidget) createUI() {
	// Create mode buttons with better icons and styling
	w.offButton = widget.NewButtonWithIcon("🔇 Off", theme.MediaStopIcon(), func() {
		w.setMode(magicpods.ModeOff)
	})
	w.offButton.Resize(fyne.NewSize(120, 40))
	
	w.ancButton = widget.NewButtonWithIcon("🔇 ANC", theme.VolumeDownIcon(), func() {
		w.setMode(magicpods.ModeANC)
	})
	w.ancButton.Resize(fyne.NewSize(120, 40))
	
	w.transparencyButton = widget.NewButtonWithIcon("🔊 Transparency", theme.VolumeUpIcon(), func() {
		w.setMode(magicpods.ModeTransparency)
	})
	w.transparencyButton.Resize(fyne.NewSize(120, 40))
	
	// Status label with better styling
	w.statusLabel = widget.NewLabel("🎧 Mode: Off")
	w.statusLabel.Alignment = fyne.TextAlignCenter
	w.statusLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	// Button container with better spacing
	buttonContainer := container.NewGridWithColumns(3,
		container.NewPadded(w.offButton),
		container.NewPadded(w.ancButton),
		container.NewPadded(w.transparencyButton),
	)
	
	// Description text
	descLabel := widget.NewLabel("Choose your preferred audio mode")
	descLabel.Alignment = fyne.TextAlignCenter
	descLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	w.container = container.NewVBox(
		container.NewPadded(w.statusLabel),
		container.NewPadded(descLabel),
		buttonContainer,
	)
	
	w.updateButtonStates()
}

// CreateRenderer creates the renderer for the mode selector widget
func (w *ModeSelectorWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// SetOnModeChange sets the callback for mode changes
func (w *ModeSelectorWidget) SetOnModeChange(callback func(magicpods.AudioMode)) {
	w.onModeChange = callback
}

// UpdateMode updates the current mode display
func (w *ModeSelectorWidget) UpdateMode(mode magicpods.AudioMode) {
	w.currentMode = mode
	var modeIcon string
	switch mode {
	case magicpods.ModeOff:
		modeIcon = "🔇"
	case magicpods.ModeANC:
		modeIcon = "🔇"
	case magicpods.ModeTransparency:
		modeIcon = "🔊"
	default:
		modeIcon = "🎧"
	}
	w.statusLabel.SetText(modeIcon + " Mode: " + capitalizeFirst(mode.String()))
	w.updateButtonStates()
}

func (w *ModeSelectorWidget) setMode(mode magicpods.AudioMode) {
	if w.client == nil {
		log.Println("No MagicPodsCore client available")
		return
	}
	
	// Disable all buttons during mode change
	w.setButtonsEnabled(false)
	w.statusLabel.SetText("Changing mode...")
	
	go func() {
		ctx := context.Background()
		err := w.client.SetAudioMode(ctx, mode)
		
		// Update UI on UI thread
		fyne.Do(func() {
			// Re-enable buttons
			w.setButtonsEnabled(true)
			
			if err != nil {
				log.Printf("Failed to set audio mode: %v", err)
				w.statusLabel.SetText("Error: " + err.Error())
				return
			}
			
			// Update UI on success
			w.currentMode = mode
			var modeIcon string
			switch mode {
			case magicpods.ModeOff:
				modeIcon = "🔇"
			case magicpods.ModeANC:
				modeIcon = "🔇"
			case magicpods.ModeTransparency:
				modeIcon = "🔊"
			default:
				modeIcon = "🎧"
			}
			w.statusLabel.SetText(modeIcon + " Mode: " + capitalizeFirst(mode.String()))
			w.updateButtonStates()
		})
		
		// Call callback if set (this doesn't need to be on UI thread)
		if w.onModeChange != nil && err == nil {
			w.onModeChange(mode)
		}
	}()
}

func (w *ModeSelectorWidget) updateButtonStates() {
	// Reset all button styles
	w.offButton.Importance = widget.MediumImportance
	w.ancButton.Importance = widget.MediumImportance
	w.transparencyButton.Importance = widget.MediumImportance
	
	// Highlight current mode
	switch w.currentMode {
	case magicpods.ModeOff:
		w.offButton.Importance = widget.HighImportance
	case magicpods.ModeANC:
		w.ancButton.Importance = widget.HighImportance
	case magicpods.ModeTransparency:
		w.transparencyButton.Importance = widget.HighImportance
	}
	
	w.offButton.Refresh()
	w.ancButton.Refresh()
	w.transparencyButton.Refresh()
}

func (w *ModeSelectorWidget) setButtonsEnabled(enabled bool) {
	if enabled {
		w.offButton.Enable()
		w.ancButton.Enable()
		w.transparencyButton.Enable()
	} else {
		w.offButton.Disable()
		w.ancButton.Disable()
		w.transparencyButton.Disable()
	}
}

func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(s[0]-32) + s[1:]
}