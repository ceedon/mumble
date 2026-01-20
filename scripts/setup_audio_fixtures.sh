#!/bin/bash
#
# Downloads audio test fixtures for the mumble project.
# These fixtures are used for testing the audio capture and transcription pipeline.
#
# Usage:
#   ./scripts/setup_audio_fixtures.sh
#
# Requirements:
#   - curl or wget
#   - ffmpeg (for format conversion)
#

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
FIXTURES_DIR="$PROJECT_ROOT/test/fixtures/audio"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check for required tools
check_dependencies() {
    local missing=()

    if ! command -v ffmpeg &> /dev/null; then
        missing+=("ffmpeg")
    fi

    if ! command -v curl &> /dev/null && ! command -v wget &> /dev/null; then
        missing+=("curl or wget")
    fi

    if [ ${#missing[@]} -ne 0 ]; then
        log_error "Missing required tools: ${missing[*]}"
        log_info "Install with: sudo pacman -S ffmpeg curl"
        exit 1
    fi
}

# Download a file using curl or wget
download_file() {
    local url="$1"
    local output="$2"

    if command -v curl &> /dev/null; then
        curl -fsSL "$url" -o "$output"
    else
        wget -q "$url" -O "$output"
    fi
}

# Create fixtures directory
mkdir -p "$FIXTURES_DIR"

log_info "Setting up audio test fixtures..."
check_dependencies

# LibriSpeech sample (public domain)
# Using a sample from the dev-clean subset
LIBRISPEECH_URL="https://www.openslr.org/resources/12/dev-clean.tar.gz"
SAMPLE_PATH="LibriSpeech/dev-clean/84/121123/84-121123-0000.flac"

cd "$FIXTURES_DIR"

# Check if test_speech.wav already exists
if [ -f "test_speech.wav" ]; then
    log_info "test_speech.wav already exists, skipping download"
else
    log_info "Downloading LibriSpeech sample..."

    # Create temp directory
    TEMP_DIR=$(mktemp -d)
    trap "rm -rf $TEMP_DIR" EXIT

    # Try to download a small sample
    # If full LibriSpeech is too large, use an alternative smaller source

    # Alternative: Use a small sample from a reliable CDN
    # This is a placeholder URL - in production, you'd use a reliable source
    SMALL_SAMPLE_URL="https://github.com/ggerganov/whisper.cpp/raw/master/samples/jfk.wav"

    if download_file "$SMALL_SAMPLE_URL" "$TEMP_DIR/sample.wav" 2>/dev/null; then
        log_info "Downloaded sample, converting to 16kHz mono..."
        ffmpeg -y -i "$TEMP_DIR/sample.wav" -ar 16000 -ac 1 -f wav "test_speech.wav" 2>/dev/null
        log_info "Created test_speech.wav"
    else
        log_warn "Could not download sample, generating synthetic speech..."
        # Generate synthetic audio using SoX or ffmpeg
        if command -v sox &> /dev/null; then
            sox -n -r 16000 -c 1 test_speech.wav synth 5 sine 440-880
        else
            # Use ffmpeg to generate a sine sweep (audible but not speech)
            ffmpeg -y -f lavfi -i "sine=frequency=440:duration=5" -ar 16000 -ac 1 -f wav test_speech.wav 2>/dev/null
        fi
        log_warn "Generated synthetic audio (not actual speech)"
    fi
fi

# Create silence file
if [ -f "test_silence.wav" ]; then
    log_info "test_silence.wav already exists, skipping"
else
    log_info "Generating silence fixture..."
    ffmpeg -y -f lavfi -i "anullsrc=r=16000:cl=mono" -t 2 -f wav test_silence.wav 2>/dev/null
    log_info "Created test_silence.wav"
fi

# Verify files
log_info "Verifying fixtures..."
for file in test_speech.wav test_silence.wav; do
    if [ -f "$file" ]; then
        info=$(ffprobe -v quiet -show_entries format=duration -of csv=p=0 "$file" 2>/dev/null || echo "unknown")
        log_info "  $file: ${info}s"
    else
        log_error "  $file: MISSING"
    fi
done

log_info "Audio fixture setup complete!"
log_info "Fixtures directory: $FIXTURES_DIR"
