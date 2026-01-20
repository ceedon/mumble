# Mumble: Project Status & Implementation Plan

## Project Overview

**Mumble** is a real-time audio transcription service for Linux using the Whisper model. Target: < 3 seconds total latency from speech to transcription.

**Current Status**: Audio Capture Complete ✅ - Real-time audio capture via parec with ~50ms latency

---

## Current Working State

### ✅ **What Works Right Now**

```bash
make build                    # ✅ Compiles cleanly
./bin/mumble version          # ✅ Shows "Mumble version dev"
./bin/mumble start            # ✅ Atomic PID file with flock locking
./bin/mumble status           # ✅ Shows running status
./bin/mumble stop             # ✅ Clean shutdown with SIGTERM
./bin/mumble --config custom.toml start  # ✅ Custom config loading
go vet ./...                  # ✅ No issues
go test ./internal/audio/...  # ✅ 39 tests pass (buffer, conversion, capture)
```

### 📁 **Package Structure (Implemented)**

```
mumble/
├── cmd/mumble/
│   └── main.go              # ✅ Thin entry point (11 lines)
├── internal/
│   ├── cli/                 # ✅ Cobra command definitions
│   │   ├── root.go
│   │   ├── start.go
│   │   ├── stop.go
│   │   ├── status.go
│   │   └── version.go
│   ├── config/              # ✅ Configuration management
│   │   ├── config.go        # Full Config struct (8 sections)
│   │   ├── defaults.go      # Sensible defaults
│   │   ├── paths.go         # XDG path resolution
│   │   └── validate.go      # Comprehensive validation
│   ├── daemon/              # ✅ Process lifecycle
│   │   ├── pidfile.go       # Atomic PID file with flock
│   │   ├── signals.go       # Signal handling
│   │   └── daemon.go        # Daemon coordination
│   ├── audio/               # ✅ Audio capture (fully implemented)
│   │   ├── capture.go       # Capturer interface + format conversion
│   │   ├── pipewire.go      # PipeWire/PulseAudio backend via parec
│   │   ├── buffer.go        # RingBuffer + ChunkBuffer
│   │   ├── mock.go          # MockCapturer for testing
│   │   ├── buffer_test.go   # Buffer unit tests
│   │   ├── capture_test.go  # Conversion tests + benchmarks
│   │   └── pipewire_test.go # Integration tests
│   ├── whisper/             # ✅ Whisper integration (interface ready)
│   │   ├── model.go         # Model info/validation
│   │   ├── transcriber.go   # Transcriber interface + mock
│   │   └── result.go        # Result formatting (SRT/VTT/JSON)
│   ├── pipeline/            # ✅ Orchestration
│   │   ├── pipeline.go      # Main coordinator
│   │   ├── stage.go         # Stage interface
│   │   └── metrics.go       # Latency tracking
│   └── output/              # ✅ Output handling
│       ├── writer.go        # Output writer
│       ├── file.go          # Rotating file (daily/hourly/size)
│       └── formatter.go     # Text/JSON/SRT/VTT formatters
├── config/
│   └── config.example.toml  # ✅ Full configuration template
├── go.mod                   # ✅ Clean (4 dependencies)
└── Makefile                 # ✅ Build system
```

### ✅ **Critical Issues Fixed**

| Issue | Before | After |
|-------|--------|-------|
| Monolithic main.go | 247 lines, all logic in one file | 11 lines, thin entry point |
| TOCTOU Race Condition | Check-then-create PID file | Atomic flock-based locking |
| Silent Error Handling | Errors ignored in start cmd | Proper error handling throughout |
| Config Struct Mismatch | 2 sections | 8 sections matching TOML |
| Hardcoded Paths | Magic strings repeated | Centralized in config/paths.go |
| pkg/ vs internal/ | Empty pkg/ directories | Deleted pkg/, use internal/ |
| Unused Dependencies | 53 packages in go.mod | 4 packages (toml, cobra + indirect) |

---

## Implementation Status

### Phase 1: Foundation Refactor ✅ COMPLETE
- ✅ Extract config into `internal/config/` with full 8-section struct
- ✅ Extract daemon management into `internal/daemon/` with atomic PID locking
- ✅ Extract CLI commands into `internal/cli/`
- ✅ Slim down `cmd/mumble/main.go` to thin entry point
- ✅ Delete empty `pkg/` directories
- ✅ Clean up go.mod (53 → 4 dependencies)

### Phase 2: Audio Foundation ✅ COMPLETE
- ✅ `internal/audio/capture.go` - Capturer interface + float32↔int16 conversion
- ✅ `internal/audio/pipewire.go` - Full implementation via parec subprocess
  - Device enumeration via `pactl list sources`
  - Low-latency capture (20ms target, ~50-75ms first sample)
  - Automatic reconnection with exponential backoff
- ✅ `internal/audio/buffer.go` - RingBuffer and ChunkBuffer (30s + 5s overlap)
- ✅ `internal/audio/mock.go` - MockCapturer (sine wave, silence, WAV file)
- ✅ Unit tests: 39 tests covering buffers, conversion, capture lifecycle

