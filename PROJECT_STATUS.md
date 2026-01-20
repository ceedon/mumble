# Mumble: Project Status & Implementation Plan

## Project Overview

**Mumble** is a real-time audio transcription service for Linux using the Whisper model. Target: < 3 seconds total latency from speech to transcription.

**Current Status**: Phase 1 Complete ✅ - Working CLI with configuration and service management

---

## Current Working State (Phase 1 Complete)

### ✅ **What Works Right Now**

```bash
make build                    # ✅ Compiles cleanly
./bin/mumble version          # ✅ Shows "Mumble version dev"
./bin/mumble start && status   # ✅ PID file management works
./bin/mumble stop              # ✅ Clean shutdown
./bin/mumble --config custom.toml start  # ✅ Custom config loading
```

### 📁 **Existing Working Files**

#### **Core Application**
- `cmd/mumble/main.go` - Clean CLI with Cobra framework
- `go.mod` - Correct module path `github.com/ceedon/mumble`
- `Makefile` - Complete build system
- `config/config.example.toml` - User-local configuration

#### **Configuration System**
- TOML configuration loading with defaults
- User-local paths following XDG Base Directory spec
- Settings for audio, model, transcription, output, API, webhooks, hotkeys

#### **Service Management**
- PID file creation/cleanup (`~/.local/state/mumble/mumble.pid`)
- Process lifecycle management
- Status checking and signal handling

### ❌ **What Does NOT Exist Yet**

- Audio capture (no `internal/audio/` package)
- Whisper model integration (no `internal/whisper/` package)  
- Service daemon orchestration (just mock daemon)
- All test infrastructure
- HTTP API, webhooks, hotkeys (documentation only)

---

## Implementation Roadmap

### Phase 1: Clean Foundation ✅ COMPLETED
**Goal**: Working CLI that can start/stop without transcription
**Duration**: 1 day (Completed)

**Actions Completed**:
- ✅ Clean project structure with working `cmd/mumble/main.go`
- ✅ Set up `Makefile` and `go.mod` with correct module path
- ✅ Implement `version`, `start`, `stop`, `status` commands
- ✅ Add configuration loading with TOML support and defaults
- ✅ Create service skeleton with mock daemon functionality

---

### Phase 2: Audio Foundation 🚧 IN PROGRESS
**Goal**: Real audio capture from system default device
**Duration**: 2 days
**Success**: Capture 5 seconds audio → save as 16kHz mono WAV

#### **Component Structure to Create**
```
internal/
├── audio/
│   ├── capture.go          # Audio capture interface
│   ├── pipewire.go         # PipeWire implementation  
│   └── buffer.go          # Circular buffer
└── model/
    └── types.go           # Shared data structures
```

#### **Incremental Steps**
1. **Interface Definition** (0.5 days)
   - Define `AudioCapture` interface with `Start()`, `Stop()`, `Read()` methods
   - Define audio data structures (`AudioFrame`, `AudioConfig`)
   - Create test stubs for real hardware testing

2. **Device Discovery** (0.5 days)  
   - Get system default input device via `pactl list sources`
   - Handle PipeWire/PulseAudio compatibility
   - Error handling for device not available

3. **Basic Capture** (0.5 days)
   - Record 5 seconds to file (16kHz, mono, 16-bit)
   - Use system default device, no configuration changes
   - Test with real hardware (USB Focusrite, webcam mic)

4. **Circular Buffer** (0.5 days)
   - Real-time streaming buffer implementation
   - Thread-safe read/write operations
   - Buffer size optimization for latency targets

#### **System Analysis**
- **Audio System**: PipeWire 1.4.9 with PulseAudio 15.0.0 compatibility  
- **Default Devices**: USB Focusrite interface, webcam microphone
- **Target Format**: 16kHz, mono, 16-bit (Whisper model requirement)
- **Latency Target**: < 100ms audio capture

---

### Phase 3: Transcription Engine ⏳ PENDING
**Goal**: Real Whisper model integration with performance monitoring
**Duration**: 3 days
**Success**: Load ggml-small.bin, transcribe 5-second audio < 2 seconds

#### **Component Structure**
```
internal/whisper/
├── model.go           # Interface and lifecycle
├── whisper.go         # Real implementation  
├── processor.go       # Chunked processing
└── bindings/          # CGO bindings
```

#### **Key Requirements**
- **Model**: Whisper small (`ggml-small.bin`, ~155MB)
- **Processing**: 30-second chunks with 5-second overlap
- **Performance**: < 2 seconds inference time
- **Threads**: 4 threads (configurable)

---

### Phase 4: Service Daemon ⏳ PENDING  
**Goal**: Orchestrate audio → transcription → output pipeline
**Duration**: 2 days
**Success**: Run daemon continuously with < 3 seconds total latency

#### **Component Structure**
```
internal/service/
├── daemon.go           # Main orchestration
├── signals.go          # Graceful shutdown
└── errors.go           # Fatal error handling

internal/output/
├── logger.go           # File logging
└── formatter.go       # Output formatting
```

#### **Error Handling Strategy**
- **Fatal errors**: Crash with basic timestamped log
- **Log format**: `TIMESTAMP FATAL [Context] message`
- **No complex recovery**: Simplicity first, robustness later

---

