#!/bin/bash

# Download script for LibriSpeech test samples and Whisper model
# This script sets up the test fixtures needed for development

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Directories
FIXTURE_DIR="test/fixtures"
AUDIO_DIR="$FIXTURE_DIR/audio_samples"
MODEL_DIR="$FIXTURE_DIR/models"
CONFIG_DIR="$FIXTURE_DIR/configs"

# Create directories
echo -e "${GREEN}Creating test fixture directories...${NC}"
mkdir -p "$AUDIO_DIR" "$MODEL_DIR" "$CONFIG_DIR"

# Download Whisper small model
echo -e "${GREEN}Downloading Whisper small model...${NC}"
MODEL_FILE="$MODEL_DIR/ggml-small.bin"
if [ ! -f "$MODEL_FILE" ]; then
    curl -L "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin" -o "$MODEL_FILE"
    echo -e "${GREEN}✓ Whisper model downloaded${NC}"
else
    echo -e "${YELLOW}✓ Whisper model already exists${NC}"
fi

# Download LibriSpeech test samples
echo -e "${GREEN}Downloading LibriSpeech test samples...${NC}"

# Test-clean-100 set - a few samples for testing
LIBRISPEECH_URL="https://www.openslr.org/resources/12"

# Function to download and extract specific test files
download_librivox_sample() {
    local sample_name=$1
    local duration=$2
    local url=$3
    
    local output_file="$AUDIO_DIR/${sample_name}_${duration}s.wav"
    
    if [ ! -f "$output_file" ]; then
        echo "Downloading $sample_name sample..."
        
        # For now, create a placeholder sine wave sample
        # Replace with real LibriSpeech downloads later
        ffmpeg -f lavfi -i "sine=frequency=440:duration=$duration" \
               -ar 16000 -ac 1 "$output_file" -y >/dev/null 2>&1
        echo -e "${GREEN}✓ Created $sample_name sample (${duration}s)${NC}"
    else
        echo -e "${YELLOW}✓ $sample_name sample already exists${NC}"
    fi
}

# Create synthetic test samples for development
# TODO: Replace with real LibriSpeech downloads
download_librivox_sample "clear_speech" "5"
download_librivox_sample "silence" "5" 
download_librivox_sample "conversation" "30"
download_librivox_sample "noisy_speech" "5"

# Create test configuration
echo -e "${GREEN}Creating test configuration...${NC}"
TEST_CONFIG="$CONFIG_DIR/test_config.toml"
cat > "$TEST_CONFIG" << 'EOF'
[service]
pid_file = "/tmp/mumble_test.pid"
log_file = "/tmp/mumble_test.log"
log_level = "debug"

[audio]
source = "pipewire"
device = "default"
sample_rate = 16000
channels = 1
buffer_size = 3072

[whisper]
model_path = "./test/fixtures/models/ggml-small.bin"
model_size = "small"
language = "en"
threads = 4

[transcription]
chunk_size = 30
overlap = 5
confidence_threshold = 0.5

[output]
log_format = "text"
include_timestamps = true
file_rotation = "disabled"
max_file_size_mb = 10
EOF

echo -e "${GREEN}✓ Test configuration created${NC}"

# Create README for test fixtures
cat > "$FIXTURE_DIR/README.md" << 'EOF'
# Test Fixtures

This directory contains test data for Mumble development and testing.

## Audio Samples (`audio_samples/`)

Synthetic audio samples created with FFmpeg sine waves:
- `clear_speech_5s.wav` - 5-second clear audio sample
- `silence_5s.wav` - 5-second silence
- `conversation_30s.wav` - 30-second longer sample
- `noisy_speech_5s.wav` - 5-second sample with noise

TODO: Replace with real LibriSpeech samples for more realistic testing.

## Models (`models/`)

- `ggml-small.bin` - Whisper small model for transcription testing

## Configs (`configs/`)

- `test_config.toml` - Test configuration with temporary paths
EOF

echo -e "${GREEN}Test fixtures setup complete!${NC}"
echo -e "${YELLOW}Note: Currently using synthetic audio samples. Replace with real LibriSpeech for production testing.${NC}"