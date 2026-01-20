#!/bin/bash
set -e

INSTALL_DIR="$HOME/.local/bin"
CONFIG_DIR="$HOME/.config/mumble"
DATA_DIR="$HOME/.local/share/mumble"
LOG_DIR="$HOME/.local/state/mumble"
SERVICE_FILE="$HOME/.config/systemd/user/mumble.service"

echo "Uninstalling Mumble..."

if [ ! -f "${INSTALL_DIR}/mumble" ]; then
    echo "Mumble is not installed"
    exit 0
fi

echo "Stopping service..."
if systemctl --user is-active --quiet mumble 2>/dev/null; then
    systemctl --user stop mumble
fi

echo "Disabling service..."
if systemctl --user is-enabled --quiet mumble 2>/dev/null; then
    systemctl --user disable mumble
fi

echo "Removing systemd user service..."
if [ -f "${SERVICE_FILE}" ]; then
    systemctl --user daemon-reload 2>/dev/null || true
    rm -f "${SERVICE_FILE}"
fi

echo "Removing binary..."
rm -f "${INSTALL_DIR}/mumble"

echo ""
echo "Uninstallation complete!"
echo ""
echo "Note: Configuration and data files are preserved:"
echo "  - ${CONFIG_DIR}/"
echo "  - ${DATA_DIR}/"
echo "  - ${LOG_DIR}/"
echo ""
echo "Remove them manually if desired."