### Phase 5: Testing Infrastructure ⏳ PENDING
**Goal**: Comprehensive test suite for all components  
**Duration**: 1 day
**Success**: > 70% unit test coverage, integration tests pass

#### **Test Strategy**
```
test/
├── fixtures/           # Test data (LibriSpeech samples)
├── utils/             # Test utilities
├── unit/              # Component tests  
└── integration/       # Pipeline tests
```

#### **Testing Matrix**
| Component | Real in Tests | Purpose |
|-----------|---------------|---------|
| Audio Capture | ✅ | Test real drivers, performance |
| Whisper Model | ✅ | Transcription accuracy |
| Service Daemon | ❌ | Test orchestration logic |
| Output Logger | ❌ | Test file handling |

---

## Technical Requirements

### Performance Targets
- **Audio Capture**: < 100ms latency
- **Whisper Inference**: < 2 seconds (30-second chunks)
- **Output Formatting**: < 100ms latency
- **Total Pipeline**: < 3 seconds maximum

### System Requirements
- **OS**: Linux (PipeWire/PulseAudio preferred)
- **Audio**: System default input device (no changes required)
- **Dependencies**: FFmpeg available, CGO for whisper.cpp bindings
- **Hardware**: CPU-only (GPU-agnostic)

### Error Handling Philosophy
- **Fatal Errors**: Crash immediately with timestamped log
- **Non-Fatal**: Log and continue when possible
- **Configuration**: Missing config = use defaults, crash on invalid values
- **Resources**: PID files, lock files, proper cleanup

---

## Development Workflow

### Current Working Commands
```bash
# Build and test current functionality
make build && ./bin/mumble version

# Service management
./bin/mumble start   # Creates PID file, loads config
./bin/mumble status  # Shows running status  
./bin/mumble stop    # Clean shutdown

# Configuration
./bin/mumble --config custom.toml start
```

### Testing Progress After Each Phase
- **After Phase 2**: `make test` + audio capture tests
- **After Phase 3**: Real transcription with test audio samples  
- **After Phase 4**: Full pipeline integration tests
- **After Phase 5**: Performance benchmark validation

---

## Directory Structure Evolution

### Current (Phase 1 Complete)
```
mumble/
├── cmd/mumble/main.go          # ✅ Working CLI
├── config/config.example.toml  # ✅ Configuration
├── Makefile                     # ✅ Build system  
├── go.mod                      # ✅ Module definition
└── bin/mumble                  # ✅ Built binary
```

### Final Target (All Phases Complete)
```
mumble/
├── cmd/mumble/main.go
├── internal/
│   ├── audio/                  # Phase 2
│   ├── model/                  # Phase 2
│   ├── whisper/                # Phase 3
│   ├── service/                # Phase 4
│   └── output/                 # Phase 4
├── test/                       # Phase 5
├── config/config.example.toml
├── Makefile
├── go.mod
└── bin/mumble
```

---

## Risk Mitigation

### Technical Risks Addressed
1. **Audio Driver Issues**: Focus on PipeWire/PulseAudio only (system standard)
2. **Model Integration Problems**: Real model testing from Phase 3 start  
3. **Performance Bottlenecks**: Continuous 3-second latency validation
4. **Integration Pain**: Component-based testing with clear interfaces

### Project Risks Addressed  
1. **Complexity Creep**: MVP-first approach within each phase
2. **Lost Momentum**: Quick wins each phase (working deliverables)
3. **Unclear Requirements**: Specific, measurable success criteria

---

## Success Criteria

### Phase 2 Success (Next Milestone)
- [ ] Capture 5 seconds audio from system default device
- [ ] Save as properly formatted WAV file (16kHz, mono, 16-bit)
- [ ] Unit tests pass with real hardware
- [ ] Audio capture latency < 100ms

### Final Success (All Phases Complete)
- [ ] Real-time transcription with < 3 seconds latency
- [ ] Whisper small model integration working
- [ ] Continuous daemon service with graceful shutdown
- [ ] Fatal errors logged with timestamps  
- [ ] Unit test coverage > 70%
- [ ] Performance benchmarks validate targets

---

## Next Actions (Start of Phase 2)

1. **Create `internal/audio/capture.go`** - Define AudioCapture interface
2. **Create `internal/model/types.go`** - Define shared data structures  
3. **Implement basic PipeWire discovery** - Use `pactl` to get default device
4. **Set up test infrastructure** - Create `test/` directory structure
5. **Record 5-second test** - Save as WAV to verify capture works

---

## Timeline Summary

| Phase | Duration | Status | Success Criteria |
|-------|----------|--------|------------------|
| Phase 1: Clean Foundation | 1 day | ✅ Complete | Working CLI with config/PID management |
| Phase 2: Audio Foundation | 2 days | 🚧 Next | Capture 5s audio → 16kHz mono WAV |
| Phase 3: Transcription Engine | 3 days | ⏳ Pending | Whisper model integration < 2s |
| Phase 4: Service Daemon | 2 days | ⏳ Pending | Full pipeline < 3s latency |
| Phase 5: Testing Infrastructure | 1 day | ⏳ Pending | > 70% test coverage |
| **Total** | **9 days** | **Phase 1/5** | **Working audio transcription** |

---

*This document serves as the single source of truth for Mumble project status and implementation plans. Last updated: 2026-01-19*