### Phase 3: Whisper Integration ✅ STRUCTURE COMPLETE
- ✅ `internal/whisper/model.go` - Model validation, download URLs
- ✅ `internal/whisper/transcriber.go` - Transcriber interface + MockTranscriber
- ✅ `internal/whisper/result.go` - Result struct with SRT/VTT/JSON formatting
- 🔲 Actual whisper.cpp CGO bindings

### Phase 4: Pipeline Orchestration ✅ STRUCTURE COMPLETE
- ✅ `internal/pipeline/pipeline.go` - Full orchestration (audio → buffer → whisper → output)
- ✅ `internal/pipeline/stage.go` - Stage interface
- ✅ `internal/pipeline/metrics.go` - Latency tracking with rolling window
- 🔲 Wire up to CLI start command

### Phase 5: Output Handling ✅ STRUCTURE COMPLETE
- ✅ `internal/output/writer.go` - Output writer with result handler
- ✅ `internal/output/file.go` - RotatingFile (daily/hourly/size rotation)
- ✅ `internal/output/formatter.go` - Text/JSON/SRT/VTT formatters

---

## What Needs Integration

### 🔲 Whisper.cpp Bindings
**Location**: `internal/whisper/transcriber.go`

The interface is ready. Need to:
1. Add CGO bindings to whisper.cpp
2. Implement `Load()` to initialize whisper context
3. Implement `Transcribe()` to process audio chunks

### 🔲 Pipeline Wiring
**Location**: `internal/cli/start.go`

The `runService()` function has TODO comments showing where to:
1. Initialize pipeline with config
2. Set up output writer as result handler
3. Start pipeline and wait for shutdown

---

## Technical Architecture

### Data Flow
```
┌─────────────────────────────────────────────────────────────────┐
│                      MUMBLE PIPELINE                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│   [Microphone]                                                  │
│        │                                                        │
│        ▼                                                        │
│   ┌─────────────┐    ┌─────────────┐    ┌─────────────┐        │
│   │   Audio     │    │   Chunk     │    │   Whisper   │        │
│   │   Capture   │───▶│   Buffer    │───▶│  Processor  │        │
│   │  (16kHz)    │    │  (30s+5s)   │    │             │        │
│   └─────────────┘    └─────────────┘    └─────────────┘        │
│                                                │                │
│                                                ▼                │
│                                          ┌─────────────┐        │
│                                          │   Output    │        │
│                                          │   Writer    │        │
│                                          └─────────────┘        │
│                                                │                │
│                                                ▼                │
│                                          [Log File]             │
└─────────────────────────────────────────────────────────────────┘
```

### Latency Budget
| Stage | Target | Actual | Implementation |
|-------|--------|--------|----------------|
| Audio capture | < 100ms | **~50-75ms** ✅ | parec with 20ms latency target |
| Whisper inference | < 2s | TBD | small model, 4 threads |
| Output formatting | < 100ms | TBD | In-memory formatting |
| **TOTAL** | **< 3s** | | |

### Error Strategy
| Phase | Error Type | Action |
|-------|-----------|--------|
| Config load | Invalid TOML | Exit with error |
| Model load | File missing | Exit, prompt download |
| Audio capture | Device lost | Reconnect with backoff |
| Transcription | Chunk fails | Log, skip, continue |

---

## Dependencies (Clean)

```go
require (
    github.com/BurntSushi/toml v1.6.0
    github.com/spf13/cobra v1.10.2
)

require (
    github.com/inconshreveable/mousetrap v1.1.0 // indirect
    github.com/spf13/pflag v1.0.10 // indirect
)
```

Future additions when integrating:
- `github.com/ggerganov/whisper.cpp/bindings/go` - Whisper model
- `github.com/natefinch/lumberjack` - Log rotation (optional, we have our own)

---

## Verification Commands

```bash
# Build
make build

# Unit tests
make test

# Manual test: start daemon
./bin/mumble start
./bin/mumble status  # Should show running

# Check PID file locking (race condition fix)
./bin/mumble start   # Should fail "already running"

# Stop daemon
./bin/mumble stop

# Verify config validation
./bin/mumble --config /nonexistent start  # Should error gracefully
```

---

## Next Steps (Priority Order)

1. **Add whisper.cpp CGO bindings** - Enable actual transcription
2. **Wire pipeline to CLI** - Connect audio capture to start command
3. **Integration testing** - Full pipeline with real audio
4. **Add remaining unit tests** - Config validation, formatters, pipeline

---

## Timeline Summary

| Phase | Status | What's Done |
|-------|--------|-------------|
| Phase 1: Foundation | ✅ Complete | Package structure, config, daemon, CLI |
| Phase 2: Audio | ✅ Complete | parec capture, 50ms latency, reconnection, tests |
| Phase 3: Whisper | ✅ Interface ready | Transcriber interface, needs CGO bindings |
| Phase 4: Pipeline | ✅ Structure ready | Orchestration, metrics, needs wiring |
| Phase 5: Output | ✅ Complete | File rotation, formatters, writer |

**Overall**: ~80% complete. Remaining work is whisper.cpp integration and pipeline wiring.

---

*Last updated: 2026-01-19 - Audio capture complete with low-latency tuning*
