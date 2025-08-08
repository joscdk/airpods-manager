# AirPods Manager for Linux

A modern Linux desktop application for managing Apple AirPods, providing a native GUI interface to monitor battery levels, control noise cancellation modes, and manage device settings.

![AirPods Manager](assets/screenshot.png)

## Features

- **Battery Monitoring**: Real-time battery levels for left AirPod, right AirPod, and charging case
- **Audio Mode Control**: Toggle between ANC (Active Noise Cancellation), Transparency, and Off modes
- **Device Information**: Display connected AirPods model, firmware version, and connection status
- **System Integration**: System tray icon with quick actions and desktop notifications
- **Low Battery Alerts**: Configurable notifications when battery levels are low
- **Auto-start Support**: Option to start automatically with your desktop session

## Prerequisites

### MagicPodsCore

This application requires [MagicPodsCore](https://github.com/steam3d/MagicPodsCore) to be installed and accessible. MagicPodsCore handles the low-level communication with AirPods.

#### Installing MagicPodsCore

1. Download the latest release from the [MagicPodsCore releases page](https://github.com/steam3d/MagicPodsCore/releases)
2. Extract and install to `/usr/local/bin/MagicPodsCore`
3. Make it executable: `sudo chmod +x /usr/local/bin/MagicPodsCore`

### System Dependencies

The application requires the following system libraries:

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install gcc pkg-config libgl1-mesa-dev xorg-dev libnotify-bin
```

**Fedora/RHEL:**
```bash
sudo dnf install gcc pkg-config mesa-libGL-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libnotify
```

**Arch Linux:**
```bash
sudo pacman -S gcc pkg-config mesa libxcursor libxrandr libxinerama libxi libnotify
```

## Installation

### Option 1: Download Pre-built Binary

1. Download the latest release for your architecture from the [releases page](https://github.com/your-username/airpods-manager/releases)
2. Extract the archive:
   ```bash
   tar -xzf airpods-manager-1.0.0-linux-amd64.tar.gz
   ```
3. Install the binary:
   ```bash
   sudo cp airpods-manager /usr/local/bin/
   sudo chmod +x /usr/local/bin/airpods-manager
   ```

### Option 2: Build from Source

1. **Install Go 1.21 or later**
   ```bash
   # Ubuntu/Debian
   sudo apt-get install golang-go
   
   # Fedora
   sudo dnf install golang
   
   # Arch Linux
   sudo pacman -S go
   ```

2. **Clone the repository**
   ```bash
   git clone https://github.com/your-username/airpods-manager.git
   cd airpods-manager
   ```

3. **Install system dependencies**
   ```bash
   make install-deps-linux
   ```

4. **Build and install**
   ```bash
   make build
   make install
   ```

5. **Create desktop entry (optional)**
   ```bash
   make install-desktop
   ```

## Usage

### Starting the Application

```bash
# Start normally
airpods-manager

# Start hidden (system tray only)
airpods-manager -hidden

# Start with debug logging
airpods-manager -debug

# Show version
airpods-manager -version
```

### Command Line Options

- `-version`: Display version information
- `-debug`: Enable debug logging
- `-hidden`: Start with the main window hidden
- `-config <path>`: Use custom configuration file path

### Main Window

The main window displays:
- **Device Information**: Connection status, AirPods model, and firmware version
- **Battery Levels**: Visual progress bars for left AirPod, right AirPod, and case
- **Audio Mode Control**: Buttons to switch between Off, ANC, and Transparency modes

### System Tray

When running, the application adds an icon to your system tray with:
- Current battery levels in tooltip
- Quick access to audio mode changes
- Show/hide main window option
- Quit application

### Notifications

The application can send desktop notifications for:
- Low battery warnings (configurable threshold)
- Connection/disconnection events
- Audio mode changes (optional)

## Configuration

The application stores its configuration in `~/.config/airpods-manager/settings.json`.

### Configuration Options

```json
{
  "window_width": 480,
  "window_height": 600,
  "window_x": 100,
  "window_y": 100,
  "low_battery_threshold": 20,
  "notifications_enabled": true,
  "connection_notifications": true,
  "mode_change_notifications": false,
  "auto_start": false,
  "start_minimized": false,
  "update_interval_seconds": 5,
  "magic_pods_core_path": "/usr/local/bin/MagicPodsCore",
  "dark_mode": false
}
```

### Settings Description

- `low_battery_threshold`: Battery percentage threshold for low battery notifications (1-100)
- `notifications_enabled`: Enable/disable all desktop notifications
- `connection_notifications`: Show notifications when AirPods connect/disconnect
- `mode_change_notifications`: Show notifications when audio mode changes
- `auto_start`: Start automatically when logging in (requires setup)
- `start_minimized`: Start with window hidden to system tray
- `update_interval_seconds`: How often to check AirPods status (minimum 1 second)
- `magic_pods_core_path`: Path to MagicPodsCore executable

## Development

### Building

```bash
# Set up development environment
make setup

# Build for development
make build-dev

# Run tests
make test

# Run with coverage
make test-coverage

# Format and lint code
make fmt
make lint
make vet
```

### Project Structure

```
airpods-manager/
├── cmd/airpods-manager/     # Main application entry point
├── internal/
│   ├── ui/                  # User interface components
│   │   ├── components/      # Reusable UI widgets
│   │   ├── main_window.go   # Main application window
│   │   └── system_tray.go   # System tray integration
│   ├── magicpods/          # MagicPodsCore client
│   ├── config/             # Configuration management
│   └── notifications/      # Desktop notifications
├── assets/                 # Icons and resources
└── build/                  # Build output
```

### Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes and add tests
4. Run tests: `make test`
5. Format and lint: `make fmt lint`
6. Commit your changes: `git commit -am 'Add feature'`
7. Push to the branch: `git push origin feature-name`
8. Create a Pull Request

## Troubleshooting

### Common Issues

1. **"MagicPodsCore Server Mode Detected" or Command Timeouts**
   - **Cause**: MagicPodsCore 2.0.3+ runs as a server/daemon instead of responding to direct commands
   - **Symptoms**: App shows "Server Mode Detected", battery shows "--", timeouts after 10 seconds
   - **Status**: The app will work with limited functionality (it won't crash)
   - **Solution**: We're working on full server mode support via HTTP API
   - **Workaround**: If you need full functionality now, you may need to use an older MagicPodsCore version that supports direct commands
   - **More info**: See `MAGICPODSCORE_SERVER_MODE.md` for detailed information

2. **"MagicPodsCore not found"**
   - Ensure MagicPodsCore is installed at `/usr/local/bin/MagicPodsCore`
   - Check that it's executable: `ls -la /usr/local/bin/MagicPodsCore`
   - Try running it manually: `/usr/local/bin/MagicPodsCore --version`

3. **"Failed to connect to AirPods"**
   - Make sure your AirPods are paired with your computer via Bluetooth
   - Check Bluetooth status: `bluetoothctl info <MAC_ADDRESS>`
   - Restart Bluetooth service: `sudo systemctl restart bluetooth`

4. **System tray icon not appearing**
   - Ensure your desktop environment supports system tray
   - Check if system tray is enabled in your DE settings
   - Try starting with: `airpods-manager -debug`

4. **Notifications not working**
   - Install libnotify: `sudo apt-get install libnotify-bin`
   - Test notifications: `notify-send "Test" "Message"`
   - Check notification settings in your DE

5. **Build errors**
   - Ensure all system dependencies are installed
   - Update Go to version 1.21 or later: `go version`
   - Clean and rebuild: `make clean build`

### Logs

Enable debug logging to troubleshoot issues:
```bash
airpods-manager -debug
```

Configuration and logs are stored in:
- Config: `~/.config/airpods-manager/`
- Logs: Application logs are written to stdout/stderr

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [MagicPodsCore](https://github.com/steam3d/MagicPodsCore) - The core library that makes AirPods communication possible on Linux
- [Fyne](https://fyne.io/) - Cross-platform GUI framework for Go
- The Go community for excellent tooling and libraries

## Roadmap

- [ ] Support for multiple AirPods devices
- [ ] Custom icons and themes  
- [ ] Audio quality settings
- [ ] Find My AirPods functionality
- [ ] Equalizer presets
- [ ] Better auto-start integration
- [ ] Wayland support improvements
- [ ] Packaging for various distributions (AppImage, Flatpak, Snap)

## Support

If you encounter any issues or have questions:

1. Check the [troubleshooting section](#troubleshooting)
2. Search [existing issues](https://github.com/your-username/airpods-manager/issues)
3. Create a [new issue](https://github.com/your-username/airpods-manager/issues/new) with:
   - Your Linux distribution and version
   - Go version (`go version`)
   - MagicPodsCore version
   - Debug logs (`airpods-manager -debug`)
   - Steps to reproduce the problem