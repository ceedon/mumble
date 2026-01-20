# Mumble

Real-time audio transcription service for Linux using Whisper model with support for PipeWire/PulseAudio audio sources.

## Current Status

**Fully Functional ✅** - Low-latency streaming transcription (~3-4s latency)

## Features

- **Low-latency streaming transcription** (~3-4 second latency)
- Real-time audio capture via PipeWire/PulseAudio
- Whisper model integration (tiny/base/small/medium/large)
- Auto-detect audio input devices
- TOML configuration with XDG-compliant paths
- Rotating log file output

## Installation

### Prerequisites

- Go 1.21+
- CMake (for building whisper.cpp)
- GCC/G++ with OpenMP support
- PipeWire or PulseAudio (for audio capture via `parec`)

### Build from Source

```bash
# Clone repository
git clone https://github.com/ceedon/mumble.git
cd mumble

# First-time setup: build whisper.cpp and download model
make dev-setup

# Build mumble binary
make build

# Auto-detect your microphone
./bin/mumble configure

# Start transcribing
./bin/mumble start
```

### Install as User Service

Mumble is designed to run as a user service without requiring root access.

```bash
# Run installation script
./scripts/install.sh

# Edit configuration
nano ~/.config/mumble/config.toml

# Ensure ~/.local/bin is in your PATH
export PATH="$HOME/.local/bin:$PATH"

# Test the app
mumble start
mumble status
mumble stop
```

If you want to use systemd user service:

```bash
# Reload systemd
systemctl --user daemon-reload

# Enable at login
systemctl --user enable mumble

# Start service
systemctl --user start mumble

# Check status
systemctl --user status mumble
```

### Uninstall

```bash
./scripts/uninstall.sh
```

## Configuration

Configuration is stored in `~/.config/mumble/config.toml`. Key sections:

```toml
[audio]
source = "pipewire"
device = "default"  # Use ./bin/mumble configure to auto-detect

[whisper]
# tiny recommended for streaming mode (fast inference)
model_size = "tiny"
language = "auto"
threads = 4

[transcription]
# Streaming mode (default) - low-latency dictation
streaming = true
step_ms = 3000      # Transcribe every 3 seconds
window_ms = 10000   # Use 10-second audio window
```

See `config/config.example.toml` for full configuration options.

## Usage

### Command Line Interface

```bash
# Show version
mumble version

# Auto-detect and configure audio device
mumble configure
mumble configure --list  # List available devices

# Start transcription (runs in foreground)
mumble start

# Check if running
mumble status

# Stop transcription
mumble stop
```

### Output

Transcription output is written to `~/.local/state/mumble/transcription.log`:

```bash
# Watch transcription in real-time
tail -f ~/.local/state/mumble/transcription.log
```

## Audio Sources

Mumble uses `parec` for audio capture, which works with both PipeWire and PulseAudio.

### Auto-detect Device

```bash
# Find and configure a working microphone
./bin/mumble configure

# List all available audio sources
./bin/mumble configure --list
```

### Manual Configuration

```toml
[audio]
source = "pipewire"  # or "pulseaudio"
device = "alsa_input.usb-Your_Microphone.analog-stereo"
```

List available sources manually:
```bash
pactl list sources short
```

## Whisper Models

Models are downloaded to `~/.local/share/mumble/models/`.

```bash
# Download models via make targets
make model-download-tiny     # ~75MB - recommended for streaming
make model-download-base     # ~142MB
make model-download-small    # ~466MB
make model-download          # Downloads base model (default)

# List downloaded models
make model-list
```

Configure which model to use:

```toml
[whisper]
model_size = "tiny"  # tiny, base, small, medium, or large
```

**Recommendation**: Use `tiny` model for streaming mode (best latency).

## Development

```bash
make dev-setup    # First-time setup (whisper.cpp + model)
make build        # Build mumble binary
make test         # Run all tests
make test-unit    # Run unit tests only (no whisper integration)
make fmt          # Format code
make lint         # Run linter
```

## Architecture

```
mumble/
├── cmd/mumble/           # CLI entry point
├── internal/
│   ├── cli/              # Cobra commands (start, stop, status, configure)
│   ├── config/           # Configuration management
│   ├── daemon/           # Process lifecycle (PID, signals)
│   ├── audio/            # Audio capture via parec
│   ├── whisper/          # Whisper CGO bindings
│   ├── pipeline/         # Orchestration
│   └── output/           # File rotation, formatters
├── config/               # Example configuration
└── third_party/whisper.cpp/  # Whisper C++ library
```

## License

MIT License

## Quick Start

```bash
# Clone and build
git clone https://github.com/ceedon/mumble.git && cd mumble
make dev-setup    # Build whisper.cpp + download model
make build

# Configure audio device
./bin/mumble configure

# Start transcribing
./bin/mumble start

# In another terminal, watch output
tail -f ~/.local/state/mumble/transcription.log
```
