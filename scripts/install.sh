#!/bin/bash
set -e

VERSION="0.1.0"
INSTALL_DIR="$HOME/.local/bin"
CONFIG_DIR="$HOME/.config/mumble"
DATA_DIR="$HOME/.local/share/mumble"
LOG_DIR="$HOME/.local/state/mumble"
SERVICE_DIR="$HOME/.config/systemd/user"

echo "Installing Mumble v${VERSION} to user directory..."

echo "Creating directories..."
mkdir -p "${INSTALL_DIR}"
mkdir -p "${CONFIG_DIR}"
mkdir -p "${DATA_DIR}/models"
mkdir -p "${LOG_DIR}"
mkdir -p "${SERVICE_DIR}"

echo "Building binary..."
cd "$(dirname "$0")/.."
make build

echo "Installing binary..."
install -m 755 bin/mumble "${INSTALL_DIR}/mumble"

echo "Creating example configuration..."
if [ ! -f "${CONFIG_DIR}/config.toml" ]; then
    install -m 644 config/config.example.toml "${CONFIG_DIR}/config.toml"
    echo "Configuration created at: ${CONFIG_DIR}/config.toml"
else
    echo "Configuration file already exists, skipping..."
fi

echo "Installing systemd user service..."
if [ -f config/systemd/mumble.service ]; then
    install -m 644 config/systemd/mumble.service "${SERVICE_DIR}/mumble.service"
    echo "Systemd user service installed"
    echo ""
    echo "To enable and start the service:"
    echo "  systemctl --user daemon-reload"
    echo "  systemctl --user enable mumble"
    echo "  systemctl --user start mumble"
    echo "  systemctl --user status mumble"
else
    echo "Systemd service file not found"
fi

echo ""
echo "Installation complete!"
echo ""
echo "Next steps:"
echo "1. Edit configuration: ${CONFIG_DIR}/config.toml"
echo "2. Download Whisper model to ${DATA_DIR}/models/"
echo "   wget https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin \\"
echo "        -O ${DATA_DIR}/models/ggml-small.bin"
echo "3. Ensure ${INSTALL_DIR} is in your PATH"
echo "4. Test the app: mumble start"
echo "5. Check status: mumble status"
