# Mumble: Project Context

Real-time audio transcription for Linux using Whisper. Captures audio via PipeWire/PulseAudio, transcribes with whisper.cpp, outputs to rotating log files.

**Status**: Fully functional with 130 tests passing.

## Quick Reference

```bash
make dev-setup    # First-time: build whisper.cpp + download model
make build        # Build binary
make test         # Run tests (130 total)
./bin/mumble configure  # Auto-detect microphone
./bin/mumble start      # Start transcribing
./bin/mumble stop       # Stop
```

## Package Structure

```
internal/
├── cli/          # Cobra commands (start, stop, status, configure, version)
├── config/       # TOML config loading, XDG paths, validation
├── daemon/       # PID file locking (flock), signal handling, lifecycle
├── audio/        # Audio capture via parec, buffering, streaming
├── whisper/      # Transcriber interface, CGO bindings to whisper.cpp
├── pipeline/     # Orchestrates: audio → buffer → whisper → output
└── output/       # File rotation (daily/hourly/size), text/JSON formatters
```

## Key Interfaces

### audio.Capturer (`internal/audio/capture.go`)
```go
type Capturer interface {
    Open(device string, format Format) error
    Start(ctx context.Context, samples chan<- []float32) error
    Stop() error
    Close() error
}
```
Implementation: `PipeWireCapturer` in `pipewire.go` (uses `parec` subprocess)

### whisper.Transcriber (`internal/whisper/interface.go`)
```go
type Transcriber interface {
    Load(modelPath string) error
    Transcribe(ctx context.Context, samples []float32) (*Result, error)
    Close() error
    IsLoaded() bool
}
```
Implementation: `WhisperTranscriber` in `transcriber.go` (CGO to whisper.cpp)

### pipeline.AudioBuffer (`internal/pipeline/pipeline.go`)
```go
type AudioBuffer interface {
    Write(samples []float32) []float32  // Returns chunk when ready
    Flush() []float32
    Clear()
}
```
Implementations: `ChunkBuffer` (fixed chunks), `StreamingBuffer` (sliding window)

### output.Formatter (`internal/output/formatter.go`)
```go
type Formatter interface {
    Format(result *whisper.Result) ([]byte, error)
}
```
Implementations: `TextFormatter`, `JSONFormatter`

## Data Flow

```
Microphone → parec (16kHz) → StreamingBuffer (10s window) → Whisper → Output → Log File
                                   ↓
                            Every 3s step
```

**Latency**: ~3-4 seconds with tiny model in streaming mode.

## Configuration

Config: `~/.config/mumble/config.toml`
State: `~/.local/state/mumble/` (PID file, transcription.log)
Models: `~/.local/share/mumble/models/`

Key settings:
```toml
[audio]
source = "pipewire"
device = "default"

[whisper]
model_size = "tiny"  # tiny/base/small/medium/large

[transcription]
streaming = true
step_ms = 3000       # Transcribe every 3s
window_ms = 10000    # 10s audio context
```

## Test Coverage

| Package | Tests | Coverage |
|---------|-------|----------|
| config | 12 | Config loading, validation, XDG paths |
| daemon | 19 | PID locking, stale cleanup, status checks |
| audio | 56 | Buffers, format conversion, streaming |
| whisper | 3 | Integration tests (skip if no model) |
| pipeline | 13 | Lifecycle, result handling, metrics |
| output | 27 | File rotation, formatters |

## Build Dependencies

- Go 1.21+
- cmake, gcc/g++ with OpenMP (for whisper.cpp)
- PipeWire or PulseAudio (`parec` command)

## Error Handling

| Component | Error | Behavior |
|-----------|-------|----------|
| Config | Invalid TOML | Exit with error |
| Model | Missing file | Exit, suggest download |
| Audio | Device lost | Reconnect with exponential backoff |
| Transcription | Chunk fails | Log error, skip, continue |
