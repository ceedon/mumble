# Mumble

Real-time audio transcription service for Linux using Whisper model with support for PipeWire/PulseAudio audio sources.

## Current Status

**Phase 1 Complete ✅** - Working CLI with configuration and service management

```bash
make build                    # ✅ Compiles cleanly
./bin/mumble version          # ✅ Shows version
./bin/mumble start && status   # ✅ PID file management works  
./bin/mumble stop              # ✅ Clean shutdown
```

**In Development 🚧** - Audio capture, Whisper integration, real-time transcription

*See [PROJECT_STATUS.md](PROJECT_STATUS.md) for complete implementation roadmap*

## Current Features

- Command-line interface with start/stop/status commands
- TOML configuration with user-local paths (XDG compliant)
- PID file management for service lifecycle
- Mock daemon foundation (real audio/transcription coming soon)

## Planned Features

### Prerequisites

- Go 1.21+
- ALSA development libraries: `libasound2-dev`
- PulseAudio development libraries: `libpulse-dev` (optional)
- PipeWire development libraries: `pipewire-dev` (optional)

### Build from Source

```bash
# Clone repository
git clone https://github.com/ceedon/mumble.git
cd mumble

# Build
make build

# The binary will be created in bin/mumble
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

Configuration is stored in `~/.config/mumble/config.toml`. Example:

```toml
[service]
# User-local directories (no root required)
pid_file = "~/.local/state/mumble/mumble.pid"
log_file = "~/.local/state/mumble/transcription.log"
log_level = "info"

[audio]
source = "alsa"
device = "default"
sample_rate = 16000
channels = 1
buffer_size = 3072

[whisper]
# Model path in user directory
model_path = "~/.local/share/mumble/models/ggml-small.bin"
model_size = "small"
language = "auto"
threads = 4

[transcription]
chunk_size = 30
overlap = 5
confidence_threshold = 0.5

[output]
log_format = "text"
include_timestamps = true
file_rotation = "daily"
max_file_size_mb = 100

[api]
enabled = true
port = 8080
host = "127.0.0.1"
auth_token = ""

[webhooks]
enabled = false
url = ""
timeout = 5000

[hotkeys]
start = "Ctrl+Alt+R"
stop = "Ctrl+Alt+S"
pause = "Ctrl+Alt+P"
toggle_source = "Ctrl+Alt+M"
```

## Usage

### Command Line Interface

```bash
# Show version
mumble --version

# Run in foreground
mumble run

# Start as daemon
mumble start

# Stop daemon
mumble stop

# Show status
mumble status

# Use custom config
mumble run --config /path/to/config.toml
```

### HTTP API

When API is enabled, the following endpoints are available:

- `GET /api/health` - Health check
- `GET /api/status` - Current service status
- `POST /api/transcription/start` - Start transcription
- `POST /api/transcription/stop` - Stop transcription
- `POST /api/transcription/pause` - Pause transcription
- `GET /api/transcription` - Get current transcription

Example:

```bash
# Check health
curl http://localhost:8080/api/health

# Start transcription
curl -X POST http://localhost:8080/api/transcription/start

# Get status
curl http://localhost:8080/api/status
```

## Audio Sources

### ALSA (Default)

ALSA is the default audio source and works with most Linux systems.

```toml
[audio]
source = "alsa"
device = "default"  # Change to your device if needed
```

List available devices:
```bash
aplay -L
arecord -L
```

### PulseAudio

For systems using PulseAudio:

```toml
[audio]
source = "pulse"
device = "default"
```

List available sources:
```bash
pactl list sources short
```

### PipeWire

For systems using PipeWire:

```toml
[audio]
source = "pipewire"
device = "default"
```

## Whisper Models

Download Whisper model to configured path:

```bash
# Create model directory
mkdir -p ~/.local/share/mumble/models

# Download small model (~155MB)
curl -L https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin \
    -o ~/.local/share/mumble/models/ggml-small.bin

# Or download medium model (~770MB)
curl -L https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-medium.bin \
    -o ~/.local/share/mumble/models/ggml-medium.bin
```

Update configuration to use model:

```toml
[whisper]
model_path = "~/.local/share/mumble/models/ggml-small.bin"
model_size = "small"
```

Update configuration to use the model:

```toml
[whisper]
model_path = "/usr/local/share/whisper/models/ggml-small.bin"
model_size = "small"
```

## Development

### Building

```bash
make build
```

### Running Tests

```bash
make test
```

### Formatting Code

```bash
make fmt
```

### Linting

```bash
make lint
```

## Current Architecture

- `cmd/mumble` - Main CLI application entry point ✅
- `config/` - Configuration templates ✅
- `Makefile` - Build system ✅

**Planned Architecture (Phase 2+)**:
- `internal/audio` - Audio capture and processing (PipeWire/PulseAudio)
- `internal/whisper` - Whisper model integration  
- `internal/service` - Daemon orchestration
- `internal/output` - File logging and formatting
- `internal/model` - Shared data structures
- `test/` - Component and integration testing

## Configuration

Current configuration system supports all planned features (many still in development):

```toml
[service]
pid_file = "~/.local/state/mumble/mumble.pid"
log_file = "~/.local/state/mumble/transcription.log"
log_level = "info"

[audio]
source = "alsa"  # pipewire, pulse coming soon
device = "default"
sample_rate = 16000
channels = 1
buffer_size = 3072

[whisper]
model_path = "~/.local/share/mumble/models/ggml-small.bin"
model_size = "small"
language = "auto"
threads = 4

[transcription]
chunk_size = 30
overlap = 5
confidence_threshold = 0.5

[output]
log_format = "text"
include_timestamps = true
file_rotation = "daily"
max_file_size_mb = 100

[api]  # Planned
enabled = true
port = 8080
host = "127.0.0.1"
auth_token = ""

[webhooks]  # Planned  
enabled = false
url = ""
timeout = 5000

[hotkeys]  # Planned
start = "Ctrl+Alt+R"
stop = "Ctrl+Alt+S"
pause = "Ctrl+Alt+P"
toggle_source = "Ctrl+Alt+M"
```

## Roadmap

See [PROJECT_STATUS.md](PROJECT_STATUS.md) for detailed implementation status and next steps.

**Current Phase**: Audio Foundation (real-time audio capture)

**Next Phases**: Whisper integration → Service daemon → Testing infrastructure

## License

MIT License

## Contributing

Contributions are welcome! Please see [PROJECT_STATUS.md](PROJECT_STATUS.md) for current development priorities and submit pull requests or open issues for bugs and feature requests.

## Quick Test

```bash
# Clone and build
git clone https://github.com/ceedon/mumble.git && cd mumble
make build

# Test basic functionality  
./bin/mumble version
./bin/mumble start
./bin/mumble status  
./bin/mumble stop
```

Note: Real audio transcription coming in Phase 2. Current version provides CLI foundation and configuration system only.
