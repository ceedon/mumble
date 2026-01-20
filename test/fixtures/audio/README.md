# Audio Test Fixtures

This directory contains audio fixtures for testing the audio capture and transcription pipeline.

## Setup

Run the setup script to download test audio files:

```bash
./scripts/setup_audio_fixtures.sh
```

## Fixture Requirements

Test audio files should meet these requirements:

- **Format**: WAV (16-bit PCM)
- **Sample Rate**: 16000 Hz (required by Whisper)
- **Channels**: Mono (1 channel)
- **Duration**: 5-10 seconds recommended

## Included Fixtures

After running the setup script, you should have:

| File | Description | Duration |
|------|-------------|----------|
| `test_speech.wav` | Clear English speech sample | ~5 seconds |
| `test_silence.wav` | Silence (for testing silence detection) | ~2 seconds |

## Manual Setup

If the automatic download fails, you can manually add test files:

1. Download a short speech sample from [LibriSpeech](https://www.openslr.org/12) or similar source
2. Convert to required format:
   ```bash
   ffmpeg -i input.mp3 -ar 16000 -ac 1 -f wav test_speech.wav
   ```
3. Place in this directory

## Generating Synthetic Audio

For CI environments without network access, the test suite can generate synthetic audio:

```go
// Generate 5 seconds of 440Hz sine wave
samples := audio.GenerateSineWaveSamples(440.0, 5*time.Second, 16000)

// Or generate white noise
noise := audio.GenerateNoiseSamples(5*time.Second, 16000)
```

## Notes

- Audio files in this directory are not committed to git (see `.gitignore`)
- Tests that require fixtures will skip if files are not present
- The MockCapturer can generate synthetic audio without external fixtures
