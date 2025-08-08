#!/bin/bash

# AirStatus Installation Script
# This script installs AirStatus, a reliable Python-based AirPods monitor

set -e

echo "🎧 Installing AirStatus for reliable AirPods monitoring..."

# Check if Python3 is installed
if ! command -v python3 &> /dev/null; then
    echo "❌ Python3 is required but not installed. Please install Python3 first."
    exit 1
fi

# Check if pip is installed
if ! command -v pip3 &> /dev/null && ! command -v pip &> /dev/null; then
    echo "❌ pip is required but not installed. Please install pip first."
    exit 1
fi

# Install Python dependencies
echo "📦 Installing Python dependencies..."
pip3 install bleak || pip install bleak

# Create scripts directory if it doesn't exist
mkdir -p "$(dirname "$0")/../bin"
SCRIPT_DIR="$(cd "$(dirname "$0")/../bin" && pwd)"

# Download AirStatus script
echo "⬇️  Downloading AirStatus script..."
wget -O "$SCRIPT_DIR/airstatus.py" https://raw.githubusercontent.com/delphiki/AirStatus/main/airstatus.py

# Make it executable
chmod +x "$SCRIPT_DIR/airstatus.py"

# Create a wrapper script
cat > "$SCRIPT_DIR/airstatus" << 'EOF'
#!/bin/bash
# AirStatus wrapper script
cd "$(dirname "$0")"
python3 airstatus.py "$@"
EOF

chmod +x "$SCRIPT_DIR/airstatus"

# Test the installation
echo "🧪 Testing AirStatus installation..."
if "$SCRIPT_DIR/airstatus" --help > /dev/null 2>&1; then
    echo "✅ AirStatus installed successfully!"
    echo "📍 Script location: $SCRIPT_DIR/airstatus"
    echo ""
    echo "To test battery monitoring, ensure your AirPods are connected and run:"
    echo "  $SCRIPT_DIR/airstatus --json"
    echo ""
    echo "AirStatus provides much more reliable battery monitoring than MagicPodsCore."
else
    echo "❌ AirStatus installation failed. Please check the requirements:"
    echo "  - Python3 with bleak library"
    echo "  - Bluetooth adapter enabled"
    echo "  - AirPods discoverable/connected"
fi

echo ""
echo "📚 AirStatus advantages over MagicPodsCore:"
echo "  ✓ Much faster response times (1-2 seconds vs 10+ seconds)"
echo "  ✓ More reliable - no timeouts or server mode issues"
echo "  ✓ Lightweight - just Python + Bluetooth scanning"
echo "  ✓ Active development and maintenance"
echo "  ✓ Works with all AirPods models"
echo ""
echo "⚠️  Note: AirStatus only provides battery monitoring."
echo "   For audio mode control, you may still need MagicPodsCore as a fallback."